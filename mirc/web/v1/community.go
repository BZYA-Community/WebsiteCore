package v1

import (
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	. "github.com/alimy/mir/v5"
)

// Community serves what posts and projects do together: panels and timelines.
type Community struct {
	Schema `mir:"v1,chain"`

	// PanelStates 动态互动块的当前状态
	PanelStates func(Get, web.PanelStatesReq) web.PanelStatesResp `mir:"post/panels"`
	// PanelPosts 按互动块类型浏览动态(招募/求助)
	PanelPosts func(Get, web.PanelPostsReq) web.PanelPostsResp `mir:"post/panel/list"`
	// VotePanel 投票
	VotePanel func(Post, web.VotePanelReq) web.PanelStatesResp `mir:"post/panel/vote"`
	// AcceptAnswer 采纳回答
	AcceptAnswer func(Post, web.AcceptAnswerReq) web.PanelStatesResp `mir:"post/panel/answer"`
	// ClosePanel 结束投票、停止或恢复招募
	ClosePanel func(Post, web.ClosePanelReq) web.PanelStatesResp `mir:"post/panel/close"`
	// ApplyTeam 报名加入队伍
	ApplyTeam func(Post, web.ApplyTeamReq) web.PanelStatesResp `mir:"team/apply"`
	// WithdrawTeam 撤回报名或退出队伍
	WithdrawTeam func(Post, web.PanelActionReq) web.PanelStatesResp `mir:"team/withdraw"`
	// DecideTeam 通过或婉拒报名
	DecideTeam func(Post, web.DecideTeamReq) `mir:"team/decide"`
	// TeamApplications 队伍发起人查看报名
	TeamApplications func(Get, web.PanelActionReq) web.TeamApplicationsResp `mir:"team/applications"`
	// ProjectTimeline 项目进展与版本发布
	ProjectTimeline func(Get, web.ProjectTimelineReq) web.ProjectTimelineResp `mir:"project/timeline"`
}
