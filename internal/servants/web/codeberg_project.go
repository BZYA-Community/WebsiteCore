package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
)

var codebergRepositoryClient = &http.Client{
	Timeout:   5 * time.Second,
	Transport: codebergTransport(),
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func codebergTransport() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialCodeberg
	transport.MaxIdleConnsPerHost = 4
	return transport
}

var codebergSpecialUse = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

var codebergGlobalIPv6 = netip.MustParsePrefix("2000::/3")

func publicCodebergIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || (ip.Is6() && !codebergGlobalIPv6.Contains(ip)) {
		return false
	}
	for _, block := range codebergSpecialUse {
		if block.Contains(ip) {
			return false
		}
	}
	return true
}

func dialCodeberg(ctx context.Context, network, address string) (net.Conn, error) {
	if address != "codeberg.org:443" {
		return nil, errors.New("only the Codeberg HTTPS endpoint is supported")
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", "codeberg.org")
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 1500 * time.Millisecond, KeepAlive: 30 * time.Second}
	for _, candidate := range addresses {
		ip := candidate.Unmap()
		if !publicCodebergIP(ip) {
			continue
		}
		// Keep TLS hostname validation on codeberg.org, including on networks
		// whose transparent proxy synthesizes a benchmark-range DNS address.
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), "443"))
		if err == nil {
			return conn, nil
		}
	}
	return nil, errors.New("no reachable public Codeberg address")
}

func codebergProjectDescription(ctx context.Context, repo core.ProjectRepository) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://codeberg.org/api/v1/repos/"+repo.Owner+"/"+repo.Name, nil)
	if err != nil {
		return "", web.ErrCodebergLookupUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "WebsiteCore project card")
	response, err := codebergRepositoryClient.Do(req)
	if err != nil {
		return "", web.ErrCodebergLookupUnavailable
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusNotFound, http.StatusGone, http.StatusUnauthorized:
		return "", web.ErrCodebergRepositoryNotPublic
	case http.StatusOK:
	default:
		return "", web.ErrCodebergLookupUnavailable
	}
	var repository struct {
		Name        string `json:"full_name"`
		Description string `json:"description"`
		Private     *bool  `json:"private"`
		Internal    *bool  `json:"internal"`
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 64<<10))
	if err := decoder.Decode(&repository); err != nil || decoder.Decode(&struct{}{}) != io.EOF ||
		repository.Private == nil || repository.Internal == nil || !strings.EqualFold(repository.Name, repo.Owner+"/"+repo.Name) {
		return "", web.ErrCodebergLookupUnavailable
	}
	if *repository.Private || *repository.Internal {
		return "", web.ErrCodebergRepositoryNotPublic
	}
	return projectDescriptionMarkdown(repository.Description), nil
}
