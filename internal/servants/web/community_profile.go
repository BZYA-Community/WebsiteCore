package web

import (
	"encoding/json"
	"net"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
)

var gitHubName = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,37}[a-zA-Z0-9])?$`)

func profileLink(s string) bool {
	if s == "" {
		return true
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.User != nil || !strings.Contains(u.Hostname(), ".") || strings.Contains(s, "\\") {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || ip.IsGlobalUnicast() && !ip.IsPrivate()
}

func validateAbout(a *core.About) error {
	if a.GitHub != "" && (!gitHubName.MatchString(a.GitHub) || strings.Contains(a.GitHub, "--")) || !profileLink(a.Website) || !profileLink(a.Other) {
		return xerror.InvalidParams
	}
	for _, v := range []struct {
		value string
		limit int
	}{{a.Bio, 240}, {a.Readme, 6000}, {a.Status, 48}, {a.Learning, 110}, {a.Collaboration, 90}, {a.Language, 60}, {a.Website, 300}, {a.Other, 300}} {
		if utf8.RuneCountInString(v.value) > v.limit {
			return xerror.InvalidParams
		}
		if err := validateTextFormatting(v.value); err != nil {
			return err
		}
	}
	for _, list := range [][]string{a.Skills, a.Interests} {
		if len(list) > 8 {
			return xerror.InvalidParams
		}
		for _, item := range list {
			if utf8.RuneCountInString(item) > 24 || requireVisibleName(item) != nil {
				return xerror.InvalidParams
			}
		}
	}
	return nil
}

func (s *communityPrivSrv) MyProfile(req *web.MyProfileReq) (*web.CommunityProfileResp, error) {
	result, err := s.Ds.CommunityProfile(req.User, req.User.ID, true)
	return result, reviewError(err)
}

func (s *communityPrivSrv) EditProfile(req *web.EditProfileReq) (*web.CommunityProfileResp, error) {
	// Visibility changes never bypass review or modify a pending version.
	if (req.About == nil) == (req.Visibility == nil) {
		return nil, xerror.InvalidParams
	}
	if req.Visibility != nil {
		if err := s.Ds.SetProfileVisibility(req.User, *req.Visibility); err != nil {
			return nil, reviewError(err)
		}
	} else {
		a := req.About
		if err := validateAbout(a); err != nil {
			return nil, err
		}
		if a.Cover != "" {
			if err := s.Ds.CheckAttachment(a.Cover); err != nil {
				return nil, xerror.InvalidParams
			}
			key := s.oss.ObjectKey(a.Cover)
			if !strings.HasPrefix(key, "public/image/") || path.Clean(key) != key || strings.ContainsAny(key, "%?#\\") {
				return nil, xerror.InvalidParams
			}
			if err := s.oss.PersistObject(key); err != nil {
				return nil, web.ErrFileUploadFailed
			}
			if exists, err := s.oss.IsObjectExist(key); err != nil || !exists {
				return nil, web.ErrFileUploadFailed
			}
			a.Cover = key
		}
		value, err := json.Marshal(a)
		if err != nil {
			return nil, err
		}
		if _, err := s.Ds.SubmitProfileReview(req.User, ms.ReviewAbout, string(value)); err != nil {
			return nil, reviewError(err)
		}
	}
	result, err := s.Ds.CommunityProfile(req.User, req.User.ID, true)
	return result, reviewError(err)
}

type aboutReviewItem struct {
	Task      *ms.ReviewTask `json:"review_task"`
	UserID    int64          `json:"user_id"`
	Username  string         `json:"username"`
	Pending   core.About     `json:"pending_about"`
	CreatedOn int64          `json:"created_on"`
}

func (s *auditSrv) ListAuditProfiles(req *web.AdminAuditAvatarsReq) (*web.AdminAuditAvatarsResp, error) {
	actor := &ms.User{Model: &ms.Model{ID: req.Uid}}
	users, total, err := s.Ds.ListAuditProfiles(actor, (req.Page-1)*req.PageSize, req.PageSize)
	if err != nil {
		return nil, reviewError(err)
	}
	targets := make([]core.ReviewTarget, len(users))
	for i, u := range users {
		targets[i] = core.ReviewTarget{Kind: ms.ReviewAbout, ID: u.ID}
	}
	tasks, err := s.Ds.ReviewTasksForTargets(actor, targets)
	if err != nil {
		return nil, reviewError(err)
	}
	items := make([]*aboutReviewItem, 0, len(users))
	for i, u := range users {
		task := tasks[targets[i]]
		if task == nil {
			continue
		}
		item := &aboutReviewItem{Task: task, UserID: u.ID, Username: u.Username, CreatedOn: u.ModifiedOn}
		if err := json.Unmarshal([]byte(task.Snapshot), &item.Pending); err != nil {
			return nil, reviewError(err)
		}
		if item.Pending.Cover != "" {
			item.Pending.Cover = dbr.ObjectURL(item.Pending.Cover)
		}
		items = append(items, item)
	}
	return (*web.AdminAuditAvatarsResp)(joint.PageRespFrom(items, req.Page, req.PageSize, total)), nil
}

func (s *auditSrv) AuditProfileAction(req *web.AdminAuditAvatarReq) error {
	_, err := s.decideTarget(req.User, ms.ReviewAbout, req.UserID, req.TaskID, req.Revision, req.Action, req.Reason)
	if err != nil {
		return err
	}
	brief, content := "个人资料审核通过", "你的新资料已展示在个人主页。"
	if req.Action == "reject" {
		brief, content = "个人资料审核未通过", auditBriefText(req.Reason)
	}
	onCreateMessageEvent(&ms.Message{ReceiverUserID: req.UserID, Type: ms.MsgTypeSystem, Brief: brief, Content: content})
	return nil
}
