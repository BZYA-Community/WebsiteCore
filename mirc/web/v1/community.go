package v1

import (
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	. "github.com/alimy/mir/v5"
)

type CommunityLoose struct {
	Labels       func(Get, web.MySubmissionsReq) web.LabelListResp   `mir:"community/labels"`
	Programs     func(Get, web.ProgramListReq) web.ProgramListResp   `mir:"community/programs"`
	CourseChecks func(Get, web.CourseChecksReq) web.CourseChecksResp `mir:"course/checkpoints"`
	Schema       `mir:"v1,chain"`
	Feed         func(Get, web.CommunityFeedReq) web.CommunityFeedResp     `mir:"community/feed"`
	Person       func(Get, web.CommunityPersonReq) web.CommunityPersonResp `mir:"community/person"`
}

type CommunityPriv struct {
	ManualReview     func(Get, web.ManualReviewReq) web.ManualReviewResp        `mir:"admin/audit/manual"`
	ReportContent    func(Post, web.ReportReq) web.ReportResp                   `mir:"community/report"`
	Reports          func(Get, web.ReportsReq) web.ReportsResp                  `mir:"admin/community/reports"`
	ResolveReport    func(Post, web.ReportReq) web.ReportResp                   `mir:"admin/community/report"`
	SaveLabel        func(Post, web.SaveLabelReq) web.LabelResp                 `mir:"admin/community/label"`
	Rewards          func(Get, web.MySubmissionsReq) web.RewardListResp         `mir:"community/rewards"`
	ManageRewards    func(Get, web.MySubmissionsReq) web.RewardListResp         `mir:"admin/community/rewards"`
	SaveReward       func(Post, web.SaveRewardReq) web.RewardResp               `mir:"admin/community/reward"`
	RedeemReward     func(Post, web.ClaimReq) web.OrderResp                     `mir:"community/redeem"`
	SettleReward     func(Post, web.SettleReq) web.OrderResp                    `mir:"admin/community/order"`
	Materials        func(Get, web.MaterialsReq) web.MaterialsResp              `mir:"admin/course/materials"`
	MyProfile        func(Get, web.MyProfileReq) web.CommunityProfileResp       `mir:"community/profile"`
	EditProfile      func(Post, web.EditProfileReq) web.CommunityProfileResp    `mir:"community/profile"`
	ChangeLibrary    func(Post, web.LibraryReq)                                 `mir:"course/library"`
	Dashboard        func(Get, web.MySubmissionsReq) web.DashboardResp          `mir:"community/dashboard"`
	Updates          func(Get, web.MySubmissionsReq) web.CommunityUpdatesResp   `mir:"community/updates"`
	Team             func(Get, web.TeamReq) web.TeamResp                        `mir:"community/team"`
	ChangeTeam       func(Post, web.ChangeTeamReq)                              `mir:"community/team/change"`
	Directory        func(Get, web.DirectoryReq) web.DirectoryResp              `mir:"community/directory"`
	MySubmissions    func(Get, web.MySubmissionsReq) web.MySubmissionsResp      `mir:"community/submissions"`
	SaveProgram      func(Post, web.SaveProgramReq) web.ProgramResp             `mir:"admin/community/program"`
	ProgramRoster    func(Get, web.RosterReq) web.RosterResp                    `mir:"admin/community/roster"`
	Participation    func(Post, web.ParticipationReq) web.ProgramResp           `mir:"community/participation"`
	CourseEdition    func(Get, web.CourseChecksReq) web.CourseEditionResp       `mir:"admin/course/edition"`
	PublishEdition   func(Post, web.PublishEditionReq) web.PublishedEditionResp `mir:"admin/course/edition"`
	SaveCheckpoint   func(Post, web.CheckpointReq) web.CheckpointResp           `mir:"admin/course/checkpoint"`
	AnswerCheckpoint func(Post, web.AnswerReq) web.GradeResp                    `mir:"course/answer"`
	Schema           `mir:"v1,chain"`
	Feedback         func(Post, web.CommunityFeedbackReq) web.CommunityFeedbackResp   `mir:"community/feedback"`
	Wallet           func(Get, web.CommunityWalletReq) web.CommunityWalletResp        `mir:"community/wallet"`
	WalletAction     func(Post, web.CommunityWalletActionReq) web.CommunityWalletResp `mir:"community/wallet"`
}
