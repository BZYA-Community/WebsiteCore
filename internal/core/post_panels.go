package core

import (
	"errors"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

var (
	ErrPanelClosed   = errors.New("the panel no longer takes part")
	ErrPanelAnswered = errors.New("already voted or applied")
	ErrTeamRoleFull  = errors.New("every seat of this role is taken")
)

// PanelState is the part of a panel that changes, as one viewer may see it.
type PanelState struct {
	PostID   int64  `json:"post_id"`
	Kind     string `json:"kind"`
	Closed   bool   `json:"closed"`
	ClosesOn int64  `json:"closes_on,omitempty"`
	// Poll: Counts stays empty until the viewer has voted, owns the poll or it has closed.
	Voters int64   `json:"voters,omitempty"`
	Counts []int64 `json:"counts,omitempty"`
	Voted  []int   `json:"voted,omitempty"`
	// Question: the accepted comment.
	AnswerID int64 `json:"answer_id,omitempty"`
	// Team: people accepted so far, the viewer's own application, and for the owner how many wait.
	Members []*ms.TeamApplication `json:"members,omitempty"`
	Mine    *ms.TeamApplication   `json:"mine,omitempty"`
	Waiting int64                 `json:"waiting,omitempty"`
	// Team: the project it became. Update: the project it belongs to.
	ProjectID    int64  `json:"project_id,omitempty"`
	ProjectTitle string `json:"project_title,omitempty"`
}

type PanelQuery struct {
	Kind          string
	State         string // "", "open" or "closed"
	ProjectID     int64
	Offset, Limit int
}

type PostPanelService interface {
	PanelStates(viewer *ms.User, postIDs []int64) ([]*PanelState, error)
	ListPanelPosts(viewer *ms.User, query PanelQuery) ([]*ms.Post, int64, error)
	VotePanel(actor *ms.User, postID int64, options []int) error
	AcceptAnswer(actor *ms.User, postID, commentID int64) error
	ClosePanel(actor *ms.User, postID int64, closed bool) error
	ApplyTeam(actor *ms.User, postID int64, role int, note string) error
	WithdrawTeam(actor *ms.User, postID int64) error
	DecideTeam(actor *ms.User, applicationID int64, accept bool) error
	TeamApplications(actor *ms.User, postID int64) ([]*ms.TeamApplication, error)
	// AnnounceProjectUpdates tells followers about updates that became public.
	AnnounceProjectUpdates() error
	ListProjectReleases(projectID int64) ([]*ms.ProjectRelease, error)
	// NextProjectsToSync claims the repositories that were checked longest ago.
	NextProjectsToSync(olderThan int64, limit int) ([]*ms.Project, error)
	SaveProjectReleases(projectID int64, releases []*ms.ProjectRelease) error
}
