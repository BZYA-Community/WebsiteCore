package web

import (
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
)

func TestExtractPanel(t *testing.T) {
	text := &web.PostContentItem{Content: "hello", Type: ms.ContentTypeText, Sort: 1}
	panel := func(raw string) *web.PostContentItem {
		return &web.PostContentItem{Content: raw, Type: ms.ContentTypePanel, Sort: -5}
	}
	rest, found, err := extractPanel([]*web.PostContentItem{text, panel(`{"kind":"poll","options":[" a ","b"],"version":"x"}`)})
	if err != nil || len(rest) != 1 || found.Content != `{"kind":"poll","options":["a","b"]}` || found.Sort != 1000 {
		t.Fatalf("rest=%v panel=%+v err=%v", rest, found, err)
	}
	if _, _, err := extractPanel([]*web.PostContentItem{panel(`{"kind":"question"}`), panel(`{"kind":"question"}`)}); err == nil {
		t.Fatal("two panels were accepted")
	}
	if _, _, err := extractPanel([]*web.PostContentItem{panel(`nonsense`)}); err == nil {
		t.Fatal("a broken panel was accepted")
	}
	// Comments share the block validation and have no panels.
	if checked, _ := checkedDiscussionContents(nil, []*web.PostContentItem{panel(`{"kind":"question"}`)}); len(checked) != 0 {
		t.Fatal("a panel got into a discussion")
	}
}

func TestParseReleases(t *testing.T) {
	repository := core.ProjectRepository{Provider: core.RepositoryGitHub, Owner: "o", Name: "r"}
	releases, ok := parseReleases(strings.NewReader(`[
		{"tag_name":"v1.2.0","html_url":"https://github.com/O/r/releases/tag/v1.2.0","published_at":"2026-12-01T00:00:00Z","name":"<b>"},
		{"tag_name":"draft","html_url":"https://github.com/o/r/releases/tag/draft","published_at":"2026-12-01T00:00:00Z","draft":true},
		{"tag_name":"elsewhere","html_url":"https://example.com/o/r/releases/x","published_at":"2026-12-01T00:00:00Z"},
		{"tag_name":"bad tag","html_url":"https://github.com/o/r/releases/tag/x","published_at":"2026-12-01T00:00:00Z"},
		{"tag_name":"undated","html_url":"https://github.com/o/r/releases/tag/x","published_at":null}]`), repository)
	if !ok || len(releases) != 1 || releases[0].Tag != "v1.2.0" || releases[0].PublishedOn != 1796083200 {
		t.Fatalf("ok=%v releases=%+v", ok, releases)
	}
	if _, ok := parseReleases(strings.NewReader(`{"message":"rate limited"}`), repository); ok {
		t.Fatal("an error answer was taken for an empty list")
	}
}
