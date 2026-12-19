package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/gin-gonic/gin"
)

type CourseLessonsReq struct {
	BaseInfo `form:"-" binding:"-"`
	CourseID int64 `form:"course_id" binding:"required"`
}

type CourseLessonsResp struct {
	Lessons []*ms.CourseLesson `json:"lessons"`
}

type CourseAttachmentReq struct {
	Context  context.Context `form:"-" json:"-" binding:"-"`
	BaseInfo `form:"-" binding:"-"`
	ID       int64 `form:"id" binding:"required"`
	Download bool  `form:"download"`
}

func (r *CourseAttachmentReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type CourseAttachmentResp struct {
	SignedURL string `json:"signed_url"`
}

type CourseLessonAttachmentInput struct {
	AttachmentID int64  `json:"attachment_id" binding:"required"`
	Name         string `json:"name" binding:"required"`
	Kind         string `json:"kind" binding:"required"`
}

type CourseLessonReq struct {
	BaseInfo    `json:"-" binding:"-"`
	CourseID    int64                         `json:"course_id" binding:"required"`
	Title       string                        `json:"title" binding:"required"`
	Intro       string                        `json:"intro"`
	Kind        string                        `json:"kind" binding:"omitempty,oneof=read video file lab"`
	Module      string                        `json:"module"`
	Minutes     int                           `json:"minutes" binding:"gte=0,lte=1440"`
	Sort        int                           `json:"sort"`
	Attachments []CourseLessonAttachmentInput `json:"attachments"`
}

type UpdateCourseLessonReq struct {
	CourseLessonReq
	ID int64 `json:"id" binding:"required"`
}

type DeleteCourseLessonReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64 `json:"id" binding:"required"`
}

type CourseLessonResp = ms.CourseLesson
