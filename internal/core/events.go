package core

import (
	"errors"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

var (
	ErrEventClosed = errors.New("the event takes no more signups")
	ErrEventFull   = errors.New("the event is full")
)

type EventService interface {
	// ListEvents returns what is coming (soonest first) or what is over (latest first).
	ListEvents(viewer *ms.User, past bool, offset, limit int) ([]*ms.Event, int64, error)
	GetEvent(viewer *ms.User, id int64) (*ms.Event, error)
	SaveEvent(actor *ms.User, event *ms.Event) (*ms.Event, error)
	// EventAction is "cancel", "restore" or "delete".
	EventAction(actor *ms.User, id int64, action string) error
	SignUpEvent(actor *ms.User, id int64, join bool) error
	RemindEvents() error
}

type DigestService interface {
	ListDigests(drafts bool, offset, limit int) ([]*ms.Digest, int64, error)
	// GetDigest returns an issue and its items; id 0 is the latest published one.
	GetDigest(id int64, drafts bool) (*ms.Digest, []*ms.DigestItem, error)
	SaveDigest(actor *ms.User, digest *ms.Digest, items []*ms.DigestItem, publish bool) error
	// DraftDigest gathers the week starting at weekOn unless it exists already.
	// It returns 0 when nothing happened that week.
	DraftDigest(weekOn int64) (int64, error)
}
