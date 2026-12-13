package web

import (
	"net/netip"
	"os"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

func TestCodebergSocketUsesPublicAddresses(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.23.4.1", "100.64.1.1", "::ffff:127.0.0.1", "fd00::1", "64:ff9b::7f00:1"} {
		if publicCodebergIP(netip.MustParseAddr(ip)) {
			t.Errorf("unexpectedly accepted %s for public Codeberg traffic", ip)
		}
	}
	if !publicCodebergIP(netip.MustParseAddr("217.197.84.140")) {
		t.Error("public IPv4 destination was rejected")
	}
}

func TestCodebergProjectDescriptionLive(t *testing.T) {
	if os.Getenv("TEST_CODEBERG_LIVE") != "1" {
		t.Skip("set TEST_CODEBERG_LIVE=1 to check the public Codeberg API")
	}
	repo, ok := core.ParseProjectRepository("https://codeberg.org/forgejo/forgejo")
	if !ok {
		t.Fatal("could not parse public Codeberg fixture")
	}
	description, err := codebergProjectDescription(t.Context(), repo)
	if err != nil || description == "" {
		t.Fatalf("production client did not return the public project description: %v", err)
	}
}
