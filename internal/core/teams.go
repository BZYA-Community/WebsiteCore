package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type WorkCredit struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
}
type TeamAction struct {
	Action    string `json:"action"`
	ProjectID int64  `json:"project_id"`
	InviteID  int64  `json:"invite_id"`
	WorkCredit
}
type Invitation struct {
	ID        int64            `json:"id"`
	ProjectID int64            `json:"project_id"`
	Title     string           `json:"title"`
	Kind      string           `json:"kind"`
	Role      string           `json:"role"`
	Incoming  bool             `json:"incoming"`
	PeerID    int64            `json:"-"`
	Peer      *ms.UserFormated `gorm:"-" json:"peer"`
}
type TeamOverview struct {
	Invitations []*Invitation `json:"invitations"`
}
type Directory struct {
	People []*ms.UserFormated `json:"people"`
}
type TeamService interface {
	TeamOverview(context.Context, *ms.User, int64) (*TeamOverview, error)
	ChangeTeam(context.Context, *ms.User, TeamAction) error
	FindCollaborators(context.Context, *ms.User, string, string) (*Directory, error)
}
