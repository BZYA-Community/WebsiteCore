package ms

import "github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"

const (
	ContentTypePanel = dbr.ContentTypePanel

	PanelPoll     = dbr.PanelPoll
	PanelQuestion = dbr.PanelQuestion
	PanelTeam     = dbr.PanelTeam
	PanelUpdate   = dbr.PanelUpdate

	TeamPending   = dbr.TeamPending
	TeamAccepted  = dbr.TeamAccepted
	TeamDeclined  = dbr.TeamDeclined
	TeamWithdrawn = dbr.TeamWithdrawn
)

type (
	PanelSpec       = dbr.PanelSpec
	PostPanel       = dbr.PostPanel
	TeamRole        = dbr.TeamRole
	TeamApplication = dbr.TeamApplication
	ProjectRelease  = dbr.ProjectRelease
)

var (
	ErrPanelInvalid = dbr.ErrPanelInvalid
	ParsePanel      = dbr.ParsePanel
)
