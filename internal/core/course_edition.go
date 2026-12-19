package core

import (
	"errors"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

var ErrEditionChanged = errors.New("course edition changed")

// Only the course manager can read this projection. Student APIs use Checkpoint.
type EditionQuiz struct {
	Revision    int            `json:"revision"`
	Questions   []ExamQuestion `json:"questions"`
	Threshold   int            `json:"threshold"`
	Points      *int           `json:"points,omitempty"`
	Bonus       *int           `json:"bonus,omitempty"`
	Certificate string         `json:"certificate,omitempty"`
}
type EditionLesson struct {
	ID          int64                        `json:"id"`
	Title       string                       `json:"title"`
	Module      string                       `json:"module"`
	Kind        string                       `json:"kind"`
	Minutes     int                          `json:"minutes"`
	Intro       string                       `json:"intro"`
	Attachments []*ms.CourseLessonAttachment `json:"attachments"`
	Quiz        *EditionQuiz                 `json:"quiz,omitempty"`
}
type CourseEdition struct {
	CompletionCertificate string          `json:"completion_certificate,omitempty"`
	ID                    int64           `json:"id"`
	Version               string          `json:"version"`
	GroupID               int64           `json:"group_id"`
	TeacherID             int64           `json:"teacher_id"`
	Title                 string          `json:"title"`
	Intro                 string          `json:"intro"`
	TeacherIntro          string          `json:"teacher_intro"`
	Cover                 string          `json:"cover"`
	Lessons               []EditionLesson `json:"lessons"`
	Final                 *EditionQuiz    `json:"final,omitempty"`
	Removed               []int64         `json:"removed,omitempty"`
	// Lesson IDs whose assessment the instructor explicitly removed. Zero is the final.
	RemoveQuizzes []int64 `json:"remove_quizzes,omitempty"`
}
type PublishedEdition struct {
	ID int64 `json:"id"`
}
