package web

import (
	"errors"
	"path"
	"strings"
	"unicode"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func courseMutationError(err error, fallback *xerror.Error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, authz.ErrDenied):
		return web.ErrNoPermission
	case errors.Is(err, core.ErrCourseCategoryNotEmpty):
		return web.ErrCourseGroupNotEmpty
	case errors.Is(err, core.ErrCourseCategoryInvalid):
		return xerror.InvalidParams.WithDetails("课程分类的父级不存在或形成循环")
	case errors.Is(err, core.ErrCourseAttachmentInvalid):
		return xerror.InvalidParams.WithDetails("附件未通过验证、超出大小限制或不属于当前用户")
	case errors.Is(err, authz.ErrInvalid):
		return xerror.InvalidParams
	case errors.Is(err, gorm.ErrRecordNotFound):
		return web.ErrCourseNotExist
	default:
		logrus.Errorf("course operation failed: %s", err)
		return fallback
	}
}

func (s *courseLooseSrv) CourseLessons(req *web.CourseLessonsReq) (*web.CourseLessonsResp, error) {
	if !req.User.HasPermission(authz.CourseView) {
		return nil, web.ErrNoPermission
	}
	lessons, err := s.Ds.GetCourseLessons(req.CourseID)
	if err != nil {
		return nil, courseMutationError(err, web.ErrGetCourseListFailed)
	}
	return &web.CourseLessonsResp{Lessons: lessons}, nil
}

func (s *courseLooseSrv) CourseAttachment(req *web.CourseAttachmentReq) (*web.CourseAttachmentResp, error) {
	if !req.User.HasPermission(authz.CourseView) {
		return nil, web.ErrNoPermission
	}
	upload, name, err := s.Ds.GetCourseLessonAttachment(req.ID)
	if err != nil {
		return nil, courseMutationError(err, web.ErrCourseVideoInvalid)
	}
	key := s.oss.ObjectKey(upload.Content)
	if !strings.HasPrefix(key, courseVideoPrefix) {
		return nil, web.ErrCourseVideoInvalid
	}
	isVideo := strings.HasPrefix(upload.MimeType, "video/")
	if req.Download && isVideo {
		return nil, web.ErrCourseVideoInvalid
	}
	var signedURL string
	if req.Download {
		signedURL, err = s.oss.SignDownloadURL(key, courseVideoSignExpireSec, courseDownloadFilename(name, upload.Name, key))
	} else {
		signedURL, err = s.oss.SignURL(key, courseVideoSignExpireSec)
	}
	if err != nil {
		return nil, web.ErrCourseVideoInvalid
	}
	// Only allow inline playback or a deliberate handout download to mark a resource opened.
	if req.Download != isVideo && req.User.Model != nil && req.User.ID > 0 && req.User.HasPermission(authz.CommunityInteract) {
		if err := s.Ds.RecordVideoOpen(req.Context, req.User.ID, req.ID, upload.ID); err != nil {
			return nil, courseMutationError(err, web.ErrCourseVideoInvalid)
		}
	}
	return &web.CourseAttachmentResp{SignedURL: signedURL}, nil
}

// Keep the verified upload extension even if the lesson label is extensionless
// or ends with a different suffix. Never use the label as a storage path.
func courseDownloadFilename(label, original, key string) string {
	clean := func(name string) string {
		name = strings.Map(func(r rune) rune {
			switch {
			case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
				return -1
			case strings.ContainsRune(`/\:*?"<>|`, r):
				return '_'
			default:
				return r
			}
		}, name)
		return strings.TrimFunc(name, func(r rune) bool { return unicode.IsSpace(r) || r == '.' })
	}
	name := clean(label)
	if name == "" {
		name = clean(original)
	}
	if name == "" {
		name = "download"
	}
	ext := path.Ext(key)
	if ext != "" && !strings.EqualFold(path.Ext(name), ext) {
		name += ext
	}
	return name
}

func courseLessonFrom(req *web.CourseLessonReq, id int64) *ms.CourseLesson {
	lesson := &ms.CourseLesson{Model: &ms.Model{ID: id}, CourseID: req.CourseID, Title: req.Title, Intro: req.Intro, Sort: req.Sort, Module: req.Module, Kind: req.Kind, Minutes: req.Minutes}
	if req.Attachments != nil {
		lesson.Attachments = make([]*ms.CourseLessonAttachment, 0, len(req.Attachments))
		for _, input := range req.Attachments {
			lesson.Attachments = append(lesson.Attachments, &ms.CourseLessonAttachment{
				AttachmentID: input.AttachmentID, Name: input.Name, Kind: input.Kind,
			})
		}
	}
	return lesson
}

func (s *courseAdminSrv) CreateCourseLesson(req *web.CourseLessonReq) (*web.CourseLessonResp, error) {
	if err := validateCourseLessonText(req); err != nil {
		return nil, err
	}
	lesson, err := s.Ds.SaveCourseLesson(req.User, courseLessonFrom(req, 0))
	return lesson, courseMutationError(err, web.ErrCreateCourseFailed)
}

func (s *courseAdminSrv) UpdateCourseLesson(req *web.UpdateCourseLessonReq) (*web.CourseLessonResp, error) {
	if err := validateCourseLessonText(&req.CourseLessonReq); err != nil {
		return nil, err
	}
	lesson, err := s.Ds.SaveCourseLesson(req.User, courseLessonFrom(&req.CourseLessonReq, req.ID))
	return lesson, courseMutationError(err, web.ErrUpdateCourseFailed)
}

func validateCourseLessonText(req *web.CourseLessonReq) error {
	if err := requireVisibleName(req.Title); err != nil {
		return err
	}
	if err := validateTextFormatting(req.Intro, req.Module); err != nil {
		return err
	}
	for _, attachment := range req.Attachments {
		if err := requireVisibleName(attachment.Name); err != nil {
			return err
		}
	}
	return nil
}

func (s *courseAdminSrv) DeleteCourseLesson(req *web.DeleteCourseLessonReq) error {
	return courseMutationError(s.Ds.DeleteCourseLesson(req.User, req.ID), web.ErrDeleteCourseFailed)
}
