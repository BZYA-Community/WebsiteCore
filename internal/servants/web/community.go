package web

import (
	"net/http"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/gin-gonic/gin"
)

type communityLooseSrv struct {
	api.UnimplementedCommunityLooseServant
	*base.DaoServant
}
type communityPrivSrv struct {
	oss core.ObjectStorageService
	api.UnimplementedCommunityPrivServant
	*base.DaoServant
}

func communityRequest(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	limit := int64(64 << 10)
	if c.FullPath() == "/v1/admin/course/edition" {
		limit = 8 << 20
	}
	if c.FullPath() == "/v1/admin/community/program" {
		limit = 256 << 10
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	c.Next()
}

func (*communityLooseSrv) Chain() gin.HandlersChain {
	return gin.HandlersChain{communityRequest, chain.JwtLoose(), chain.Authorize()}
}

func (*communityPrivSrv) Chain() gin.HandlersChain {
	return gin.HandlersChain{communityRequest, chain.JWT(), chain.Authorize()}
}

func (s *communityLooseSrv) Feed(r *web.CommunityFeedReq) (*web.CommunityFeedResp, error) {
	res, err := s.Ds.CommunityFeed(r.Context, r.User, r.CommunityQuery)
	return res, reviewError(err)
}

func (s *communityLooseSrv) Person(r *web.CommunityPersonReq) (*web.CommunityPersonResp, error) {
	user, err := s.Ds.GetUserByID(r.ID)
	if err != nil || !publicAccountOpen(user) {
		return nil, web.ErrNoExistUsername
	}
	profile, err := s.Ds.CommunityProfile(r.User, user.ID, false)
	if err != nil {
		return nil, reviewError(err)
	}
	out := &web.CommunityPersonResp{User: user.Format(), Profile: profile}
	if r.User != nil && r.User.ID != user.ID {
		out.User.IsFollowing = s.Ds.IsFollow(r.User.ID, user.ID)
		out.CanChat = r.User.CanChatWith(user)
	}
	return out, nil
}

func (s *communityPrivSrv) Feedback(r *web.CommunityFeedbackReq) (*web.CommunityFeedbackResp, error) {
	res, err := s.Ds.SetCommunityFeedback(r.Context, r.User, r.CommunityFeedback)
	return res, reviewError(err)
}

func (s *communityPrivSrv) MySubmissions(r *web.MySubmissionsReq) (*web.MySubmissionsResp, error) {
	out, err := s.Ds.MySubmissions(r.Context, r.User, r.Offset)
	return out, reviewError(err)
}

func (s *communityPrivSrv) Wallet(r *web.CommunityWalletReq) (*web.CommunityWalletResp, error) {
	res, err := s.Ds.CommunityWallet(r.Context, r.User, "")
	return res, reviewError(err)
}

func (s *communityPrivSrv) WalletAction(r *web.CommunityWalletActionReq) (*web.CommunityWalletResp, error) {
	res, err := s.Ds.CommunityWallet(r.Context, r.User, r.Action)
	return res, reviewError(err)
}

func (s *communityLooseSrv) Programs(r *web.ProgramListReq) (*web.ProgramListResp, error) {
	res, err := s.Ds.Programs(r.Context, r.User, r.ProgramRequest)
	return res, reviewError(err)
}

func (s *communityPrivSrv) ChangeLibrary(r *web.LibraryReq) error {
	return reviewError(s.Ds.ChangeLibrary(r.Context, r.User, r.LibraryAction))
}

func (s *communityLooseSrv) CourseChecks(r *web.CourseChecksReq) (*web.CourseChecksResp, error) {
	res, err := s.Ds.CourseChecks(r.Context, r.User, r.CourseID)
	return res, reviewError(err)
}

func (s *communityPrivSrv) SaveProgram(r *web.SaveProgramReq) (*web.ProgramResp, error) {
	p := &r.Program
	if err := requireVisibleName(p.Title); err != nil {
		return nil, err
	}
	if err := validateTextFormatting(p.Category, p.Description, p.Organizer, p.Summary, p.Audience, p.Location, p.MoreURL); err != nil {
		return nil, err
	}
	if len(p.Images) > core.MaxProgramImages || len(p.Agenda) > 40 {
		return nil, xerror.InvalidParams
	}
	for _, a := range p.Agenda {
		if err := requireVisibleText(a.Title); err != nil {
			return nil, err
		}
		if err := validateTextFormatting(a.Time, a.Speaker, a.Detail); err != nil {
			return nil, err
		}
	}
	var err error
	if p.Cover, err = s.publicImage(p.Cover); err != nil {
		return nil, err
	}
	for i := range p.Images {
		if p.Images[i].URL, err = s.publicImage(p.Images[i].URL); err != nil {
			return nil, err
		}
	}
	res, err := s.Ds.SaveProgram(r.Context, r.User, *p)
	return res, reviewError(err)
}

func (s *communityPrivSrv) ProgramRoster(r *web.RosterReq) (*web.RosterResp, error) {
	res, err := s.Ds.ProgramRoster(r.Context, r.User, r.ProgramID, r.Offset)
	return res, reviewError(err)
}

func (s *communityPrivSrv) Participation(r *web.ParticipationReq) (*web.ProgramResp, error) {
	res, err := s.Ds.ChangeParticipation(r.Context, r.User, r.Participation)
	return res, reviewError(err)
}

func (s *communityPrivSrv) SaveCheckpoint(r *web.CheckpointReq) (*web.CheckpointResp, error) {
	res, err := s.Ds.SaveCheckpoint(r.Context, r.User, r.CheckpointInput)
	return res, reviewError(err)
}

func (s *communityPrivSrv) AnswerCheckpoint(r *web.AnswerReq) (*web.GradeResp, error) {
	res, err := s.Ds.AnswerCheckpoint(r.Context, r.User, r.Answer)
	return res, reviewError(err)
}

func (s *communityPrivSrv) Team(r *web.TeamReq) (*web.TeamResp, error) {
	out, err := s.Ds.TeamOverview(r.Context, r.User, r.ProjectID)
	return out, reviewError(err)
}

func (s *communityPrivSrv) ChangeTeam(r *web.ChangeTeamReq) error {
	return reviewError(s.Ds.ChangeTeam(r.Context, r.User, r.TeamAction))
}

func (s *communityPrivSrv) Directory(r *web.DirectoryReq) (*web.DirectoryResp, error) {
	out, err := s.Ds.FindCollaborators(r.Context, r.User, r.Topic, r.Query)
	return out, reviewError(err)
}

func (s *communityPrivSrv) ManualReview(r *web.ManualReviewReq) (*web.ManualReviewResp, error) {
	out, err := s.Ds.ManualReviews(r.Context, r.User, r.ManualReviewQuery)
	return out, reviewError(err)
}

func (s *communityPrivSrv) Updates(r *web.MySubmissionsReq) (*web.CommunityUpdatesResp, error) {
	out, err := s.Ds.CommunityUpdates(r.Context, r.User)
	return out, reviewError(err)
}

func (s *communityPrivSrv) Dashboard(r *web.MySubmissionsReq) (*web.DashboardResp, error) {
	out, err := s.Ds.MyDashboard(r.Context, r.User, r.Offset)
	return out, reviewError(err)
}
