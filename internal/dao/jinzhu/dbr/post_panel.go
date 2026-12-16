package dbr

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/textcontent"
)

// ContentTypePanel is a JSON PanelSpec: the interactive part of a post.
const ContentTypePanel PostContentT = 10

const (
	PanelPoll     = "poll"
	PanelQuestion = "question"
	PanelTeam     = "team"
	PanelUpdate   = "update"

	panelMaxOptions = 10
	panelMaxRoles   = 8
	panelMaxSeats   = 20
	panelMaxLabel   = 40
	panelMaxDays    = 366
)

const (
	TeamPending = iota
	TeamAccepted
	TeamDeclined
	TeamWithdrawn
)

var ErrPanelInvalid = errors.New("invalid post panel")

var panelVersion = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._+/-]{0,63}$`)

type TeamRole struct {
	Name  string `json:"name"`
	Seats int    `json:"seats"`
}

// PanelSpec never changes once posted, so it can be reviewed, cached and
// listed together with the rest of the post.
type PanelSpec struct {
	Kind      string     `json:"kind"`
	Options   []string   `json:"options,omitempty"`
	Multiple  bool       `json:"multiple,omitempty"`
	Roles     []TeamRole `json:"roles,omitempty"`
	ClosesOn  int64      `json:"closes_on,omitempty"`
	ProjectID int64      `json:"project_id,omitempty"`
	Version   string     `json:"version,omitempty"`
}

func ParsePanel(raw string) (*PanelSpec, error) {
	if len(raw) > 4096 {
		return nil, ErrPanelInvalid
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	spec := &PanelSpec{}
	if decoder.Decode(spec) != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, ErrPanelInvalid
	}
	return spec, nil
}

// Normalize trims labels and refuses anything that does not belong to the kind.
func (p *PanelSpec) Normalize(now int64) error {
	clean := PanelSpec{Kind: p.Kind}
	if p.ClosesOn != 0 && (p.ClosesOn <= now || p.ClosesOn > now+panelMaxDays*86400) {
		return ErrPanelInvalid
	}
	seen := map[string]bool{}
	label := func(raw string) (string, bool) {
		name := strings.TrimSpace(raw)
		if !textcontent.ValidName(name) || utf8.RuneCountInString(name) > panelMaxLabel || seen[name] {
			return "", false
		}
		seen[name] = true
		return name, true
	}
	switch p.Kind {
	case PanelPoll:
		if len(p.Options) < 2 || len(p.Options) > panelMaxOptions {
			return ErrPanelInvalid
		}
		for _, option := range p.Options {
			name, ok := label(option)
			if !ok {
				return ErrPanelInvalid
			}
			clean.Options = append(clean.Options, name)
		}
		clean.Multiple, clean.ClosesOn = p.Multiple, p.ClosesOn
	case PanelTeam:
		if len(p.Roles) < 1 || len(p.Roles) > panelMaxRoles {
			return ErrPanelInvalid
		}
		for _, role := range p.Roles {
			name, ok := label(role.Name)
			if !ok || role.Seats < 1 || role.Seats > panelMaxSeats {
				return ErrPanelInvalid
			}
			clean.Roles = append(clean.Roles, TeamRole{Name: name, Seats: role.Seats})
		}
		clean.ClosesOn = p.ClosesOn
	case PanelQuestion:
	case PanelUpdate:
		version := strings.TrimSpace(p.Version)
		if p.ProjectID <= 0 || (version != "" && !panelVersion.MatchString(version)) {
			return ErrPanelInvalid
		}
		clean.ProjectID, clean.Version = p.ProjectID, version
	default:
		return ErrPanelInvalid
	}
	*p = clean
	return nil
}

func (p *PanelSpec) String() string {
	raw, _ := json.Marshal(p)
	return string(raw)
}

// Words lists what people wrote into the panel, for review and search.
func (p *PanelSpec) Words() []string {
	words := append([]string{}, p.Options...)
	for _, role := range p.Roles {
		words = append(words, role.Name)
	}
	if p.Version != "" {
		words = append(words, p.Version)
	}
	return words
}

type PostPanel struct {
	PostID     int64  `gorm:"primaryKey;autoIncrement:false"`
	Kind       string `gorm:"size:16"`
	ClosesOn   int64
	ClosedOn   int64
	AnswerID   int64
	ProjectID  int64
	NotifiedOn int64
	CreatedOn  int64
}

func (p *PostPanel) Closed(now int64) bool {
	return p.ClosedOn > 0 || (p.ClosesOn > 0 && p.ClosesOn <= now)
}

type PostVote struct {
	PostID    int64 `gorm:"primaryKey;autoIncrement:false"`
	UserID    int64 `gorm:"primaryKey;autoIncrement:false"`
	Option    int   `gorm:"primaryKey;autoIncrement:false"`
	CreatedOn int64
}

type TeamApplication struct {
	ID         int64         `gorm:"primaryKey" json:"id"`
	PostID     int64         `gorm:"uniqueIndex:idx_team_application_person" json:"post_id"`
	UserID     int64         `gorm:"uniqueIndex:idx_team_application_person" json:"user_id"`
	User       *UserFormated `gorm:"-" json:"user,omitempty"`
	Role       int           `json:"role"`
	Note       string        `gorm:"size:300" json:"note"`
	Status     int           `json:"status"`
	CreatedOn  int64         `json:"created_on"`
	ModifiedOn int64         `json:"modified_on"`
}

type ProjectRelease struct {
	ProjectID   int64  `gorm:"primaryKey;autoIncrement:false" json:"project_id"`
	Tag         string `gorm:"primaryKey;size:64" json:"tag"`
	URL         string `gorm:"size:500" json:"url"`
	PublishedOn int64  `json:"published_on"`
}

type ProjectSync struct {
	ProjectID int64 `gorm:"primaryKey;autoIncrement:false"`
	CheckedOn int64
}
