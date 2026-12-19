// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"errors"
	"html"
	"io"
	"net/url"
	"strings"
	"unicode/utf8"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/utils"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/alimy/tryst/cfg"
	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid/v5"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _uploadAttachmentTypeMap = map[string]ms.AttachmentType{
	"public/image":  ms.AttachmentTypeImage,
	"public/avatar": ms.AttachmentTypeImage,
	"public/video":  ms.AttachmentTypeVideo,
	"attachment":    ms.AttachmentTypeOther,
}

const projectPostTag = "项目"
const projectTitleMaxLength = 30
const projectIntroMaxLength = 800
const projectURLMaxLength = 2048

// Older clients create a repository preview. Typed works also support a
// complete write-up without a repository (e.g. a paper).
func projectTextLimits(kind string) (int, int) {
	if kind == "project" || kind == "paper" {
		return 120, 30000
	}
	return projectTitleMaxLength, projectIntroMaxLength
}

type privSrv struct {
	api.UnimplementedPrivServant
	*base.DaoServant

	oss     core.ObjectStorageService
	captcha captchaVerifier
}

type privChain struct {
	api.UnimplementedPrivChain
}

func (s *privChain) ChainCreateTweet() (res gin.HandlersChain) {
	if cfg.If("UseAuditHook") {
		res = gin.HandlersChain{chain.AuditHook()}
	}
	return
}

func (s *privSrv) Chain() gin.HandlersChain {
	return gin.HandlersChain{chain.JWT(), chain.Authorize(), chain.UploadBodyLimit()}
}

func (s *privSrv) ThumbsDownTweetReply(req *web.TweetReplyThumbsReq) error {
	if err := s.checkReplyThumbsTarget(req.TweetId, req.CommentId, req.ReplyId, req.Uid); err != nil {
		return err
	}
	if err := s.Ds.ThumbsDownReply(req.Uid, req.TweetId, req.CommentId, req.ReplyId); err != nil {
		logrus.Errorf("thumbs down tweet reply error: %s req:%v", err, req)
		return web.ErrThumbsDownTweetReply
	}
	return nil
}

func (s *privSrv) ThumbsUpTweetReply(req *web.TweetReplyThumbsReq) error {
	if err := s.checkReplyThumbsTarget(req.TweetId, req.CommentId, req.ReplyId, req.Uid); err != nil {
		return err
	}
	if err := s.Ds.ThumbsUpReply(req.Uid, req.TweetId, req.CommentId, req.ReplyId); err != nil {
		logrus.Errorf("thumbs up tweet reply error: %s req:%v", err, req)
		return web.ErrThumbsUpTweetReply
	}
	return nil
}

func (s *privSrv) ThumbsDownTweetComment(req *web.TweetCommentThumbsReq) error {
	if err := s.checkCommentThumbsTarget(req.TweetId, req.CommentId, req.Uid); err != nil {
		return err
	}
	if err := s.Ds.ThumbsDownComment(req.Uid, req.TweetId, req.CommentId); err != nil {
		logrus.Errorf("thumbs down tweet comment error: %s req:%v", err, req)
		return web.ErrThumbsDownTweetComment
	}
	// 缓存处理
	onCommentActionEvent(req.TweetId, req.CommentId, _commentActionThumbsDown)
	return nil
}

func (s *privSrv) ThumbsUpTweetComment(req *web.TweetCommentThumbsReq) error {
	if err := s.checkCommentThumbsTarget(req.TweetId, req.CommentId, req.Uid); err != nil {
		return err
	}
	if err := s.Ds.ThumbsUpComment(req.Uid, req.TweetId, req.CommentId); err != nil {
		logrus.Errorf("thumbs up tweet comment error: %s req:%v", err, req)
		return web.ErrThumbsUpTweetComment
	}
	// 缓存处理
	onCommentActionEvent(req.TweetId, req.CommentId, _commentActionThumbsUp)
	return nil
}

func (s *privSrv) UnfollowTopic(req *web.UnfollowTopicReq) error {
	if err := s.Ds.UnfollowTopic(req.Uid, req.TopicId); err != nil {
		logrus.Errorf("user(%d) unfollow topic(%d) failed: %s", req.Uid, req.TopicId, err)
		return web.ErrUnfollowTopicFailed
	}
	return nil
}

func (s *privSrv) FollowTopic(req *web.FollowTopicReq) error {
	if err := s.Ds.FollowTopic(req.Uid, req.TopicId); err != nil {
		logrus.Errorf("user(%d) follow topic(%d) failed: %s", req.Uid, req.TopicId, err)
		return web.ErrFollowTopicFailed
	}
	return nil
}

func (s *privSrv) StickTopic(req *web.StickTopicReq) (*web.StickTopicResp, error) {
	status, err := s.Ds.StickTopic(req.Uid, req.TopicId)
	if err != nil {
		logrus.Errorf("user(%d) stick topic(%d) failed: %s", req.Uid, req.TopicId, err)
		return nil, web.ErrStickTopicFailed
	}
	return &web.StickTopicResp{
		StickStatus: status,
	}, nil
}

func (s *privSrv) PinTopic(req *web.PinTopicReq) (*web.PinTopicResp, error) {
	status, err := s.Ds.PinTopic(req.Uid, req.TopicId)
	if err != nil {
		logrus.Errorf("user(%d) pin topic(%d) failed: %s", req.Uid, req.TopicId, err)
		return nil, web.ErrPinTopicFailed
	}
	return &web.PinTopicResp{
		PinStatus: status,
	}, nil
}

func (s *privSrv) UploadAttachment(req *web.UploadAttachmentReq) (*web.UploadAttachmentResp, error) {
	return s.uploadAttachment(req, "community")
}

func (s *privSrv) UploadImageHost(req *web.UploadImageHostReq) (*web.UploadImageHostResp, error) {
	image, err := s.uploadAttachment(&req.UploadAttachmentReq, dbr.AttachmentPurposeImageHost)
	if err != nil {
		return nil, err
	}
	return &web.UploadImageHostResp{URL: image.Content, Width: image.ImgWidth, Height: image.ImgHeight}, nil
}

func (s *privSrv) uploadAttachment(req *web.UploadAttachmentReq, purpose string) (*web.UploadAttachmentResp, error) {
	defer req.File.Close()

	persistent := purpose == dbr.AttachmentPurposeImageHost
	prefix := req.UploadType
	if persistent {
		prefix = "public/image/hosted"
	}
	randomPath := uuid.Must(uuid.NewV4()).String()
	ossSavePath := prefix + "/" + generatePath(randomPath[:8]) + "/" + randomPath[9:] + req.FileExt
	attachment := &ms.Attachment{
		Model:    &ms.Model{},
		Purpose:  purpose,
		MimeType: req.ContentType,
		Verified: true,
		UserID:   req.Uid,
		FileSize: req.FileSize,
		Content:  ossSavePath,
		Type:     _uploadAttachmentTypeMap[req.UploadType],
	}
	if attachment.Type == ms.AttachmentTypeImage {
		config, err := attachmentImageConfig(req.File)
		if err != nil {
			return nil, web.ErrFileUploadFailed
		}
		if persistent {
			if err := validateHostedImage(req.Context, req.File, config); err != nil {
				return nil, err
			}
			if conf.AIModerationEnabled() {
				if err := reviewHostedImage(req.Context, req.File); err != nil {
					return nil, err
				}
			}
		}
		attachment.ImgWidth, attachment.ImgHeight = config.Width, config.Height
		if _, err := req.File.Seek(0, io.SeekStart); err != nil {
			return nil, web.ErrFileUploadFailed
		}
	}

	// The request owns the multipart file, even if the storage adapter closes its reader.
	data := io.NopCloser(req.File)
	objectURL, err := s.oss.PutObject(ossSavePath, data, req.FileSize, req.ContentType, persistent)
	if err != nil {
		logrus.Errorf("oss.putObject err: %s", err)
		return nil, web.ErrFileUploadFailed
	}
	stored := false
	defer func() {
		if !stored {
			// Only this request's server-generated key can be safely discarded.
			key := ossSavePath
			if !persistent && cfg.If("OSS:TempDir") {
				key = conf.ObjectStorage.TempDirSlash() + key
			}
			if err := s.oss.DeleteObject(key); err != nil {
				logrus.WithError(err).Warn("failed to clean up an unpublished upload")
			}
		}
	}()

	attachment.ID, err = s.Ds.CreateAttachment(attachment)
	if err != nil {
		if persistent && errors.Is(err, authz.ErrDenied) {
			return nil, web.ErrNoPermission
		}
		logrus.Errorf("Ds.CreateAttachment err: %s", err)
		return nil, web.ErrFileUploadFailed
	}
	stored = true

	return &web.UploadAttachmentResp{
		UserID:    req.Uid,
		FileSize:  req.FileSize,
		ImgWidth:  attachment.ImgWidth,
		ImgHeight: attachment.ImgHeight,
		Type:      attachment.Type,
		Content:   dbr.ObjectURL(objectURL),
	}, nil
}

func (s *privSrv) DownloadAttachment(req *web.DownloadAttachmentReq) (*web.DownloadAttachmentResp, error) {
	content, err := s.Ds.GetPostContentByID(req.ContentID)
	if err != nil {
		logrus.Errorf("s.GetPostContentByID err: %v", err)
		return nil, web.ErrInvalidDownloadReq
	}
	post, err := s.GetTweetBy(content.PostID)
	if err != nil {
		logrus.Errorf("s.GetTweetBy err: %v", err)
		return nil, xerror.ServerError
	}
	// 越权修复: 附件所属帖子对当前用户不可见时拒绝下载(私密/好友/关注/未过审)
	if !s.CanViewTweet(req.User, post) {
		return nil, web.ErrNoPermission
	}
	if content.Type != ms.ContentTypeAttachment && content.Type != ms.ContentTypeChargeAttachment {
		return nil, web.ErrInvalidDownloadReq
	}
	// Course files use the course-specific authorization and cannot be
	// given capabilities by a community post attachment.
	objectKey := s.oss.ObjectKey(content.Content)
	if !communityDownloadKey(objectKey) {
		return nil, web.ErrInvalidDownloadReq
	}
	signedURL, err := s.oss.SignURL(objectKey, 60)
	if err != nil {
		logrus.Errorf("client.SignURL err: %v", err)
		return nil, web.ErrDownloadReqError
	}
	return &web.DownloadAttachmentResp{
		SignedURL: signedURL,
	}, nil
}

// validTweetContents 校验推文内容分块: 至少含一个非空白内容块;
// 标题+正文文本总长不超过站点配置上限(Markdown长文类型不在此限)
func validTweetContents(contents []*web.PostContentItem) error {
	if err := validateContentBlocks(contents); err != nil {
		return err
	}
	textLen := 0
	for _, item := range contents {
		if item == nil || strings.TrimSpace(item.Content) == "" {
			continue
		}
		if item.Type == ms.ContentTypeTitle || item.Type == ms.ContentTypeText {
			textLen += utf8.RuneCountInString(item.Content)
		}
	}
	if maxLen := conf.WebProfileSetting.DefaultTweetMaxLength; maxLen > 0 && textLen > maxLen {
		return web.ErrPostContentsTooLong
	}
	return nil
}

func (s *privSrv) CreateTweet(req *web.CreateTweetReq) (*web.CreateTweetResp, error) {
	if req.User == nil || !req.User.HasPermission("post.create") {
		return nil, web.ErrNoPermission
	}
	for _, raw := range req.Tags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			continue
		}
		if err := requireVisibleName(tag); err != nil {
			return nil, err
		}
	}
	if hasProjectPostTag(req.Tags) {
		if !conf.ProjectsEnabled() {
			return nil, web.ErrProjectsDisabled
		}
		return nil, web.ErrProjectInputInvalid.WithDetails("请通过项目发布入口创建项目")
	}
	// 基础内容校验(空/纯空白/文本超长直接拒绝, 避免先上传媒体再回滚)
	if err := validTweetContents(req.Contents); err != nil {
		return nil, err
	}

	if err := checkWriteCaptcha(req.RequestContext, s.captcha, postcaptcha.Post, req.CaptchaVerifyParam); err != nil {
		return nil, err
	}

	// Validate references before publishing them; they may be shared elsewhere.
	validContents, err := checkedDiscussionContents(s.Ds, req.Contents)
	if err != nil {
		return nil, err
	}

	if err := persistMediaContents(s.oss, validContents); err != nil {
		return nil, web.ErrCreatePostFailed
	}
	tags := tagsFrom(req.Tags)
	post := &ms.Post{
		UserID:     req.User.ID,
		Tags:       strings.Join(tags, ","),
		IP:         req.ClientIP,
		IPLoc:      utils.GetIPLoc(req.ClientIP),
		Visibility: ms.PostVisibleT(req.Visibility.ToVisibleValue()),
	}
	// Public content requires review unless explicitly exempted by permission.
	if conf.AuditSetting.Enabled && !req.User.HasPermission("content.publish_unreviewed") && post.Visibility != ms.PostVisitPrivate {
		post.AuditStatus = ms.PostAuditPending
	} else {
		post.AuditStatus = ms.PostAuditApproved
	}
	postContents := make([]*ms.PostContent, 0, len(validContents))
	for _, item := range validContents {
		postContents = append(postContents, &ms.PostContent{
			UserID:  req.User.ID,
			Content: item.Content,
			Type:    item.Type,
			Sort:    item.Sort,
		})
	}
	post, err = s.Ds.CreatePostWithContents(post, postContents)
	if err != nil {
		if errors.Is(err, moderation.ErrForbiddenWord) {
			return nil, errAIModerationForbidden
		}
		logrus.Errorf("Ds.CreatePostWithContents err: %s", err)
		return nil, web.ErrCreatePostFailed
	}

	// 私密推文不创建标签与用户提醒
	if post.Visibility != core.PostVisitPrivate {
		// 仅已过审帖子创建标签计数: 待审帖的标签在过审时补建(见auditSrv.AuditPostAction),
		// 避免未过审的标签文本提前进入公开话题列表(quote_num>0即展示)
		// 创建用户消息提醒
		for _, u := range req.Users {
			user, err := s.Ds.GetUserByUsername(u)
			if err != nil || user.ID == req.User.ID {
				continue
			}

			// 创建消息提醒
			onCreateMessageEvent(&ms.Message{
				SenderUserID:   req.User.ID,
				ReceiverUserID: user.ID,
				Type:           ms.MsgTypePost,
				Brief:          "在新发布的泡泡动态中@了你",
				PostID:         post.ID,
			})
		}
	}
	// 推送Search(待审核帖过审后再推入索引)
	if post.AuditStatus != ms.PostAuditPending {
		s.PushPostToSearch(post)
	}
	formatedPosts, err := s.Ds.RevampPosts([]*ms.PostFormated{post.Format()})
	if err != nil {
		logrus.Infof("Ds.RevampPosts err: %s", err)
		return nil, web.ErrCreatePostFailed
	}
	// 缓存处理
	// TODO: 缓存逻辑合并处理
	onTrendsActionEvent(_trendsActionCreateTweet, req.User.ID)
	onTweetActionEvent(_tweetActionCreate, req.User.ID, req.User.Username)
	return (*web.CreateTweetResp)(formatedPosts[0]), nil
}

func (s *privSrv) CreateProject(req *web.CreateProjectReq) (*web.CreateProjectResp, error) {
	if !conf.ProjectsEnabled() {
		return nil, web.ErrProjectsDisabled
	}
	if req.User == nil || !req.User.HasPermission("post.create") || !req.User.HasPermission("content.upload") {
		return nil, web.ErrNoPermission
	}
	title, intro := strings.TrimSpace(req.Title), strings.TrimSpace(req.Intro)
	kind := req.Kind
	if kind != "" && kind != "project" && kind != "paper" {
		return nil, web.ErrProjectInputInvalid
	}
	projectURL := strings.TrimSpace(req.URL)
	repository, valid := core.ParseProjectRepository(projectURL)
	if valid {
		projectURL = repository.URL()
	} else if kind == "" || (kind == "project" && projectURL != "") {
		return nil, web.ErrProjectInputInvalid.WithDetails("请输入 GitHub 或 Codeberg 仓库地址")
	}
	if kind != "" && !core.ValidWorkContent(kind, projectURL, intro) {
		return nil, web.ErrProjectInputInvalid.WithDetails("请填写正文，论文链接需使用 HTTPS")
	}
	if !valid && (title == "" || intro == "") {
		return nil, web.ErrProjectInputInvalid.WithDetails("请填写标题和正文")
	}
	if title == "" && valid {
		title = repositoryProjectTitle(repository)
	}
	if err := requireVisibleName(title); err != nil {
		return nil, err
	}
	if err := validateTextFormatting(intro, html.UnescapeString(intro), req.URL); err != nil {
		return nil, err
	}
	maxTitle, maxIntro := projectTextLimits(kind)
	if utf8.RuneCountInString(title) > maxTitle {
		return nil, web.ErrProjectTitleTooLong
	}
	if utf8.RuneCountInString(intro) > maxIntro {
		return nil, web.ErrProjectInputInvalid
	}
	projectTags := make([]string, 0, len(req.Tags))
	seenTags := make(map[string]bool, len(req.Tags))
	for _, raw := range req.Tags {
		tag := strings.TrimSpace(raw)
		if tag == "" || seenTags[tag] {
			continue
		}
		if err := requireVisibleName(tag); err != nil {
			return nil, err
		}
		if utf8.RuneCountInString(tag) > 32 {
			return nil, web.ErrProjectInputInvalid.WithDetails("项目标签不能超过32字")
		}
		seenTags[tag] = true
		projectTags = append(projectTags, tag)
	}
	if len(projectTags) > 8 {
		return nil, web.ErrProjectInputInvalid.WithDetails("项目标签不能超过8个")
	}
	images, mediaContents, err := projectImages(s.Ds, s.oss, req.Images)
	if err != nil {
		return nil, err
	}
	if repository.Provider == core.RepositoryCodeberg {
		description, err := codebergProjectDescription(req.Context, repository)
		if err != nil {
			return nil, err
		}
		if intro == "" {
			intro = description
		}
	} else if valid && intro == "" {
		intro = githubProjectDescription(req.Context, repository)
	}
	if err := validateTextFormatting(intro, html.UnescapeString(intro)); err != nil {
		return nil, err
	}
	if err := persistMediaContents(s.oss, mediaContents); err != nil {
		return nil, web.ErrCreateProjectFailed
	}
	tags := make([]*ms.ProjectTag, 0, len(projectTags))
	for _, tag := range projectTags {
		tags = append(tags, &ms.ProjectTag{Name: tag})
	}
	post := &ms.Post{UserID: req.User.ID, Tags: projectPostTag, IP: req.ClientIP, IPLoc: utils.GetIPLoc(req.ClientIP), Visibility: ms.PostVisitPublic}
	contents := []*ms.PostContent{
		{Content: title, Type: ms.ContentTypeTitle, Sort: 100},
		{Content: "project:pending", Type: ms.ContentTypeLink, Sort: 102},
	}
	if len(images) > 0 {
		contents = append(contents, &ms.PostContent{Content: images[0].URL, Type: ms.ContentTypeImage, Sort: 101})
	}
	project, post, err := s.Ds.CreateProject(req.User, &core.ProjectCreateInput{
		CreatorRole: req.CreatorRole, Invites: req.Invites,
		Project: &ms.Project{CreatorID: req.User.ID, Subject: req.Subject, Kind: kind, Title: title, Intro: intro, URL: projectURL},
		Images:  images, Tags: tags, Post: post, Contents: contents,
	})
	if err != nil {
		if errors.Is(err, moderation.ErrForbiddenWord) {
			return nil, errAIModerationForbidden
		}
		if errors.Is(err, authz.ErrDenied) {
			return nil, web.ErrNoPermission
		}
		if errors.Is(err, authz.ErrInvalid) {
			return nil, xerror.InvalidParams
		}
		logrus.Errorf("Ds.CreateProject err: %s", err)
		return nil, web.ErrCreateProjectFailed
	}
	if post.AuditStatus != ms.PostAuditPending {
		s.PushPostToSearch(post)
	}
	onProjectCreated(req.User)
	response := formatCreatedProject(project, req.User, images, tags, s.oss)
	if req.CreatorRole != "" {
		response.Members[0].Role = req.CreatorRole
	}
	return response, nil
}

var onProjectCreated = func(user *ms.User) {
	onTrendsActionEvent(_trendsActionCreateTweet, user.ID)
	onTweetActionEvent(_tweetActionCreate, user.ID, user.Username)
}

func (s *privSrv) UpdateProject(req *web.UpdateProjectReq) (*web.UpdateProjectResp, error) {
	if !conf.ProjectsEnabled() {
		return nil, web.ErrProjectsDisabled
	}
	if req.User == nil || !req.User.HasPermission("post.create") || !req.User.HasPermission("content.upload") {
		return nil, web.ErrNoPermission
	}
	if req.ID <= 0 {
		return nil, web.ErrProjectInputInvalid
	}
	title, intro := strings.TrimSpace(req.Title), strings.TrimSpace(req.Intro)
	projectURL := strings.TrimSpace(req.URL)
	if err := validateTextFormatting(title, intro, html.UnescapeString(intro), projectURL); err != nil {
		return nil, err
	}
	repository, valid := core.ParseProjectRepository(projectURL)
	if valid {
		projectURL = repository.URL()
		if title == "" {
			title = repositoryProjectTitle(repository)
		}
	} else if req.Kind == "" {
		parsed, err := url.ParseRequestURI(projectURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
			return nil, web.ErrProjectInputInvalid.WithDetails("项目链接必须是有效的 http(s) 地址")
		}
		if strings.EqualFold(strings.TrimSuffix(parsed.Hostname(), "."), "codeberg.org") {
			return nil, web.ErrProjectInputInvalid.WithDetails("请输入 Codeberg 仓库的 HTTPS 根地址")
		}
		projectURL = parsed.String()
	}
	if req.Kind != "" && !core.ValidWorkContent(req.Kind, projectURL, intro) {
		return nil, web.ErrProjectInputInvalid
	}
	maxTitle, maxIntro := projectTextLimits(req.Kind)
	if utf8.RuneCountInString(title) > maxTitle {
		return nil, web.ErrProjectTitleTooLong
	}
	if title != "" {
		if err := requireVisibleName(title); err != nil {
			return nil, err
		}
	}
	if title == "" || (projectURL == "" && intro == "") || utf8.RuneCountInString(intro) > maxIntro {
		return nil, web.ErrProjectInputInvalid
	}
	if utf8.RuneCountInString(projectURL) > projectURLMaxLength {
		return nil, web.ErrProjectInputInvalid.WithDetails("项目链接不能超过2048字")
	}
	projectTags := make([]string, 0, len(req.Tags))
	seenTags := make(map[string]bool, len(req.Tags))
	for _, raw := range req.Tags {
		tag := strings.TrimSpace(raw)
		if tag == "" || seenTags[tag] {
			continue
		}
		if err := requireVisibleName(tag); err != nil {
			return nil, err
		}
		if utf8.RuneCountInString(tag) > 32 {
			return nil, web.ErrProjectInputInvalid.WithDetails("项目标签不能超过32字")
		}
		seenTags[tag] = true
		projectTags = append(projectTags, tag)
	}
	if len(projectTags) > 8 {
		return nil, web.ErrProjectInputInvalid.WithDetails("项目标签不能超过8个")
	}
	images, mediaContents, err := projectImages(s.Ds, s.oss, req.Images)
	if err != nil {
		return nil, err
	}
	if repository.Provider == core.RepositoryCodeberg {
		if _, err := codebergProjectDescription(req.Context, repository); err != nil {
			return nil, err
		}
	}
	tags := make([]*ms.ProjectTag, 0, len(projectTags))
	for _, tag := range projectTags {
		tags = append(tags, &ms.ProjectTag{Name: tag})
	}
	input := &core.ProjectUpdateInput{
		Subject: req.Subject,
		Project: &ms.Project{Model: &dbr.Model{ID: req.ID}, Kind: req.Kind, Title: title, Intro: intro, URL: projectURL},
		Images:  images, Tags: tags,
		PersistMedia: func() error { return persistMediaContents(s.oss, mediaContents) },
	}
	project, err := s.Ds.UpdateProject(req.User, input)
	if err != nil {
		if errors.Is(err, moderation.ErrForbiddenWord) {
			return nil, errAIModerationForbidden
		}
		if errors.Is(err, authz.ErrDenied) {
			return nil, web.ErrNoPermission
		}
		if errors.Is(err, authz.ErrInvalid) {
			return nil, web.ErrProjectInputInvalid
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, web.ErrProjectNotExist
		}
		logrus.Errorf("Ds.UpdateProject err: %s", err)
		return nil, web.ErrUpdateProjectFailed
	}
	onProjectUpdated(s, input.Post)
	return (*web.UpdateProjectResp)(project), nil
}

// Match the existing visibility/review cache and search synchronization path.
var onProjectUpdated = func(s *privSrv, post *ms.Post) {
	cache.OnExpireIndexTweetEvent(post.UserID)
	if post.Visibility == ms.PostVisitPrivate || post.AuditStatus != ms.PostAuditApproved {
		if err := s.DeleteSearchPost(post); err != nil {
			logrus.WithError(err).Error("remove edited project post from search")
		}
	} else {
		s.PushPostToSearch(post)
	}
}

func formatCreatedProject(project *ms.Project, creatorUser *ms.User, images []*ms.ProjectImage, tags []*ms.ProjectTag, storage core.ObjectStorageService) *web.CreateProjectResp {
	imageURLs := make([]string, 0, len(images))
	for _, image := range images {
		formatted := dbr.ObjectURL(image.URL)
		if formatted == image.URL && !strings.HasPrefix(formatted, "https://") && !strings.HasPrefix(formatted, "http://") {
			formatted = storage.ObjectURL(image.URL)
		}
		imageURLs = append(imageURLs, formatted)
	}
	tagNames := make([]string, 0, len(tags))
	for _, tag := range tags {
		tagNames = append(tagNames, tag.Name)
	}
	creator := creatorUser.Format()
	return (*web.CreateProjectResp)(&ms.ProjectFormated{
		Kind: project.Kind, AuditStatus: project.AuditStatus,
		ID: project.ID, CreatorID: project.CreatorID, Creator: creator, PostID: project.PostID,
		Title: project.Title, Intro: project.Intro, URL: project.URL, Images: imageURLs, Tags: tagNames,
		Members: []*ms.ProjectMemberFormated{{User: creator, Role: "owner"}}, FollowCount: project.FollowCount,
		Followed: false, CreatedOn: project.CreatedOn,
	})
}

func (s *privSrv) FollowProject(req *web.ProjectFollowReq) (*web.ProjectFollowResp, error) {
	return s.setProjectFollow(req, true)
}

func (s *privSrv) UnfollowProject(req *web.ProjectFollowReq) (*web.ProjectFollowResp, error) {
	return s.setProjectFollow(req, false)
}

func (s *privSrv) setProjectFollow(req *web.ProjectFollowReq, follow bool) (*web.ProjectFollowResp, error) {
	if !conf.ProjectsEnabled() {
		return nil, web.ErrProjectsDisabled
	}
	user, err := s.Ds.GetUserByID(req.Uid)
	if err != nil || !user.HasPermission("community.interact") {
		return nil, web.ErrNoPermission
	}
	if _, err := s.Ds.GetProject(user, req.ID); err != nil {
		return nil, web.ErrProjectNotExist
	}
	status, count, err := s.Ds.SetProjectFollow(req.ID, req.Uid, follow)
	if err != nil {
		logrus.Errorf("Ds.SetProjectFollow err: %s project=%d user=%d", err, req.ID, req.Uid)
		return nil, web.ErrProjectFollowFailed
	}
	return &web.ProjectFollowResp{Status: status, FollowCount: count}, nil
}

func (s *privSrv) DeleteTweet(req *web.DeleteTweetReq) error {
	if req.User == nil {
		return web.ErrNoPermission
	}
	post, err := s.Ds.GetPostByID(req.ID)
	if err != nil {
		logrus.Errorf("Ds.GetPostByID err: %s", err)
		return web.ErrGetPostFailed
	}
	if post.UserID != req.User.ID && !req.User.HasPermission("content.manage") {
		return web.ErrNoPermission
	}
	_, err = s.Ds.DeletePost(post)
	if err != nil {
		logrus.Errorf("Ds.DeletePost delete post failed: %s", err)
		return web.ErrDeletePostFailed
	}
	// 删除索引
	err = s.DeleteSearchPost(post)
	if err != nil {
		logrus.Errorf("s.DeleteSearchPost failed: %s", err)
		return web.ErrDeletePostFailed
	}
	// 缓存处理
	// TODO: 缓存逻辑合并处理
	onTrendsActionEvent(_trendsActionDeleteTweet, req.User.ID)
	onTweetActionEvent(_tweetActionDelete, req.User.ID, req.User.Username)
	return nil
}

func (s *privSrv) DeleteCommentReply(req *web.DeleteCommentReplyReq) error {
	reply, err := s.Ds.GetCommentReplyByID(req.ID)
	if err != nil {
		logrus.Errorf("Ds.GetCommentReplyByID err: %s", err)
		return web.ErrGetReplyFailed
	}
	if req.User.ID != reply.UserID && !req.User.HasPermission("content.manage") {
		return web.ErrNoPermission
	}
	// 执行删除
	err = s.deletePostCommentReply(reply)
	if err != nil {
		logrus.Errorf("s.deletePostCommentReply err: %s", err)
		return web.ErrDeleteCommentFailed
	}
	// 缓存处理， 宽松处理错误
	if comment, err := s.Ds.GetCommentByID(reply.CommentID); err == nil {
		onCommentActionEvent(comment.PostID, comment.ID, _commentActionReplyDelete)
	}
	return nil
}

func (s *privSrv) CreateCommentReply(req *web.CreateCommentReplyReq) (_ *web.CreateCommentReplyResp, xerr error) {
	if err := requireVisibleText(req.Content); err != nil {
		return nil, err
	}
	var (
		post     *ms.Post
		comment  *ms.Comment
		atUserID int64
		err      error
	)

	if post, comment, atUserID, err = s.createPostPreHandler(req.CommentID, req.Uid, req.AtUserID); err != nil {
		return nil, web.ErrCreateReplyFailed
	}
	// 越权修复: 不可见或锁定的帖子不允许回复
	user, err := s.Ds.GetUserByID(req.Uid)
	if err != nil {
		logrus.Errorf("Ds.GetUserByID err: %s", err)
		return nil, web.ErrCreateReplyFailed
	}
	if !user.HasPermission("comment.create") || !s.CanViewTweet(user, post) {
		return nil, web.ErrNoPermission
	}
	if !canReplyToComment(user, comment.UserID, comment.AuditStatus) {
		return nil, web.ErrNoPermission
	}
	if post.IsLock > 0 {
		return nil, web.ErrNoPermission
	}
	if err := checkWriteCaptcha(req.RequestContext, s.captcha, postcaptcha.Comment, req.CaptchaVerifyParam); err != nil {
		return nil, err
	}

	// Review and publication counters depend on the explicit exemption permission.
	needAudit := conf.AuditSetting.Enabled && !user.HasPermission("content.publish_unreviewed") && post.Visibility != ms.PostVisitPrivate

	// 创建评论
	reply := &ms.CommentReply{
		CommentID: req.CommentID,
		UserID:    req.Uid,
		Content:   req.Content,
		AtUserID:  atUserID,
		IP:        req.ClientIP,
		IPLoc:     utils.GetIPLoc(req.ClientIP),
	}
	if needAudit {
		reply.AuditStatus = ms.PostAuditPending
	} else {
		reply.AuditStatus = ms.PostAuditApproved
	}

	reply, err = s.Ds.CreateCommentReply(reply)
	if err != nil {
		if errors.Is(err, moderation.ErrForbiddenWord) {
			return nil, errAIModerationForbidden
		}
		return nil, web.ErrCreateReplyFailed
	}

	if reply.AuditStatus == ms.PostAuditApproved {
		// Counts were committed with the reply; refresh before indexing.
		post, err = s.Ds.GetPostByID(post.ID)
		if err != nil {
			return nil, web.ErrGetPostFailed
		}
		// 更新索引
		s.PushPostToSearch(post)

		// 创建用户消息提醒
		commentMaster, err := s.Ds.GetUserByID(comment.UserID)
		if err == nil && commentMaster.ID != req.Uid {
			onCreateMessageEvent(&ms.Message{
				SenderUserID:   req.Uid,
				ReceiverUserID: commentMaster.ID,
				Type:           ms.MsgTypeReply,
				Brief:          "在泡泡评论下回复了你",
				PostID:         post.ID,
				CommentID:      comment.ID,
				ReplyID:        reply.ID,
			})
		}
		postMaster, err := s.Ds.GetUserByID(post.UserID)
		if err == nil && postMaster.ID != req.Uid && commentMaster.ID != postMaster.ID {
			onCreateMessageEvent(&ms.Message{
				SenderUserID:   req.Uid,
				ReceiverUserID: postMaster.ID,
				Type:           ms.MsgTypeReply,
				Brief:          "在泡泡评论下发布了新回复",
				PostID:         post.ID,
				CommentID:      comment.ID,
				ReplyID:        reply.ID,
			})
		}
		if atUserID > 0 {
			user, err := s.Ds.GetUserByID(atUserID)
			if err == nil && user.ID != req.Uid && commentMaster.ID != user.ID && postMaster.ID != user.ID {
				// 创建消息提醒
				onCreateMessageEvent(&ms.Message{
					SenderUserID:   req.Uid,
					ReceiverUserID: user.ID,
					Type:           ms.MsgTypeReply,
					Brief:          "在泡泡评论的回复中@了你",
					PostID:         post.ID,
					CommentID:      comment.ID,
					ReplyID:        reply.ID,
				})
			}
		}
	}
	// 缓存处理
	onCommentActionEvent(comment.PostID, comment.ID, _commentActionReplyCreate)
	return (*web.CreateCommentReplyResp)(reply), nil
}

func (s *privSrv) DeleteComment(req *web.DeleteCommentReq) error {
	comment, err := s.Ds.GetCommentByID(req.ID)
	if err != nil {
		logrus.Errorf("Ds.GetCommentByID err: %v\n", err)
		return web.ErrGetCommentFailed
	}
	if req.User.ID != comment.UserID && !req.User.HasPermission("content.manage") {
		return web.ErrNoPermission
	}
	if err := s.Ds.DeleteComment(comment); err != nil {
		logrus.Errorf("Ds.DeleteComment err: %s", err)
		return web.ErrDeleteCommentFailed
	}
	if post, err := s.Ds.GetPostByID(comment.PostID); err == nil {
		s.PushPostToSearch(post)
	}
	onCommentActionEvent(comment.PostID, comment.ID, _commentActionDelete)
	return nil
}

func (s *privSrv) HighlightComment(req *web.HighlightCommentReq) (*web.HighlightCommentResp, error) {
	status, err := s.Ds.HighlightComment(req.Uid, req.CommentId)
	if err == cs.ErrNoPermission {
		return nil, web.ErrNoPermission
	} else if err != nil {
		return nil, web.ErrHighlightCommentFailed
	}
	// 缓存处理， 宽松处理错误
	if comment, err := s.Ds.GetCommentByID(req.CommentId); err == nil {
		onCommentActionEvent(comment.PostID, comment.ID, _commentActionHighlight)
	}
	return &web.HighlightCommentResp{
		HighlightStatus: status,
	}, nil
}

func (s *privSrv) CreateComment(req *web.CreateCommentReq) (*web.CreateCommentResp, error) {
	if err := validateContentBlocks(req.Contents); err != nil {
		return nil, err
	}
	// 加载Post
	post, err := s.Ds.GetPostByID(req.PostID)
	if err != nil {
		logrus.Errorf("Ds.GetPostByID err:%s", err)
		return nil, xerror.ServerError
	}
	// 越权修复: 不可见或锁定的帖子不允许评论
	user, err := s.Ds.GetUserByID(req.Uid)
	if err != nil {
		logrus.Errorf("Ds.GetUserByID err: %s", err)
		return nil, xerror.ServerError
	}
	if !user.HasPermission("comment.create") || !s.CanViewTweet(user, post) {
		return nil, web.ErrNoPermission
	}
	if post.IsLock > 0 {
		return nil, web.ErrNoPermission
	}
	if post.CommentCount >= conf.AppSetting.MaxCommentCount {
		return nil, web.ErrMaxCommentCount
	}
	if err := checkWriteCaptcha(req.RequestContext, s.captcha, postcaptcha.Comment, req.CaptchaVerifyParam); err != nil {
		return nil, err
	}

	// Validate references before publishing them; they may be shared elsewhere.
	validContents, err := checkedDiscussionContents(s.Ds, req.Contents)
	if err != nil {
		return nil, err
	}

	if err := persistMediaContents(s.oss, validContents); err != nil {
		return nil, xerror.ServerError
	}

	// Review and publication counters depend on the explicit exemption permission.
	// 私密帖子仅作者可见 无需审核
	needAudit := conf.AuditSetting.Enabled && !user.HasPermission("content.publish_unreviewed") && post.Visibility != ms.PostVisitPrivate
	comment := &ms.Comment{
		PostID: post.ID,
		UserID: req.Uid,
		IP:     req.ClientIP,
		IPLoc:  utils.GetIPLoc(req.ClientIP),
	}
	if needAudit {
		comment.AuditStatus = ms.PostAuditPending
	} else {
		comment.AuditStatus = ms.PostAuditApproved
	}
	commentContents := make([]*ms.CommentContent, 0, len(validContents))
	for _, item := range validContents {
		commentContents = append(commentContents, &ms.CommentContent{
			UserID:  req.Uid,
			Content: item.Content,
			Type:    item.Type,
			Sort:    item.Sort,
		})
	}
	comment, err = s.Ds.CreateCommentWithContents(comment, commentContents)
	if err != nil {
		if errors.Is(err, moderation.ErrForbiddenWord) {
			return nil, errAIModerationForbidden
		}
		logrus.Errorf("Ds.CreateCommentWithContents err:%s", err)
		return nil, web.ErrCreateCommentFailed
	}

	if comment.AuditStatus == ms.PostAuditApproved {
		post, err = s.Ds.GetPostByID(post.ID)
		if err != nil {
			return nil, web.ErrGetPostFailed
		}
		// 更新索引
		s.PushPostToSearch(post)

		// 创建用户消息提醒
		postMaster, err := s.Ds.GetUserByID(post.UserID)
		if err == nil && postMaster.ID != req.Uid {
			onCreateMessageEvent(&ms.Message{
				SenderUserID:   req.Uid,
				ReceiverUserID: postMaster.ID,
				Type:           ms.MsgtypeComment,
				Brief:          "在泡泡中评论了你",
				PostID:         post.ID,
				CommentID:      comment.ID,
			})
		}
		for _, u := range req.Users {
			user, err := s.Ds.GetUserByUsername(u)
			if err != nil || user.ID == req.Uid || user.ID == postMaster.ID {
				continue
			}

			// 创建消息提醒
			onCreateMessageEvent(&ms.Message{
				SenderUserID:   req.Uid,
				ReceiverUserID: user.ID,
				Type:           ms.MsgtypeComment,
				Brief:          "在泡泡评论中@了你",
				PostID:         post.ID,
				CommentID:      comment.ID,
			})
		}
	}
	// 缓存处理
	onCommentActionEvent(comment.PostID, comment.ID, _commentActionCreate)
	return (*web.CreateCommentResp)(comment), nil
}

func (s *privSrv) CollectionTweet(req *web.CollectionTweetReq) (*web.CollectionTweetResp, error) {
	status := false
	collection, err := s.Ds.GetUserPostCollection(req.ID, req.Uid)
	if err != nil {
		// 创建Star
		if _, xerr := s.createPostCollection(req.ID, req.Uid); xerr != nil {
			return nil, xerr
		}
		status = true
	} else {
		// 取消Star
		if xerr := s.deletePostCollection(collection); xerr != nil {
			return nil, xerr
		}
	}
	return &web.CollectionTweetResp{
		Status: status,
	}, nil
}

func (s *privSrv) StarTweet(req *web.StarTweetReq) (*web.StarTweetResp, error) {
	status := false
	star, err := s.Ds.GetUserPostStar(req.ID, req.Uid)
	if err != nil {
		// 创建Star
		if _, xerr := s.createPostStar(req.ID, req.Uid); xerr != nil {
			return nil, xerr
		}
		status = true
	} else {
		// 取消Star
		if xerr := s.deletePostStar(star); xerr != nil {
			return nil, xerr
		}
	}
	return &web.StarTweetResp{
		Status: status,
	}, nil
}

func (s *privSrv) VisibleTweet(req *web.VisibleTweetReq) (*web.VisibleTweetResp, error) {
	if req.Visibility >= web.TweetVisitInvalid {
		return nil, xerror.InvalidParams
	}
	post, err := s.Ds.GetPostByID(req.ID)
	if err != nil {
		return nil, web.ErrVisblePostFailed
	}
	if xerr := checkPermision(req.User, post.UserID); xerr != nil {
		return nil, xerr
	}
	post, err = s.Ds.SetPostVisibilityForReview(req.User, post.ID, ms.PostVisibleT(req.Visibility.ToVisibleValue()))
	if err != nil {
		if errors.Is(err, moderation.ErrForbiddenWord) {
			return nil, errAIModerationForbidden
		}
		logrus.Warnf("s.Ds.SetPostVisibilityForReview: %s", err)
		return nil, web.ErrVisblePostFailed
	}
	cache.OnExpireIndexTweetEvent(post.UserID)

	// 搜索索引同步: 仅已过审的非私密帖保留在索引中
	if post.Visibility == ms.PostVisitPrivate || post.AuditStatus != ms.PostAuditApproved {
		if err := s.DeleteSearchPost(post); err != nil {
			logrus.Errorf("s.DeleteSearchPost err: %s", err)
		}
	} else {
		s.PushPostToSearch(post)
	}

	return &web.VisibleTweetResp{
		Visibility: req.Visibility,
	}, nil
}

func (s *privSrv) StickTweet(req *web.StickTweetReq) (*web.StickTweetResp, error) {
	post, err := s.Ds.GetPostByID(req.ID)
	if err != nil {
		logrus.Errorf("Ds.GetPostByID err: %v\n", err)
		return nil, web.ErrStickPostFailed
	}
	if !req.User.HasPermission("content.manage") {
		return nil, web.ErrNoPermission
	}
	status, err := s.Ds.StickPost(post)
	if err != nil {
		return nil, web.ErrStickPostFailed
	}
	return &web.StickTweetResp{
		StickStatus: status,
	}, nil
}

func (s *privSrv) HighlightTweet(req *web.HighlightTweetReq) (res *web.HighlightTweetResp, err error) {
	if status, xerr := s.Ds.HighlightPost(req.User.ID, req.ID); xerr == nil {
		res = &web.HighlightTweetResp{
			HighlightStatus: status,
		}
	} else if xerr == cs.ErrNoPermission {
		err = web.ErrNoPermission
		logrus.Warnf("highlight tweet occurs no permision error with userId=%d postId=%d", req.User.ID, req.ID)
	} else {
		err = web.ErrHighlightPostFailed
		logrus.Warnf("highlight tweet err: %s with userId=%d postId=%d", xerr, req.User.ID, req.ID)
	}
	return
}

func (s *privSrv) LockTweet(req *web.LockTweetReq) (*web.LockTweetResp, error) {
	post, err := s.Ds.GetPostByID(req.ID)
	if err != nil {
		return nil, web.ErrLockPostFailed
	}
	if post.UserID != req.User.ID && !req.User.HasPermission("content.manage") {
		return nil, web.ErrNoPermission
	}
	status, err := s.Ds.LockPost(post)
	if err != nil {
		return nil, web.ErrLockPostFailed
	}
	return &web.LockTweetResp{
		LockStatus: status,
	}, nil
}

func (s *privSrv) deletePostCommentReply(reply *ms.CommentReply) error {
	err := s.Ds.DeleteCommentReply(reply)
	if err != nil {
		return err
	}
	// 加载Comment
	comment, err := s.Ds.GetCommentByID(reply.CommentID)
	if err != nil {
		return err
	}
	// 加载comment的post
	post, err := s.Ds.GetPostByID(comment.PostID)
	if err != nil {
		return err
	}
	// 更新索引
	s.PushPostToSearch(post)
	return nil
}

func (s *privSrv) createPostPreHandler(commentID int64, userID, atUserID int64) (*ms.Post, *ms.Comment, int64,
	error,
) {
	// 加载Comment
	comment, err := s.Ds.GetCommentByID(commentID)
	if err != nil {
		return nil, nil, atUserID, err
	}

	// 加载comment的post
	post, err := s.Ds.GetPostByID(comment.PostID)
	if err != nil {
		return nil, nil, atUserID, err
	}

	if post.CommentCount >= conf.AppSetting.MaxCommentCount {
		return nil, nil, atUserID, web.ErrMaxCommentCount
	}

	if userID == atUserID {
		atUserID = 0
	}

	if atUserID > 0 {
		// 检测目前用户是否存在
		users, _ := s.Ds.GetUsersByIDs([]int64{atUserID})
		if len(users) == 0 {
			atUserID = 0
		}
	}

	return post, comment, atUserID, nil
}

// checkCommentThumbsTarget 评论点赞的目标校验(安全审计02 低-1):
// 原实现全链路没有 CanViewTweet 检查, 可对私密/待审帖下的评论刷赞/踩;
// 且 DAO 按 commentId 更新计数, 未校验 tweetId 与评论的从属关系。
// 此处统一收口: 评论必须属于该帖, 且操作者对该帖满足点赞/收藏同级权限。
// 所有失败统一返回 ErrNoPermission, 避免借响应差异探测私密帖下评论 ID 是否存在。
func (s *privSrv) checkCommentThumbsTarget(tweetId, commentId, userID int64) error {
	comment, err := s.Ds.GetCommentByID(commentId)
	if err != nil || comment.PostID != tweetId {
		return web.ErrNoPermission
	}
	post, err := s.Ds.GetPostByID(tweetId)
	if err != nil {
		return web.ErrNoPermission
	}
	return s.checkPostActPermission(post, userID)
}

// checkReplyThumbsTarget 回复点赞的目标校验(安全审计02 低-1):
// 回复必须属于该评论, 其余口径同评论点赞。
func (s *privSrv) checkReplyThumbsTarget(tweetId, commentId, replyId, userID int64) error {
	reply, err := s.Ds.GetCommentReplyByID(replyId)
	if err != nil || reply.CommentID != commentId {
		return web.ErrNoPermission
	}
	return s.checkCommentThumbsTarget(tweetId, commentId, userID)
}

// checkPostActPermission 点赞/收藏等写操作的统一权限校验(收口 #12):
// 首先复用 CanViewTweet 的统一读口径 —— 作者/管理员/审核员放行, 其余要求已过审且满足可见性
// (公开 / 关注可见=已关注作者), 修复原先四段近重复的"仅私密帖拒他人"判断漏掉
// 好友可见/关注可见/未过审帖子的 bug;
// 其次保留原判断中更严格的口径: 私密帖的写操作仅作者本人, 管理员/审核员不豁免
// (CanViewTweet 对管理侧放行, 此处不因收口而放宽权限)。
func (s *privSrv) checkPostActPermission(post *ms.Post, userID int64) error {
	user, err := s.Ds.GetUserByID(userID)
	if err != nil {
		logrus.Errorf("Ds.GetUserByID err: %s", err)
		return web.ErrNoPermission
	}
	if !user.HasPermission("community.interact") || !s.CanViewTweet(user, post) {
		return web.ErrNoPermission
	}
	if post.Visibility == core.PostVisitPrivate && post.UserID != userID {
		return web.ErrNoPermission
	}
	return nil
}

func (s *privSrv) createPostStar(postID, userID int64) (*ms.PostStar, error) {
	post, err := s.Ds.GetPostByID(postID)
	if err != nil {
		return nil, xerror.ServerError
	}

	// 私密/好友/关注/未过审post不可操作(统一走 CanViewTweet, 关闭 TODO 是bug)
	if xerr := s.checkPostActPermission(post, userID); xerr != nil {
		return nil, xerr
	}

	// 未过审帖子禁止点赞(含作者本人): CanViewTweet 对作者无条件放行,
	// 需单独拦截, 防止"作者自赞 + 公开点赞列表"绕过审核泄露待审内容(安全审计02 中-1)
	if post.AuditStatus != ms.PostAuditApproved {
		return nil, web.ErrNoPermission
	}

	star, err := s.Ds.CreatePostStar(postID, userID)
	if err != nil {
		return nil, xerror.ServerError
	}

	post, err = s.Ds.GetPostByID(post.ID)
	if err != nil {
		return nil, xerror.ServerError
	}

	// 更新索引
	s.PushPostToSearch(post)
	return star, nil
}

func (s *privSrv) deletePostStar(star *ms.PostStar) error {
	post, err := s.Ds.GetPostByID(star.PostID)
	if err != nil {
		return xerror.ServerError
	}

	// 私密/好友/关注/未过审post不可操作(统一走 CanViewTweet, 关闭 TODO 是bug)
	if xerr := s.checkPostActPermission(post, star.UserID); xerr != nil {
		return xerr
	}

	if err = s.Ds.DeletePostStar(star); err != nil {
		return xerror.ServerError
	}

	post, err = s.Ds.GetPostByID(post.ID)
	if err != nil {
		return xerror.ServerError
	}

	// 更新索引
	s.PushPostToSearch(post)
	return nil
}

func (s *privSrv) createPostCollection(postID, userID int64) (*ms.PostCollection, error) {
	post, err := s.Ds.GetPostByID(postID)
	if err != nil {
		return nil, xerror.ServerError
	}

	// 私密/好友/关注/未过审post不可操作(统一走 CanViewTweet, 关闭 TODO 是bug)
	if xerr := s.checkPostActPermission(post, userID); xerr != nil {
		return nil, xerr
	}

	// 未过审帖子禁止收藏(含作者本人), 口径同点赞(安全审计02 中-1)
	if post.AuditStatus != ms.PostAuditApproved {
		return nil, web.ErrNoPermission
	}

	collection, err := s.Ds.CreatePostCollection(postID, userID)
	if err != nil {
		return nil, xerror.ServerError
	}

	post, err = s.Ds.GetPostByID(post.ID)
	if err != nil {
		return nil, xerror.ServerError
	}

	// 更新索引
	s.PushPostToSearch(post)
	return collection, nil
}

func (s *privSrv) deletePostCollection(collection *ms.PostCollection) error {
	post, err := s.Ds.GetPostByID(collection.PostID)
	if err != nil {
		return xerror.ServerError
	}

	// 私密/好友/关注/未过审post不可操作(统一走 CanViewTweet, 关闭 TODO 是bug)
	if xerr := s.checkPostActPermission(post, collection.UserID); xerr != nil {
		return xerr
	}
	if err = s.Ds.DeletePostCollection(collection); err != nil {
		return xerror.ServerError
	}

	post, err = s.Ds.GetPostByID(post.ID)
	if err != nil {
		return xerror.ServerError
	}

	// 更新索引
	s.PushPostToSearch(post)
	return nil
}

func newPrivSrv(s *base.DaoServant, oss core.ObjectStorageService) api.Priv {
	gate, err := postcaptcha.Default()
	if err != nil {
		logrus.Fatalf("Invalid publishing CAPTCHA configuration: %s", err)
	}
	return &privSrv{
		DaoServant: s,
		oss:        oss,
		captcha:    gate,
	}
}

func newPrivChain() api.PrivChain {
	return &privChain{}
}
