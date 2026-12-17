package dbr

import "encoding/json"

const (
	EventHackathon = "hackathon"
	EventContest   = "contest"
	EventTalk      = "talk"
	EventMeetup    = "meetup"
)

type Event struct {
	ID          int64  `gorm:"primaryKey" json:"id"`
	CreatorID   int64  `json:"creator_id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Body        string `json:"body"`
	Cover       string `json:"cover"`
	Location    string `json:"location"`
	URL         string `json:"url"`
	StartsOn    int64  `json:"starts_on"`
	EndsOn      int64  `json:"ends_on"`
	SignupUntil int64  `json:"signup_until"`
	Capacity    int    `json:"capacity"`
	Cancelled   bool   `json:"cancelled"`
	CreatedOn   int64  `json:"created_on"`
	ModifiedOn  int64  `json:"modified_on"`
	IsDel       int    `json:"-"`

	// For one viewer.
	SignupCount int64           `gorm:"-" json:"signup_count"`
	SignedUp    bool            `gorm:"-" json:"signed_up"`
	People      []*UserFormated `gorm:"-" json:"people,omitempty"`
}

// MarshalJSON shows the stored object key as an address (#227).
func (e Event) MarshalJSON() ([]byte, error) {
	type plain Event
	shown := plain(e)
	shown.Cover = ObjectURL(e.Cover)
	return json.Marshal(shown)
}

type EventSignup struct {
	EventID    int64 `gorm:"primaryKey;autoIncrement:false"`
	UserID     int64 `gorm:"primaryKey;autoIncrement:false"`
	CreatedOn  int64
	RemindedOn int64
}

const (
	DigestPost    = "post"
	DigestProject = "project"
	DigestColumn  = "column"
)

type Digest struct {
	ID          int64  `gorm:"primaryKey" json:"id"`
	WeekOn      int64  `json:"week_on"`
	Title       string `json:"title"`
	Intro       string `json:"intro"`
	PublishedOn int64  `json:"published_on"`
	EditorID    int64  `json:"-"`
	CreatedOn   int64  `json:"created_on"`
	ModifiedOn  int64  `json:"modified_on"`
}

type DigestItem struct {
	DigestID int64  `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Position int    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Kind     string `json:"kind"`
	TargetID int64  `json:"target_id"`
	Note     string `json:"note"`

	// Whichever the kind says; an item its reader may not see is left out altogether.
	Post    *PostFormated    `gorm:"-" json:"post,omitempty"`
	Project *ProjectFormated `gorm:"-" json:"project,omitempty"`
	Column  *Column          `gorm:"-" json:"column,omitempty"`
}
