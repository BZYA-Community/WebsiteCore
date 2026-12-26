package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// MaxProgramImages is the number of in-body photographs, excluding the cover.
const MaxProgramImages = 100

type ProgramImage struct {
	Slot int    `json:"slot"`
	URL  string `json:"url"`
}
type ProgramSession struct {
	Time    string `json:"time"`
	Title   string `json:"title"`
	Speaker string `json:"speaker"`
	Detail  string `json:"detail"`
}
type Program struct {
	Mode         string           `json:"mode"`
	Summary      string           `json:"summary"`
	Organizer    string           `json:"organizer"`
	Audience     string           `json:"audience"`
	Cover        string           `json:"cover"`
	Images       []ProgramImage   `json:"images" gorm:"serializer:json;type:jsonb"`
	Agenda       []ProgramSession `json:"agenda" gorm:"serializer:json;type:jsonb"`
	MoreURL      string           `json:"more_url"`
	Capacity     int              `json:"capacity"`
	OpensOn      int64            `json:"opens_on"`
	ClosesOn     int64            `json:"closes_on"`
	Participants int64            `json:"participants" gorm:"->"`
	ID           int64            `json:"id"`
	Title        string           `json:"title"`
	Category     string           `json:"category"`
	Location     string           `json:"location"`
	Description  string           `json:"description"`
	StartsOn     int64            `json:"starts_on"`
	EndsOn       int64            `json:"ends_on"`
	Points       int              `json:"points"`
	Revision     int              `json:"revision"`
	ManagerID    int64            `json:"-"`
	Joined       bool             `json:"joined" gorm:"->"`
	Attended     bool             `json:"attended" gorm:"->"`
}
type ProgramList struct {
	Items   []*Program `json:"items"`
	HasMore bool       `json:"has_more"`
}
type ProgramRequest struct {
	ID     int64 `form:"id"`
	Mine   bool  `form:"mine"`
	Offset int   `form:"offset"`
}
type Participation struct {
	ProgramID int64  `json:"program_id" binding:"required,gt=0"`
	Action    string `json:"action" binding:"required,oneof=join leave confirm"`
	UserID    int64  `json:"user_id"`
}
type Attendance struct {
	UserID     int64  `json:"user_id"`
	Nickname   string `json:"nickname"`
	AttendedOn int64  `json:"attended_on"`
}
type ProgramRoster struct {
	Items   []Attendance `json:"items"`
	HasMore bool         `json:"has_more"`
}

// Student reads, result payloads and operation logs never serialize keys.
type ExamPrompt struct {
	Question string   `json:"question"`
	Choices  []string `json:"choices"`
}

// ExamQuestion is restricted to the authoring and grading paths.
type ExamQuestion struct {
	ExamPrompt
	Solution    int    `json:"solution"`
	Explanation string `json:"explanation"`
}
type CheckpointInput struct {
	Questions   []ExamQuestion `json:"questions"`
	Threshold   int            `json:"threshold"`
	CourseID    int64          `json:"course_id" binding:"required,gt=0"`
	LessonID    int64          `json:"lesson_id"`
	Revision    int            `json:"revision"`
	Question    string         `json:"question" binding:"required"`
	Choices     []string       `json:"choices" binding:"required,min=2,max=6"`
	Solution    int            `json:"solution" binding:"required,min=1,max=6"`
	Points      *int           `json:"points"`
	Bonus       *int           `json:"bonus"`
	Certificate string         `json:"certificate"`
}
type Checkpoint struct {
	FilesOpened  bool     `json:"files_opened"`
	Score        int      `json:"score"`
	Explanations []string `json:"explanations,omitempty" gorm:"serializer:json;type:jsonb"`

	Questions   []ExamPrompt `json:"questions" gorm:"serializer:json;type:jsonb"`
	Threshold   int          `json:"threshold"`
	ID          int64        `json:"id"`
	CourseID    int64        `json:"course_id"`
	LessonID    int64        `json:"lesson_id"`
	Revision    int          `json:"revision"`
	Question    string       `json:"question"`
	Choices     []string     `json:"choices" gorm:"serializer:json;type:jsonb"`
	Points      int          `json:"points"`
	Bonus       int          `json:"bonus"`
	Certificate string       `json:"certificate"`
	PassedOn    int64        `json:"passed_on"`
}
type ResourceState struct {
	LessonID    int64 `json:"lesson_id"`
	Revision    int   `json:"revision"`
	CompletedOn int64 `json:"completed_on"`
	FilesOpened bool  `json:"files_opened"`
	Available   bool  `json:"available"`
}
type CourseChecks struct {
	CompletionCertificate string          `json:"completion_certificate,omitempty"`
	Resources             []ResourceState `json:"resources"`
	Items                 []*Checkpoint   `json:"items"`
	Lessons               int64           `json:"lessons"`
	Passed                int64           `json:"passed"`
}

// WatchedVideo is the player's single continuous interval, in milliseconds.
// Missing or non-contiguous coverage must never complete a lesson.
type WatchedVideo struct {
	ReferenceID int64 `json:"ref_id"`
	UploadID    int64 `json:"attachment_id"`
	FromMS      int64 `json:"from_ms"`
	ToMS        int64 `json:"to_ms"`
	DurationMS  int64 `json:"duration_ms"`
	Ended       bool  `json:"ended"`
}
type Answer struct {
	Answers      []int          `json:"answers"`
	Videos       []WatchedVideo `json:"videos"`
	CourseID     int64          `json:"course_id" binding:"required,gt=0"`
	CheckpointID int64          `json:"checkpoint_id" binding:"required,gt=0"`
	Revision     int            `json:"revision" binding:"required,gt=0"`
	Choice       int            `json:"choice" binding:"min=0,max=6"`
}
type Grade struct {
	Score        int      `json:"score"`
	Explanations []string `json:"explanations,omitempty"`
	Passed       bool     `json:"passed"`
	Awarded      int      `json:"awarded"`
	RetryAt      int64    `json:"retry_at"`
}
type LibraryAction struct {
	Revision int            `json:"revision" binding:"omitempty,gt=0"`
	Videos   []WatchedVideo `json:"videos"`
	CourseID int64          `json:"course_id" binding:"required,gt=0"`
	Action   string         `json:"action" binding:"required,oneof=enroll open save unsave complete"`
	LessonID int64          `json:"lesson_id" binding:"omitempty,gt=0"`
}
type LearningService interface {
	CourseEdition(context.Context, *ms.User, int64) (*CourseEdition, error)
	PublishEdition(context.Context, *ms.User, CourseEdition) (*PublishedEdition, error)
	RecordVideoOpen(context.Context, int64, int64, int64) error
	CourseLibrary(*ms.User, []int64) (map[int64]*ms.CourseShelf, error)
	ChangeLibrary(context.Context, *ms.User, LibraryAction) error
	Programs(context.Context, *ms.User, ProgramRequest) (*ProgramList, error)
	SaveProgram(context.Context, *ms.User, Program) (*Program, error)
	ChangeParticipation(context.Context, *ms.User, Participation) (*Program, error)
	ProgramRoster(context.Context, *ms.User, int64, int) (*ProgramRoster, error)
	CourseChecks(context.Context, *ms.User, int64) (*CourseChecks, error)
	SaveCheckpoint(context.Context, *ms.User, CheckpointInput) (*Checkpoint, error)
	AnswerCheckpoint(context.Context, *ms.User, Answer) (*Grade, error)
}
