package web

import (
	"errors"
	"path"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
)

func (s *communityPrivSrv) CourseEdition(r *web.CourseChecksReq) (*web.CourseEditionResp, error) {
	out, err := s.Ds.CourseEdition(r.Context, r.User, r.CourseID)
	return out, reviewError(err)
}

func (s *communityPrivSrv) publicImage(url string) (string, error) {
	if url == "" {
		return "", nil
	}
	key := s.oss.ObjectKey(url)
	if (!strings.HasPrefix(key, "public/image/") && !strings.HasPrefix(key, "image/")) || path.Clean(key) != key || strings.ContainsAny(key, "%?#\\") {
		return "", xerror.InvalidParams.WithDetails("请使用本站上传的封面")
	}
	if err := s.oss.PersistObject(key); err != nil {
		return "", web.ErrFileUploadFailed
	}
	if exists, err := s.oss.IsObjectExist(key); err != nil || !exists {
		return "", web.ErrFileUploadFailed
	}
	return key, nil
}

func validExam(q *core.EditionQuiz) error {
	if q == nil {
		return nil
	}
	if err := validateTextFormatting(q.Certificate); err != nil {
		return err
	}
	for _, item := range q.Questions {
		if err := requireVisibleText(item.Question); err != nil {
			return err
		}
		if err := validateTextFormatting(item.Explanation); err != nil {
			return err
		}
		for _, choice := range item.Choices {
			if err := requireVisibleText(choice); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *communityPrivSrv) PublishEdition(r *web.PublishEditionReq) (*web.PublishedEditionResp, error) {
	in := r.CourseEdition
	if err := requireVisibleName(in.Title); err != nil {
		return nil, err
	}
	if err := validateTextFormatting(in.Intro, in.TeacherIntro, in.CompletionCertificate); err != nil {
		return nil, err
	}
	if err := validExam(in.Final); err != nil {
		return nil, err
	}
	for _, lesson := range in.Lessons {
		if err := requireVisibleName(lesson.Title); err != nil {
			return nil, err
		}
		if err := validateTextFormatting(lesson.Intro, lesson.Module); err != nil {
			return nil, err
		}
		for _, ref := range lesson.Attachments {
			if ref == nil {
				return nil, xerror.InvalidParams
			}
			if err := requireVisibleName(ref.Name); err != nil {
				return nil, err
			}
		}
		if err := validExam(lesson.Quiz); err != nil {
			return nil, err
		}
	}
	cover, err := s.publicImage(in.Cover)
	if err != nil {
		return nil, err
	}
	in.Cover = cover
	out, err := s.Ds.PublishEdition(r.Context, r.User, in)
	if errors.Is(err, core.ErrEditionChanged) {
		return nil, xerror.InvalidParams.WithDetails("课程已更新，请重新载入后再发布")
	}
	if errors.Is(err, core.ErrCourseAttachmentInvalid) {
		return nil, xerror.InvalidParams.WithDetails("请使用已验证的课件")
	}
	return out, reviewError(err)
}
