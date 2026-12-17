package ms

import "github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"

const (
	EventHackathon = dbr.EventHackathon
	EventContest   = dbr.EventContest
	EventTalk      = dbr.EventTalk
	EventMeetup    = dbr.EventMeetup

	DigestPost    = dbr.DigestPost
	DigestProject = dbr.DigestProject
	DigestColumn  = dbr.DigestColumn
)

type (
	Event      = dbr.Event
	Digest     = dbr.Digest
	DigestItem = dbr.DigestItem
)
