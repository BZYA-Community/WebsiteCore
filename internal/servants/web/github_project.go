package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/githubnet"
)

func repositoryProjectTitle(repo core.GitHubRepository) string {
	return repo.Name[:min(len(repo.Name), projectTitleMaxLength)]
}

var githubRepositoryClient = githubnet.PublicClient

func githubProjectDescription(ctx context.Context, repo core.GitHubRepository) string {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repo.Owner+"/"+repo.Name, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := githubRepositoryClient().Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var repository struct {
		Description string `json:"description"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&repository); err != nil {
		return ""
	}
	// Description is plain text on GitHub and is stored in the Markdown intro.
	var intro strings.Builder
	remaining := projectIntroMaxLength
	for _, char := range strings.Join(strings.Fields(repository.Description), " ") {
		if remaining < 2 {
			break
		}
		if strings.ContainsRune("\\`*_{}[]<>()#+-.!|:$~", char) {
			intro.WriteByte('\\')
			remaining--
		}
		intro.WriteRune(char)
		remaining--
	}
	return intro.String()
}
