package core

import (
	"regexp"
	"strings"
)

var githubProjectURL = regexp.MustCompile(`^(?i:(?:https?://)?(?:www\.)?github\.com)/([A-Za-z0-9]+(?:-[A-Za-z0-9]+)*)/([A-Za-z0-9_.-]+)/?$`)
var codebergProjectURL = regexp.MustCompile(`^(?i:https://codeberg\.org)/([A-Za-z0-9][A-Za-z0-9_.-]{0,99})/([A-Za-z0-9_.-]+)/?$`)

type RepositoryProvider string

const (
	RepositoryGitHub   RepositoryProvider = "github"
	RepositoryCodeberg RepositoryProvider = "codeberg"
)

type ProjectRepository struct {
	Provider RepositoryProvider
	Owner    string
	Name     string
}

func ParseProjectRepository(raw string) (ProjectRepository, bool) {
	if repo, ok := ParseGitHubRepository(raw); ok {
		return ProjectRepository{Provider: RepositoryGitHub, Owner: repo.Owner, Name: repo.Name}, true
	}
	value := strings.TrimSpace(raw)
	if len(value) > 230 {
		return ProjectRepository{}, false
	}
	parts := codebergProjectURL.FindStringSubmatch(value)
	if parts == nil {
		return ProjectRepository{}, false
	}
	name, valid := normalizeProjectRepositoryName(parts[2])
	if !valid {
		return ProjectRepository{}, false
	}
	return ProjectRepository{Provider: RepositoryCodeberg, Owner: parts[1], Name: name}, true
}

func (r ProjectRepository) URL() string {
	if r.Provider == RepositoryCodeberg {
		return "https://codeberg.org/" + r.Owner + "/" + r.Name
	}
	return (GitHubRepository{Owner: r.Owner, Name: r.Name}).URL()
}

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
	name, valid := normalizeProjectRepositoryName(parts[2])
	if !valid {
		return GitHubRepository{}, false
	}
	return GitHubRepository{Owner: parts[1], Name: name}, true
}

func normalizeProjectRepositoryName(name string) (string, bool) {
	if strings.HasSuffix(strings.ToLower(name), ".git") {
		name = name[:len(name)-4]
	}
	if name == "" || name == "." || name == ".." || len(name) > 100 || strings.HasSuffix(strings.ToLower(name), ".git") {
		return "", false
	}
	return name, true
}

func (r GitHubRepository) URL() string { return "https://github.com/" + r.Owner + "/" + r.Name }
