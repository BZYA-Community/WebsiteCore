package web

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"gorm.io/gorm"
)

func TestGitHubPublicProfilePrefersAndCachesREADME(t *testing.T) {
	const readme = "    preserve indentation\n\n[Go](doc.md)\n"
	const login = "NewName"
	var requests []string
	client := &http.Client{Transport: githubMockTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.URL.Host != "api.github.com" || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
			return nil, errors.New("public profile attempted to send credentials or fetch a non-GitHub URL")
		}
		requests = append(requests, req.URL.Path)
		switch req.URL.Path {
		case "/user/100":
			return githubFixtureResponse(200, `{"id":100,"login":"NewName"}`), nil
		case "/repos/NewName/NewName/readme":
			file, err := json.Marshal(map[string]any{
				"type": "file", "encoding": "base64", "size": len(readme),
				"content": base64.StdEncoding.EncodeToString([]byte(readme)),
				"path":    ".github/README.md", "html_url": "https://github.com/NewName/newname/blob/trunk/.github/README.md",
			})
			if err != nil {
				return nil, err
			}
			return githubFixtureResponse(200, string(file)), nil
		default:
			return nil, fmt.Errorf("README was available but the service requested %s", req.URL.Path)
		}
	})}
	s := newPublicGitHubProfiles(client)
	for range 2 {
		profile, err := s.get(t.Context(), 100)
		if err != nil || profile.Login != login || profile.Readme != readme || profile.URL != "https://github.com/NewName" ||
			profile.ReadmeBase != "https://github.com/NewName/newname/blob/trunk/.github/" || len(profile.Repositories) > 0 {
			t.Fatalf("unexpected README profile: %+v, err=%v", profile, err)
		}
	}
	if len(requests) != 2 {
		t.Fatalf("expected numeric identity and README requests once, got %v", requests)
	}
}

func TestGitHubPublicProfileFallsBackToOwnedPublicRepos(t *testing.T) {
	const repos = `[
		{"name":"public-project","description":"a public project","language":"Go","stargazers_count":15,"owner":{"id":200},"private":false,"visibility":"public"},
		{"name":"private-project","owner":{"id":200},"private":true},
		{"name":"internal-project","owner":{"id":200},"visibility":"internal"},
		{"name":"someone-elses-project","owner":{"id":201},"private":false},
		{"name":"../invalid","owner":{"id":200},"private":false}]
	`
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"missing", http.StatusNotFound, `{}`},
		{"blank", http.StatusOK, `{"type":"file","encoding":"base64","content":"IAo="}`},
		{"oversized", http.StatusOK, `{"type":"file","encoding":"base64","size":65537,"content":"YQ=="}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newPublicGitHubProfiles(&http.Client{Transport: githubMockTransport(func(req *http.Request) (*http.Response, error) {
				switch req.URL.Path {
				case "/user/200":
					return githubFixtureResponse(200, `{"id":200,"login":"project-owner"}`), nil
				case "/repos/project-owner/project-owner/readme":
					return githubFixtureResponse(tc.status, tc.body), nil
				case "/users/project-owner/repos":
					if req.URL.Query().Get("type") != "owner" || req.URL.Query().Get("per_page") != "6" {
						return nil, errors.New("repository request was not limited to a page of owned repositories")
					}
					return githubFixtureResponse(200, repos), nil
				default:
					return nil, fmt.Errorf("unexpected request %s", req.URL.Path)
				}
			})})
			profile, err := s.get(t.Context(), 200)
			want := model.PublicGitHubRepositoryInfo{Name: "public-project", URL: "https://github.com/project-owner/public-project", Description: "a public project", Language: "Go", Stars: 15}
			if err != nil || profile.Readme != "" || len(profile.Repositories) != 1 || profile.Repositories[0] != want {
				t.Fatalf("unexpected public repository profile: %+v, err=%v", profile, err)
			}
		})
	}
}

type profileAccessFixture struct {
	core.DataService
	user       *ms.User
	bindings   []int64
	profileErr error
}

func (f *profileAccessFixture) GetUserByUsername(string) (*ms.User, error) { return f.user, nil }

func (f *profileAccessFixture) GetUserByID(int64) (*ms.User, error) { return f.user, nil }

func (f *profileAccessFixture) PublicUserGitHubID(context.Context, string) (int64, error) {
	if f.profileErr != nil {
		return 0, f.profileErr
	}
	value := f.bindings[0]
	f.bindings = f.bindings[1:]
	return value, nil
}

func TestClosedProfilesRejectActivityAndGitHubData(t *testing.T) {
	fixture := &profileAccessFixture{
		user:       &ms.User{Model: &ms.Model{ID: 123}, Status: ms.UserStatusClosed},
		profileErr: gorm.ErrRecordNotFound,
	}
	servant := &looseSrv{DaoServant: &base.DaoServant{Ds: fixture, Views: content.New(fixture)}}
	if _, err := servant.GetUserProfile(&model.GetUserProfileReq{Username: "closed"}); err != model.ErrNoExistUsername {
		t.Fatalf("closed account profile result: %v", err)
	}
	if _, err := servant.GetUserTweets(&model.GetUserTweetsReq{Username: "closed"}); err != model.ErrNoExistUsername {
		t.Fatalf("closed account activity result: %v", err)
	}
	if _, err := servant.GetUserGitHubProfile(&model.GetUserGitHubProfileReq{Username: "closed"}); err != model.ErrNoExistUsername {
		t.Fatalf("closed account GitHub result: %v", err)
	}
	follows := &followshipSrv{DaoServant: servant.DaoServant}
	if _, err := follows.ListFollows(&model.ListFollowsReq{Username: "closed"}); err != model.ErrNoExistUsername {
		t.Fatalf("closed account followers result: %v", err)
	}
	if _, err := follows.ListFollowings(&model.ListFollowingsReq{Username: "closed"}); err != model.ErrNoExistUsername {
		t.Fatalf("closed account followings result: %v", err)
	}
	columns := &columnsLooseSrv{DaoServant: servant.DaoServant}
	if _, err := columns.Columns(&model.ColumnsReq{AuthorID: 123}); err != model.ErrNoExistUsername {
		t.Fatalf("closed account's public column listing result: %v", err)
	}
}

func TestGitHubProfileRechecksBindingAfterRefresh(t *testing.T) {
	fixture := &profileAccessFixture{bindings: []int64{100, 0}}
	client := &http.Client{Transport: githubMockTransport(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/user/100":
			return githubFixtureResponse(200, `{"id":100,"login":"alice"}`), nil
		case "/repos/alice/alice/readme":
			return githubFixtureResponse(200, `{"type":"file","encoding":"base64","content":"aGk="}`), nil
		default:
			return nil, fmt.Errorf("unexpected GitHub path: %s", req.URL.Path)
		}
	})}
	servant := &looseSrv{DaoServant: &base.DaoServant{Ds: fixture}, githubProfiles: newPublicGitHubProfiles(client)}
	if _, err := servant.GetUserGitHubProfile(&model.GetUserGitHubProfileReq{Username: "alice"}); err != model.ErrNoExistUsername {
		t.Fatalf("in-flight unlink allowed public GitHub data: %v", err)
	}
}
