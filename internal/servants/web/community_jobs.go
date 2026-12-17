package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

const (
	releaseSyncEvery = 6 * time.Hour
	releaseSyncBatch = 8
)

// scheduleCommunityJobs adds to the manager that StopReviewJobs stops.
func scheduleCommunityJobs(manager *cron.Cron) {
	manager.Schedule(cron.Every(time.Minute), cron.FuncJob(func() {
		if err := _ds.RemindEvents(); err != nil {
			logrus.WithError(err).Error("event reminders could not be sent")
		}
	}))
	manager.Schedule(cron.Every(time.Hour), cron.FuncJob(func() {
		if _, err := _ds.DraftDigest(lastWeek(time.Now())); err != nil {
			logrus.WithError(err).Error("the weekly digest could not be drafted")
		}
	}))
	if !conf.ProjectsEnabled() {
		return
	}
	manager.Schedule(cron.Every(time.Minute), cron.FuncJob(func() {
		if err := _ds.AnnounceProjectUpdates(); err != nil {
			logrus.WithError(err).Error("project updates could not be announced")
		}
	}))
	manager.Schedule(cron.Every(10*time.Minute), cron.FuncJob(syncProjectReleases))
}

func syncProjectReleases() {
	projects, err := _ds.NextProjectsToSync(time.Now().Add(-releaseSyncEvery).Unix(), releaseSyncBatch)
	if err != nil {
		logrus.WithError(err).Error("project release sync could not start")
		return
	}
	for _, project := range projects {
		repository, ok := core.ParseProjectRepository(project.URL)
		if !ok {
			continue
		}
		// What was stored before stays when the repository cannot be reached.
		releases, ok := fetchReleases(context.Background(), repository)
		if !ok {
			continue
		}
		if err := _ds.SaveProjectReleases(project.ID, releases); err != nil {
			logrus.WithError(err).WithField("project_id", project.ID).Error("project releases could not be stored")
		}
	}
}

var releaseTag = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._+/-]{0,63}$`)

func fetchReleases(ctx context.Context, repository core.ProjectRepository) ([]*ms.ProjectRelease, bool) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, address := githubRepositoryClient(), "https://api.github.com/repos/"+repository.Owner+"/"+repository.Name+"/releases?per_page=20"
	if repository.Provider == core.RepositoryCodeberg {
		client, address = codebergRepositoryClient, "https://codeberg.org/api/v1/repos/"+repository.Owner+"/"+repository.Name+"/releases?limit=20"
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, false
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "WebsiteCore project card")
	response, err := client.Do(request)
	if err != nil {
		return nil, false
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, false
	}
	return parseReleases(io.LimitReader(response.Body, 2<<20), repository)
}

// parseReleases keeps only tag, date and an address on the repository itself.
// Names and notes are written elsewhere and have not been reviewed here.
func parseReleases(body io.Reader, repository core.ProjectRepository) ([]*ms.ProjectRelease, bool) {
	var listed []struct {
		Tag         string    `json:"tag_name"`
		URL         string    `json:"html_url"`
		PublishedAt time.Time `json:"published_at"`
		Draft       bool      `json:"draft"`
	}
	if json.NewDecoder(body).Decode(&listed) != nil {
		return nil, false
	}
	releases := []*ms.ProjectRelease{}
	for _, item := range listed {
		if item.Draft || item.PublishedAt.Unix() <= 0 || len(item.URL) > 500 || !releaseTag.MatchString(item.Tag) ||
			!strings.HasPrefix(strings.ToLower(item.URL), strings.ToLower(repository.URL())+"/releases/") {
			continue
		}
		releases = append(releases, &ms.ProjectRelease{Tag: item.Tag, URL: item.URL, PublishedOn: item.PublishedAt.Unix()})
	}
	return releases, true
}
