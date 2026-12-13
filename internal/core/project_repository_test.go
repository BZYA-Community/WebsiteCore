package core

import "testing"

func TestParseGitHubRepository(t *testing.T) {
	for _, test := range []struct{ raw, canonical string }{
		{" http://WWW.GITHUB.COM/Example-org/repo_name.git/ ", "https://github.com/Example-org/repo_name"},
		{"github.com/example/repo.v2", "https://github.com/example/repo.v2"},
		{"https://github.com.example.test/example/repo", ""},
		{"https://example.test@github.com/example/repo", ""},
		{"https://github.com:443/example/repo", ""},
		{"https://github.com/example/repo/issues", ""},
		{"https://github.com/example/repo?foo=bar", ""},
		{"https://github.com/example/%2e%2e", ""},
		{"https://github.com/example/..", ""},
		{"https://github.com/example/repo.git.git", ""},
	} {
		t.Run(test.raw, func(t *testing.T) {
			repo, ok := ParseGitHubRepository(test.raw)
			if ok != (test.canonical != "") || ok && repo.URL() != test.canonical {
				t.Fatalf("repository = %+v, valid = %t, want %q", repo, ok, test.canonical)
			}
		})
	}
}

func TestParseCodebergProjectRepository(t *testing.T) {
	for _, test := range []struct{ raw, canonical string }{
		{" https://Codeberg.org/name_with.dots/project.git/ ", "https://codeberg.org/name_with.dots/project"},
		{"https://codeberg.org/forgejo/forgejo", "https://codeberg.org/forgejo/forgejo"},
		{"http://codeberg.org/forgejo/forgejo", ""},
		{"codeberg.org/forgejo/forgejo", ""},
		{"https://codeberg.org.example.test/forgejo/forgejo", ""},
		{"https://example.test@codeberg.org/forgejo/forgejo", ""},
		{"https://codeberg.org:443/forgejo/forgejo", ""},
		{"https://codeberg.org/forgejo/forgejo/issues", ""},
		{"https://codeberg.org/forgejo/forgejo#readme", ""},
		{"https://codeberg.org/forgejo/%2e%2e", ""},
		{"https://codeberg.org/forgejo/..", ""},
	} {
		t.Run(test.raw, func(t *testing.T) {
			repo, ok := ParseProjectRepository(test.raw)
			if ok != (test.canonical != "") || ok && (repo.URL() != test.canonical || repo.Provider != RepositoryCodeberg) {
				t.Fatalf("repository = %+v, valid = %t, want %q", repo, ok, test.canonical)
			}
		})
	}
}
