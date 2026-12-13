package githubnet

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptrace"
	"strings"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
)

type testTransport func(*http.Request) (*http.Response, error)

func (transport testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func response(status int) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}"))}
}

func send(t *testing.T, transport fallbackTransport, req *http.Request, status int) {
	t.Helper()
	res, err := transport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != status {
		t.Fatalf("status %d, want %d", res.StatusCode, status)
	}
}

func TestGitHubFallbackUsesDirectDNSBeforeOrderedPublicProxies(t *testing.T) {
	var visited []string
	unreachable := errors.New("synthetic connection failure")
	transport := fallbackTransport{
		direct: []http.RoundTripper{
			testTransport(func(req *http.Request) (*http.Response, error) {
				visited = append(visited, "system")
				return nil, unreachable
			}),
			testTransport(func(req *http.Request) (*http.Response, error) {
				visited = append(visited, "manual")
				if req.URL.Host != "api.github.com" || req.Host != "api.github.com" {
					t.Fatalf("manual DNS changed HTTPS host: %s", req.URL)
				}
				return nil, unreachable
			}),
		},
		proxyBases: []string{"https://first.example", "https://second.example/relay"},
		proxy: testTransport(func(req *http.Request) (*http.Response, error) {
			visited = append(visited, req.URL.Host)
			if req.Header.Get("Accept") == "" || req.Header.Get("X-Internal") != "" || req.Host != "" {
				t.Fatal("proxy must receive only public request headers")
			}
			if req.URL.Host == "first.example" {
				return response(http.StatusNotFound), nil
			}
			if req.URL.String() != "https://second.example/relay/https://api.github.com/users/octocat/repos?per_page=12" {
				t.Fatalf("incorrect proxy URL: %s", req.URL)
			}
			return response(http.StatusOK), nil
		}),
	}
	req, _ := http.NewRequest(http.MethodGet, "https://api.github.com/users/octocat/repos?per_page=12", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-Internal", "discard")
	send(t, transport, req, http.StatusOK)
	if strings.Join(visited, ",") != "system,manual,first.example,second.example" {
		t.Fatalf("unexpected route order %v", visited)
	}
	visited = nil
	transport.direct[1] = testTransport(func(*http.Request) (*http.Response, error) {
		visited = append(visited, "manual")
		return response(http.StatusTooManyRequests), nil
	})
	send(t, transport, req, http.StatusTooManyRequests)
	if strings.Join(visited, ",") != "system,manual" {
		t.Fatal("GitHub HTTP response must not trigger public fallback")
	}
}

func TestGitHubOAuthNeverUsesPublicProxyOrReplaysConnectedPost(t *testing.T) {
	unreachable := errors.New("synthetic connection failure")
	var manual int
	const body = "code=synthetic&client_secret=synthetic"
	transport := fallbackTransport{
		direct: []http.RoundTripper{
			testTransport(func(req *http.Request) (*http.Response, error) {
				if req.Body != nil {
					req.Body.Close()
				}
				return nil, unreachable
			}),
			testTransport(func(req *http.Request) (*http.Response, error) {
				manual++
				if req.Body != nil {
					input, err := io.ReadAll(req.Body)
					req.Body.Close()
					if err != nil || string(input) != body {
						t.Fatal("DNS fallback lost the token exchange body")
					}
				}
				return nil, unreachable
			}),
		},
		proxyBases: []string{"https://proxy.example"},
		proxy: testTransport(func(*http.Request) (*http.Response, error) {
			t.Fatal("public proxy used for an authenticated request")
			return nil, unreachable
		}),
	}
	post, _ := http.NewRequest(http.MethodPost, "https://github.com/login/oauth/access_token", strings.NewReader(body))
	get, _ := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	get.Header.Set("Authorization", "Bearer synthetic")
	query, _ := http.NewRequest(http.MethodGet, "https://api.github.com/users/octocat/repos?access_token=synthetic", nil)
	for _, req := range []*http.Request{post, get, query} {
		if _, err := transport.RoundTrip(req); !errors.Is(err, unreachable) {
			t.Fatalf("unexpected retry error: %v", err)
		}
	}
	if manual != 3 {
		t.Fatalf("manual DNS attempted %d times, want 3", manual)
	}
	transport.direct[0] = testTransport(func(req *http.Request) (*http.Response, error) {
		httptrace.ContextClientTrace(req.Context()).GotConn(httptrace.GotConnInfo{})
		return nil, unreachable
	})
	post, _ = http.NewRequest(http.MethodPost, "https://github.com/login/oauth/access_token", strings.NewReader(body))
	if _, err := transport.RoundTrip(post); !errors.Is(err, unreachable) || manual != 3 {
		t.Fatal("possibly submitted token exchange was retried")
	}
}

func TestGitHubFallbackReservesTimeForEveryCandidate(t *testing.T) {
	for _, public := range []bool{false, true} {
		name := "authenticated direct only"
		if public {
			name = "public with relays"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			directRoutes := []string{"system", "dns1", "dns2", "dns3", "dns4"}
			want := strings.Join(directRoutes, ",")
			final := "dns4"
			var visited []string
			attempt := func(route string, req *http.Request) (*http.Response, error) {
				visited = append(visited, route)
				if route == final {
					if err := req.Context().Err(); err != nil {
						return nil, err
					}
					return response(http.StatusOK), nil
				}
				<-req.Context().Done()
				return nil, req.Context().Err()
			}
			var transport fallbackTransport
			for _, route := range directRoutes {
				transport.direct = append(transport.direct, testTransport(func(req *http.Request) (*http.Response, error) {
					return attempt(route, req)
				}))
			}
			if public {
				for _, host := range []string{"relay1.example", "relay2.example", "relay3.example", "relay4.example"} {
					transport.proxyBases = append(transport.proxyBases, "https://"+host)
					want += "," + host
				}
				final = "relay4.example"
				transport.proxy = testTransport(func(req *http.Request) (*http.Response, error) {
					return attempt(req.URL.Host, req)
				})
			}
			client := &http.Client{Transport: transport, Timeout: 1500 * time.Millisecond}
			ctx := t.Context()
			if public {
				// Respect a caller with an earlier deadline than the HTTP client.
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 1200*time.Millisecond)
				defer cancel()
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/users/octocat", nil)
			if err != nil {
				t.Fatal(err)
			}
			if !public {
				req.Header.Set("Authorization", "Bearer synthetic")
			}
			res, err := client.Do(req)
			if err != nil {
				t.Fatalf("failed before reaching the healthy route after %v: %v", visited, err)
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusOK || strings.Join(visited, ",") != want {
				t.Fatalf("unexpected routes %v (want %s) or status %d", visited, want, res.StatusCode)
			}
		})
	}
}

func TestGitHubNetworkConfigRequiresTLSRelayAndExplicitDNS(t *testing.T) {
	previous := clients.Load()
	t.Cleanup(func() { clients.Store(previous) })
	for _, config := range []*conf.GitHubNetworkConf{
		{DNSResolvers: []string{"resolver.example:53"}},
		{PublicProxies: []string{"http://proxy.example"}},
		{PublicProxies: []string{"https://token@proxy.example"}},
		{PublicProxies: []string{"https://proxy.example?secret=yes"}},
	} {
		if err := Configure(config); err == nil {
			t.Fatal("invalid GitHub fallback configuration accepted")
		}
	}
	if err := Configure(&conf.GitHubNetworkConf{DNSResolvers: []string{"1.1.1.1:53"}, PublicProxies: []string{"https://gh-proxy.org"}}); err != nil {
		t.Fatal(err)
	}
	public := PublicClient().Transport.(fallbackTransport)
	direct := DirectClient().Transport.(fallbackTransport)
	if len(public.direct) != 2 || len(public.proxyBases) != 1 || len(direct.direct) != 2 || len(direct.proxyBases) != 0 {
		t.Fatal("configured routes did not preserve the OAuth relay boundary")
	}
}
