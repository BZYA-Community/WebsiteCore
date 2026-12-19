package core

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// ValidWorkContent is used for typed publications after normalizing repository
// URLs. Only legacy imported projects may keep arbitrary non-repository links.
func ValidWorkContent(kind, link, body string) bool {
	if utf8.RuneCountInString(link) > 2048 {
		return false
	}
	hasBody := strings.TrimSpace(body) != ""
	switch kind {
	case "paper":
		if !hasBody {
			return false
		}
		if link == "" {
			return true
		}
		u, err := url.ParseRequestURI(link)
		return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
	case "project":
		if link == "" {
			return hasBody
		}
		_, ok := ParseProjectRepository(link)
		return ok
	}
	return false
}

type ProjectCreateInput struct {
	CreatorRole string
	Invites     []WorkCredit
	Project     *ms.Project
	Images      []*ms.ProjectImage
	Tags        []*ms.ProjectTag
	Post        *ms.Post
	Contents    []*ms.PostContent
}

type ProjectUpdateInput struct {
	Subject *int
	Project *ms.Project
	Images  []*ms.ProjectImage
	Tags    []*ms.ProjectTag
	// PersistMedia runs only after transactional permission and ownership checks.
	PersistMedia func() error
	// Post is the committed linked post, for cache and search synchronization.
	Post *ms.Post
}

type ProjectService interface {
	ListProjects(viewer *ms.User, keyword, tag string, followed bool, offset, limit int) ([]*ms.ProjectFormated, int64, error)
	GetProject(viewer *ms.User, id int64) (*ms.ProjectFormated, error)
	GetAuditProjects(actor *ms.User, postIDs []int64) (map[int64]*ms.ProjectFormated, error)
	CreateProject(actor *ms.User, input *ProjectCreateInput) (*ms.Project, *ms.Post, error)
	UpdateProject(actor *ms.User, input *ProjectUpdateInput) (*ms.ProjectFormated, error)
	SetProjectFollow(projectID, userID int64, follow bool) (bool, int64, error)
}
