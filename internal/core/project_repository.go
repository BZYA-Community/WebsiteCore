package core

import (
	"regexp"
	"strings"
)

var githubProjectURL = regexp.MustCompile(`^(?i:(?:https?://)?(?:www\.)?github\.com)/([A-Za-z0-9]+(?:-[A-Za-z0-9]+)*)/([A-Za-z0-9_.-]+)/?$`)

type GitHubRepository struct {
	Owner string
	Name  string
}

// ParseGitHubRepository accepts a repository root or an HTTPS clone URL.
func ParseGitHubRepository(raw string) (GitHubRepository, bool) {
	value := strings.TrimSpace(raw)
	if len(value) > 170 {
		return GitHubRepository{}, false
	}
	parts := githubProjectURL.FindStringSubmatch(value)
	if parts == nil || len(parts[1]) > 39 {
		return GitHubRepository{}, false
	}
	name := parts[2]
	if strings.HasSuffix(strings.ToLower(name), ".git") {
		name = name[:len(name)-4]
	}
	if name == "" || name == "." || name == ".." || len(name) > 100 || strings.HasSuffix(strings.ToLower(name), ".git") {
		return GitHubRepository{}, false
	}
	return GitHubRepository{Owner: parts[1], Name: name}, true
}

func (r GitHubRepository) URL() string { return "https://github.com/" + r.Owner + "/" + r.Name }
