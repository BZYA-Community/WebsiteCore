package web

import (
	"errors"
	"strconv"
	"strings"
	"time"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const maxPanelStates = 60

type communitySrv struct {
	api.UnimplementedCommunityServant
	*base.DaoServant
}

func (s *communitySrv) Chain() gin.HandlersChain {
	return gin.HandlersChain{chain.JwtLoose(), chain.Authorize()}
}

func communityError(err error) error {
	switch {
	case errors.Is(err, core.ErrPanelClosed):
		return web.ErrPanelClosed
	case errors.Is(err, core.ErrPanelAnswered):
		return web.ErrPanelAnswered
	case errors.Is(err, core.ErrTeamRoleFull):
		return web.ErrTeamRoleFull
	case errors.Is(err, ms.ErrPanelInvalid):
		return web.ErrPanelInvalid
	case errors.Is(err, gorm.ErrRecordNotFound):
		return web.ErrCommunityNotFound
	}
	return reviewError(err)
}

// extractPanel takes the panel out of submitted contents and returns it checked
// and rewritten, so that only what was understood gets stored.
func extractPanel(contents []*web.PostContentItem) (rest []*web.PostContentItem, panel *web.PostContentItem, err error) {
	for _, item := range contents {
		if item == nil || item.Type != ms.ContentTypePanel {
			rest = append(rest, item)
			continue
		}
		if panel != nil {
			return nil, nil, web.ErrPanelInvalid
		}
		spec, err := ms.ParsePanel(item.Content)
		if err != nil || spec.Normalize(time.Now().Unix()) != nil || (spec.Kind == ms.PanelUpdate && !conf.ProjectsEnabled()) {
			return nil, nil, web.ErrPanelInvalid
		}
		// Panels come after everything that was written.
		panel = &web.PostContentItem{Content: spec.String(), Type: ms.ContentTypePanel, Sort: 1000}
	}
	return rest, panel, nil
}

func (s *communitySrv) states(viewer *ms.User, ids ...int64) (*web.PanelStatesResp, error) {
	states, err := s.Ds.PanelStates(viewer, ids)
	return &web.PanelStatesResp{Items: states}, communityError(err)
}

func (s *communitySrv) PanelStates(r *web.PanelStatesReq) (*web.PanelStatesResp, error) {
	parts := strings.Split(r.IDs, ",")
	if len(parts) > maxPanelStates {
		return nil, xerror.InvalidParams
	}
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || id <= 0 {
			return nil, xerror.InvalidParams
		}
		ids = append(ids, id)
	}
	return s.states(r.User, ids...)
}

func (s *communitySrv) formatPosts(viewer *ms.User, posts []*ms.Post) ([]*ms.PostFormated, error) {
	formatted, err := s.Ds.MergePosts(posts)
	if err != nil {
		return nil, err
	}
	viewerID := int64(-1)
	if viewer != nil {
		viewerID = viewer.ID
	}
	return formatted, s.PrepareTweets(viewerID, formatted)
}

func (s *communitySrv) PanelPosts(r *web.PanelPostsReq) (*web.PanelPostsResp, error) {
	posts, total, err := s.Ds.ListPanelPosts(r.User, core.PanelQuery{Kind: r.Kind, State: r.State, Offset: (r.Page - 1) * r.PageSize, Limit: r.PageSize})
	if err != nil {
		return nil, communityError(err)
	}
	ids := make([]int64, 0, len(posts))
	for _, post := range posts {
		ids = append(ids, post.ID)
	}
	items, err := s.formatPosts(r.User, posts)
	if err != nil {
		return nil, communityError(err)
	}
	states, err := s.Ds.PanelStates(r.User, ids)
	return &web.PanelPostsResp{Items: items, States: states, Total: total}, communityError(err)
}

func (s *communitySrv) VotePanel(r *web.VotePanelReq) (*web.PanelStatesResp, error) {
	if err := s.Ds.VotePanel(r.User, r.ID, r.Options); err != nil {
		return nil, communityError(err)
	}
	return s.states(r.User, r.ID)
}

func (s *communitySrv) AcceptAnswer(r *web.AcceptAnswerReq) (*web.PanelStatesResp, error) {
	if err := s.Ds.AcceptAnswer(r.User, r.ID, r.CommentID); err != nil {
		return nil, communityError(err)
	}
	return s.states(r.User, r.ID)
}

func (s *communitySrv) ClosePanel(r *web.ClosePanelReq) (*web.PanelStatesResp, error) {
	if err := s.Ds.ClosePanel(r.User, r.ID, r.Closed); err != nil {
		return nil, communityError(err)
	}
	return s.states(r.User, r.ID)
}

func (s *communitySrv) ApplyTeam(r *web.ApplyTeamReq) (*web.PanelStatesResp, error) {
	if err := validateTextFormatting(r.Note); err != nil {
		return nil, err
	}
	if err := s.Ds.ApplyTeam(r.User, r.ID, r.Role, r.Note); err != nil {
		return nil, communityError(err)
	}
	return s.states(r.User, r.ID)
}

func (s *communitySrv) WithdrawTeam(r *web.PanelActionReq) (*web.PanelStatesResp, error) {
	if err := s.Ds.WithdrawTeam(r.User, r.ID); err != nil {
		return nil, communityError(err)
	}
	return s.states(r.User, r.ID)
}

func (s *communitySrv) DecideTeam(r *web.DecideTeamReq) error {
	return communityError(s.Ds.DecideTeam(r.User, r.ID, r.Accept))
}

func (s *communitySrv) TeamApplications(r *web.PanelActionReq) (*web.TeamApplicationsResp, error) {
	rows, err := s.Ds.TeamApplications(r.User, r.ID)
	return &web.TeamApplicationsResp{Items: rows}, communityError(err)
}

func (s *communitySrv) ProjectTimeline(r *web.ProjectTimelineReq) (*web.ProjectTimelineResp, error) {
	if !conf.ProjectsEnabled() {
		return nil, web.ErrProjectsDisabled
	}
	if _, err := s.Ds.GetProject(r.User, r.ID); err != nil {
		return nil, communityError(err)
	}
	posts, total, err := s.Ds.ListPanelPosts(r.User, core.PanelQuery{Kind: ms.PanelUpdate, ProjectID: r.ID, Offset: (r.Page - 1) * r.PageSize, Limit: r.PageSize})
	if err != nil {
		return nil, communityError(err)
	}
	updates, err := s.formatPosts(r.User, posts)
	if err != nil {
		return nil, communityError(err)
	}
	resp := &web.ProjectTimelineResp{Updates: updates, Releases: []*ms.ProjectRelease{}, Total: total}
	if r.Page == 1 {
		resp.Releases, err = s.Ds.ListProjectReleases(r.ID)
	}
	return resp, communityError(err)
}
