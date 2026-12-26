// Package githubnet configures outbound GitHub requests without sending OAuth
// credentials to public download relays.
package githubnet

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
)

const (
	directTimeout = 2500 * time.Millisecond
	dnsTimeout    = 900 * time.Millisecond
	proxyTimeout  = 2500 * time.Millisecond
	maxCandidates = 4
)

type clientSet struct {
	public *http.Client
	direct *http.Client
}

var clients atomic.Pointer[clientSet]

func init() {
	clients.Store(newClients(nil, nil))
}

// Configure installs the operator-configured fallback routes at startup.
func Configure(config *conf.GitHubNetworkConf) error {
	if config == nil {
		return nil
	}
	if len(config.DNSResolvers) > maxCandidates || len(config.PublicProxies) > maxCandidates {
		return errors.New("github_network supports up to four DNS resolvers and four public proxies")
	}
	resolvers := make([]string, 0, len(config.DNSResolvers))
	for i, value := range config.DNSResolvers {
		address, err := netip.ParseAddrPort(strings.TrimSpace(value))
		if err != nil || address.Port() == 0 || address.Addr().IsUnspecified() || address.Addr().IsMulticast() {
			return fmt.Errorf("github_network.dns_resolvers entry %d must be an IP address and port", i+1)
		}
		resolvers = append(resolvers, address.String())
	}
	proxies := make([]string, 0, len(config.PublicProxies))
	for i, value := range config.PublicProxies {
		value = strings.TrimSpace(value)
		uri, err := url.Parse(value)
		if err != nil || uri.Scheme != "https" || uri.Hostname() == "" || uri.User != nil || uri.Opaque != "" ||
			strings.ContainsAny(value, "?#") {
			return fmt.Errorf("github_network.public_proxies entry %d must be an HTTPS prefix URL", i+1)
		}
		proxies = append(proxies, strings.TrimRight(uri.String(), "/"))
	}
	clients.Store(newClients(resolvers, proxies))
	return nil
}

// PublicClient reads public profiles and repository data. OAuth must use DirectClient.
func PublicClient() *http.Client { return clients.Load().public }

// DirectClient keeps the TLS destination on GitHub and never uses a URL-prefix proxy.
func DirectClient() *http.Client { return clients.Load().direct }

type fallbackTransport struct {
	direct     []http.RoundTripper
	proxy      http.RoundTripper
	proxyBases []string
}

func newClients(resolvers, proxies []string) *clientSet {
	direct := []http.RoundTripper{networkTransport(nil)}
	for _, resolver := range resolvers {
		direct = append(direct, networkTransport(dialWithResolver(resolver)))
	}
	newClient := func(transport fallbackTransport, timeout time.Duration) *http.Client {
		return &http.Client{
			Transport: transport,
			Timeout:   timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &clientSet{
		public: newClient(fallbackTransport{direct: direct, proxy: networkTransport(nil), proxyBases: proxies}, 12*time.Second),
		direct: newClient(fallbackTransport{direct: direct}, 8*time.Second),
	}
}

func networkTransport(dial func(context.Context, string, string) (net.Conn, error)) *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	if dial != nil {
		tr.DialContext = dial
	}
	tr.MaxIdleConnsPerHost = 4
	return tr
}

func dialWithResolver(server string) func(context.Context, string, string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: directTimeout, KeepAlive: 30 * time.Second}
	resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		// TCP avoids relying on the system DNS service or a spoofable UDP reply.
		return dialer.DialContext(ctx, "tcp", server)
	}}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || !githubHost(host) {
			return nil, errors.New("manual DNS is only available for GitHub hosts")
		}
		lookup, cancel := context.WithTimeout(ctx, dnsTimeout)
		addresses, err := resolver.LookupNetIP(lookup, "ip", host)
		cancel()
		if err != nil {
			return nil, err
		}
		var dialErr error
		for _, address := range addresses {
			address = address.Unmap()
			if !address.IsGlobalUnicast() || address.IsPrivate() {
				continue
			}
			// Only the TCP address changes. net/http still validates TLS for the original URL host.
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
			if err == nil {
				return conn, nil
			}
			dialErr = err
		}
		if dialErr != nil {
			return nil, dialErr
		}
		return nil, errors.New("manual DNS returned no public GitHub addresses")
	}
}

func githubHost(host string) bool {
	switch strings.ToLower(host) {
	case "github.com", "api.github.com", "raw.githubusercontent.com", "avatars.githubusercontent.com":
		return true
	default:
		return false
	}
}

func publicProxyRequest(req *http.Request) bool {
	if req.Method != http.MethodGet && req.Method != http.MethodHead ||
		req.Body != nil && req.Body != http.NoBody || req.Header.Get("Authorization") != "" ||
		req.Header.Get("Cookie") != "" || req.Header.Get("Proxy-Authorization") != "" {
		return false
	}
	if req.URL.Hostname() == "api.github.com" {
		path := req.URL.Path
		if !strings.HasPrefix(path, "/repos/") && !strings.HasPrefix(path, "/users/") && !strings.HasPrefix(path, "/user/") {
			return false
		}
	} else if req.URL.Hostname() != "raw.githubusercontent.com" && req.URL.Hostname() != "avatars.githubusercontent.com" {
		return false
	}
	queries, err := url.ParseQuery(req.URL.RawQuery)
	if err != nil {
		return false
	}
	for key := range queries {
		switch key {
		case "page", "per_page", "sort", "direction", "type", "ref", "v", "s":
		default:
			return false
		}
	}
	return true
}

func (s fallbackTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" || !githubHost(req.URL.Hostname()) || req.URL.User != nil ||
		req.URL.Port() != "" && req.URL.Port() != "443" || req.Host != "" && req.Host != req.URL.Host {
		return nil, errors.New("only GitHub HTTPS destinations are supported")
	}
	proxyCount := 0
	if len(s.proxyBases) > 0 && publicProxyRequest(req) {
		proxyCount = len(s.proxyBases)
	}
	var lastErr error
	for i, route := range s.direct {
		var connected atomic.Bool
		ctx := httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
			GotConn: func(httptrace.GotConnInfo) { connected.Store(true) },
		})
		attempt := req.Clone(ctx)
		if i > 0 && req.Body != nil && req.Body != http.NoBody {
			if req.GetBody == nil {
				return nil, lastErr
			}
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			attempt.Body = body
		}
		remaining := len(s.direct) - i + proxyCount
		response, err := roundTripWithin(route, attempt, attemptTimeout(req.Context(), directTimeout, remaining))
		if err == nil {
			return response, nil
		}
		lastErr = err
		if req.Context().Err() != nil || connected.Load() && req.Method != http.MethodGet && req.Method != http.MethodHead {
			// A connected token POST may already have consumed the authorization code.
			return nil, err
		}
	}
	if proxyCount == 0 {
		return nil, lastErr
	}
	var missing *http.Response
	for i, prefix := range s.proxyBases {
		if req.Context().Err() != nil {
			break
		}
		uri, err := url.Parse(prefix + "/" + req.URL.String())
		if err != nil {
			continue
		}
		attempt := req.Clone(req.Context())
		attempt.URL, attempt.Host = uri, ""
		attempt.Header = make(http.Header)
		for _, key := range []string{"Accept", "X-Github-Api-Version"} {
			if value := req.Header.Get(key); value != "" {
				attempt.Header.Set(key, value)
			}
		}
		response, err := roundTripWithin(s.proxy, attempt, attemptTimeout(req.Context(), proxyTimeout, proxyCount-i))
		if err == nil {
			if response.StatusCode >= 200 && response.StatusCode < 300 {
				if missing != nil {
					missing.Body.Close()
				}
				return response, nil
			}
			if response.StatusCode == http.StatusNotFound && missing == nil {
				missing = response
				continue
			}
			response.Body.Close()
		}
	}
	if missing != nil {
		return missing, nil
	}
	return nil, lastErr
}

func attemptTimeout(ctx context.Context, limit time.Duration, remaining int) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		// An unresponsive route must leave time for the configured routes after it.
		// Recompute after each attempt so unused time stays available to later routes.
		return min(limit, time.Until(deadline)/time.Duration(remaining))
	}
	return limit
}

func roundTripWithin(transport http.RoundTripper, req *http.Request, timeout time.Duration) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(req.Context(), timeout)
	response, err := transport.RoundTrip(req.WithContext(ctx))
	if err != nil {
		cancel()
		return nil, err
	}
	response.Body = &cancelOnClose{ReadCloser: response.Body, cancel: cancel}
	return response, nil
}

type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (body *cancelOnClose) Close() error {
	defer body.cancel()
	return body.ReadCloser.Close()
}
