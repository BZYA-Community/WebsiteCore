package web

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
)

const (
	githubRESTOrigin          = "https://api.github.com"
	githubWebOrigin           = "https://github.com"
	githubProfileMaxReadme    = 64 << 10
	githubProfileMaxBody      = 512 << 10
	githubProfileRepoLimit    = 6
	githubProfileCacheLimit   = 128
	githubProfileCacheTTL     = 10 * time.Minute
	githubProfileFailureTTL   = 45 * time.Second
	githubProfileFetchTimeout = 32 * time.Second
)

var (
	errGitHubProfileUnavailable = xerror.NewError(23306, "暂时无法读取公开的 GitHub 资料")
	githubPublicRepoName        = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)
)

type cachedGitHubProfile struct {
	profile web.GetUserGitHubProfileResp
	err     error
	until   time.Time
}

type publicGitHubProfiles struct {
	client   *http.Client
	mu       sync.Mutex
	cache    map[int64]cachedGitHubProfile
	refresh  singleflight.Group
	requests chan struct{}
}

func newPublicGitHubProfiles(client *http.Client) *publicGitHubProfiles {
	return &publicGitHubProfiles{client: client, cache: make(map[int64]cachedGitHubProfile), requests: make(chan struct{}, 4)}
}

func (s *looseSrv) GetUserGitHubProfile(req *web.GetUserGitHubProfileReq) (*web.GetUserGitHubProfileResp, error) {
	ctx := req.RequestContext
	if ctx == nil {
		ctx = context.Background()
	}
	accountID, err := s.Ds.PublicUserGitHubID(ctx, req.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && accountID == 0 {
		return nil, web.ErrNoExistUsername
	}
	if err != nil {
		return nil, xerror.ServerError
	}
	profile, err := s.githubProfiles.get(ctx, accountID)
	if err != nil {
		return nil, err
	}
	// An upstream refresh can overlap a ban or an unlink. Recheck before the
	// cached or freshly fetched GitHub content leaves the server.
	currentID, err := s.Ds.PublicUserGitHubID(ctx, req.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && currentID != accountID {
		return nil, web.ErrNoExistUsername
	}
	if err != nil {
		return nil, xerror.ServerError
	}
	return &profile, nil
}

func publicAccountOpen(user *ms.User) bool {
	return user != nil && user.Model != nil && user.ID > 0 && user.IsDel == 0 && user.Status == ms.UserStatusNormal
}

func (s *publicGitHubProfiles) lookup(id int64) (cachedGitHubProfile, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, found := s.cache[id]
	return entry, found && time.Now().Before(entry.until)
}

func (s *publicGitHubProfiles) store(id int64, entry cachedGitHubProfile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.cache[id]; !found && len(s.cache) >= githubProfileCacheLimit {
		var oldestID int64
		var expiration time.Time
		for key, row := range s.cache {
			if expiration.IsZero() || row.until.Before(expiration) {
				oldestID, expiration = key, row.until
			}
		}
		delete(s.cache, oldestID)
	}
	s.cache[id] = entry
}

func (s *publicGitHubProfiles) get(ctx context.Context, id int64) (web.GetUserGitHubProfileResp, error) {
	if row, found := s.lookup(id); found {
		return row.profile, row.err
	}
	result := s.refresh.DoChan(strconv.FormatInt(id, 10), func() (any, error) {
		if row, found := s.lookup(id); found {
			return row.profile, row.err
		}
		select {
		case s.requests <- struct{}{}:
			defer func() { <-s.requests }()
		default:
			return nil, errGitHubProfileUnavailable
		}
		// Concurrent profile readers share the same bounded refresh even if the
		// first page closes while GitHub is responding.
		request, cancel := context.WithTimeout(context.WithoutCancel(ctx), githubProfileFetchTimeout)
		defer cancel()
		profile, err := s.fetch(request, id)
		ttl := githubProfileCacheTTL
		if err != nil {
			ttl = githubProfileFailureTTL
		}
		s.store(id, cachedGitHubProfile{profile: profile, err: err, until: time.Now().Add(ttl)})
		return profile, err
	})
	select {
	case completed := <-result:
		if completed.Err != nil {
			return web.GetUserGitHubProfileResp{}, completed.Err
		}
		return completed.Val.(web.GetUserGitHubProfileResp), nil
	case <-ctx.Done():
		return web.GetUserGitHubProfileResp{}, errGitHubProfileUnavailable
	}
}

func (s *publicGitHubProfiles) fetch(ctx context.Context, id int64) (web.GetUserGitHubProfileResp, error) {
	var identity githubIdentity
	if err := s.fetchJSON(ctx, "/user/"+strconv.FormatInt(id, 10), &identity); err != nil || !identity.valid() || identity.ID != id {
		return web.GetUserGitHubProfileResp{}, errGitHubProfileUnavailable
	}
	profile := web.GetUserGitHubProfileResp{Login: identity.Login, URL: githubWebOrigin + "/" + identity.Login}
	if document, base := s.readme(ctx, identity.Login); document != "" {
		profile.Readme, profile.ReadmeBase = document, base
		return profile, nil
	}
	var repos []struct {
		Name        string             `json:"name"`
		Description string             `json:"description"`
		Language    string             `json:"language"`
		Stars       int                `json:"stargazers_count"`
		Private     bool               `json:"private"`
		Visibility  string             `json:"visibility"`
		Owner       struct{ ID int64 } `json:"owner"`
	}
	query := url.Values{"type": {"owner"}, "sort": {"updated"}, "per_page": {strconv.Itoa(githubProfileRepoLimit)}}
	if err := s.fetchJSON(ctx, "/users/"+identity.Login+"/repos?"+query.Encode(), &repos); err != nil {
		return web.GetUserGitHubProfileResp{}, errGitHubProfileUnavailable
	}
	for _, repo := range repos {
		if repo.Private || repo.Owner.ID != id || repo.Visibility != "" && repo.Visibility != "public" ||
			!githubPublicRepoName.MatchString(repo.Name) || repo.Name == "." || repo.Name == ".." {
			continue
		}
		profile.Repositories = append(profile.Repositories, web.PublicGitHubRepositoryInfo{
			Name: repo.Name, URL: profile.URL + "/" + repo.Name, Description: repo.Description, Language: repo.Language, Stars: repo.Stars,
		})
		if len(profile.Repositories) == githubProfileRepoLimit {
			break
		}
	}
	return profile, nil
}

func (s *publicGitHubProfiles) readme(ctx context.Context, login string) (document, base string) {
	var file struct {
		Type     string `json:"type"`
		Encoding string `json:"encoding"`
		Size     int    `json:"size"`
		Content  string `json:"content"`
		Path     string `json:"path"`
		HTMLURL  string `json:"html_url"`
	}
	if err := s.fetchJSON(ctx, "/repos/"+login+"/"+login+"/readme", &file); err != nil ||
		file.Type != "file" || file.Encoding != "base64" || file.Size > githubProfileMaxReadme {
		return "", ""
	}
	data, err := base64.StdEncoding.DecodeString(file.Content)
	if err != nil || len(data) > githubProfileMaxReadme || !utf8.Valid(data) {
		return "", ""
	}
	document = string(data)
	if strings.TrimSpace(document) == "" {
		return "", ""
	}
	return document, githubReadmeBase(login, file.Path, file.HTMLURL)
}

func githubReadmeBase(login, filename, rawURL string) string {
	fileURL, err := url.Parse(rawURL)
	if err != nil || fileURL.Scheme != "https" || fileURL.Host != "github.com" || fileURL.User != nil || path.Clean(fileURL.Path) != fileURL.Path ||
		filename == "" || filename == "." || strings.HasPrefix(filename, "/") || path.Clean(filename) != filename {
		return ""
	}
	prefix := "/" + login + "/" + login + "/blob/"
	if !strings.HasPrefix(strings.ToLower(fileURL.Path), strings.ToLower(prefix)) ||
		!strings.HasSuffix(fileURL.Path, "/"+filename) || len(fileURL.Path) <= len(prefix)+len(filename)+1 {
		return ""
	}
	return (&url.URL{Scheme: "https", Host: "github.com", Path: path.Dir(fileURL.Path) + "/"}).String()
}

func (s *publicGitHubProfiles) fetchJSON(ctx context.Context, endpoint string, value any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubRESTOrigin+endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "WebsiteCore")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errGitHubProfileUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, githubProfileMaxBody+1))
	if err != nil || len(data) > githubProfileMaxBody {
		return errGitHubProfileUnavailable
	}
	return json.Unmarshal(data, value)
}
