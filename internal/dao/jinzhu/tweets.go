// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package jinzhu

import (
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/application/searchindex"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/pkg/debug"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type tweetSrv struct {
	db *gorm.DB
}

type tweetManageSrv struct {
	cacheIndex core.CacheIndexService
	db         *gorm.DB
}

type tweetHelpSrv struct {
	db *gorm.DB
}

type tweetSrvA struct {
	db *gorm.DB
}

type tweetManageSrvA struct {
	db *gorm.DB
}

type tweetHelpSrvA struct {
	db *gorm.DB
}

func newTweetService(db *gorm.DB) core.TweetService {
	return &tweetSrv{
		db: db,
	}
}

func newTweetManageService(db *gorm.DB, cacheIndex core.CacheIndexService) core.TweetManageService {
	return &tweetManageSrv{
		cacheIndex: cacheIndex,
		db:         db,
	}
}

func newTweetHelpService(db *gorm.DB) core.TweetHelpService {
	return &tweetHelpSrv{
		db: db,
	}
}

func newTweetServantA(db *gorm.DB) core.TweetServantA {
	return &tweetSrvA{
		db: db,
	}
}

func newTweetManageServantA(db *gorm.DB) core.TweetManageServantA {
	return &tweetManageSrvA{
		db: db,
	}
}

func newTweetHelpServantA(db *gorm.DB) core.TweetHelpServantA {
	return &tweetHelpSrvA{
		db: db,
	}
}

// MergePosts post数据整合
func (s *tweetHelpSrv) MergePosts(posts []*ms.Post) ([]*ms.PostFormated, error) {
	postIds := make([]int64, 0, len(posts))
	userIds := make([]int64, 0, len(posts))
	for _, post := range posts {
		postIds = append(postIds, post.ID)
		userIds = append(userIds, post.UserID)
	}

	postContents, err := s.getPostContentsByIDs(postIds)
	if err != nil {
		return nil, err
	}

	users, err := s.getUsersByIDs(userIds)
	if err != nil {
		return nil, err
	}

	userMap := make(map[int64]*dbr.UserFormated, len(users))
	for _, user := range users {
		userMap[user.ID] = user.Format()
	}

	contentMap := make(map[int64][]*dbr.PostContentFormated, len(postContents))
	for _, content := range postContents {
		contentMap[content.PostID] = append(contentMap[content.PostID], content.Format())
	}

	// 数据整合
	postsFormated := make([]*dbr.PostFormated, 0, len(posts))
	for _, post := range posts {
		postFormated := post.Format()
		postFormated.User = userMap[post.UserID]
		if postFormated.User == nil {
			postFormated.User = ms.GhostUserFormated
		}
		postFormated.Contents = contentMap[post.ID]
		postsFormated = append(postsFormated, postFormated)
	}
	return postsFormated, nil
}

// RevampPosts post数据整形修复
func (s *tweetHelpSrv) RevampPosts(posts []*ms.PostFormated) ([]*ms.PostFormated, error) {
	postIds := make([]int64, 0, len(posts))
	userIds := make([]int64, 0, len(posts))
	for _, post := range posts {
		postIds = append(postIds, post.ID)
		userIds = append(userIds, post.UserID)
	}

	postContents, err := s.getPostContentsByIDs(postIds)
	if err != nil {
		return nil, err
	}

	users, err := s.getUsersByIDs(userIds)
	if err != nil {
		return nil, err
	}

	userMap := make(map[int64]*dbr.UserFormated, len(users))
	for _, user := range users {
		userMap[user.ID] = user.Format()
	}

	contentMap := make(map[int64][]*dbr.PostContentFormated, len(postContents))
	for _, content := range postContents {
		contentMap[content.PostID] = append(contentMap[content.PostID], content.Format())
	}

	// 数据整合
	for _, post := range posts {
		post.User = userMap[post.UserID]
		if post.User == nil {
			post.User = ms.GhostUserFormated
		}
		post.Contents = contentMap[post.ID]
	}
	return posts, nil
}

func (s *tweetHelpSrv) getPostContentsByIDs(ids []int64) ([]*dbr.PostContent, error) {
	return (&dbr.PostContent{}).List(s.db, &dbr.ConditionsT{
		"post_id IN ?": ids,
		"ORDER":        "sort ASC",
	}, 0, 0)
}

func (s *tweetHelpSrv) getUsersByIDs(ids []int64) ([]*dbr.User, error) {
	user := &dbr.User{}

	return user.List(s.db, &dbr.ConditionsT{
		"id IN ?": ids,
	}, 0, 0)
}

func (s *tweetManageSrv) CreateAttachment(obj *ms.Attachment) (int64, error) {
	if obj == nil {
		return 0, authz.ErrInvalid
	}
	permission, action := authz.ContentUpload, "upload.community"
	if obj.Purpose == dbr.AttachmentPurposeImageHost {
		permission, action = authz.ImageHostUpload, "upload.image_host"
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if _, err := lockIdentityPolicy(tx, authorStub(obj.UserID), permission); err != nil {
			return err
		}
		if _, err := obj.Create(tx); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, obj.UserID, action, "attachment", obj.ID, nil, map[string]any{
			"name": obj.Name, "size": obj.FileSize, "mime_type": obj.MimeType, "purpose": obj.Purpose, "verified": obj.Verified,
		})
	})
	if err != nil {
		return 0, err
	}
	return obj.ID, nil
}

func (s *tweetManageSrv) DeletePost(post *ms.Post) ([]string, error) {
	files, err := s.deletePostData(post)
	if err == nil {
		s.cacheIndex.SendAction(core.IdxActDeletePost, post)
	}
	return files, err
}

// When called inside a moderation transaction, only update indexes after the outer commit.
func (s *tweetManageSrv) deletePostData(post *ms.Post) ([]string, error) {
	var mediaContents []string
	postId := post.ID
	postContent := &dbr.PostContent{}
	err := s.db.Transaction(
		func(tx *gorm.DB) error {
			if err := reviewPolicyLock(tx); err != nil {
				return err
			}
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND is_del = 0", postId).First(post).Error; err != nil {
				return err
			}
			if err := cancelTargetReviewsTx(tx, ms.ReviewPost, []int64{postId}); err != nil {
				return err
			}
			if contents, err := postContent.MediaContentsByPostId(tx, postId); err == nil {
				mediaContents = contents
			} else {
				return err
			}

			// 删推文
			if err := post.Delete(tx); err != nil {
				return err
			}

			// 删内容
			if err := postContent.DeleteByPostId(tx, postId); err != nil {
				return err
			}

			// 删评论
			if contents, err := s.deleteCommentByPostId(tx, postId); err == nil {
				mediaContents = append(mediaContents, contents...)
			} else {
				return err
			}

			// 仅已过审帖子递减标签计数(待审/被拒帖创建时未计数, 避免误减他人贡献的计数)
			if post.AuditStatus == dbr.PostAuditApproved && post.Visibility != ms.PostVisitPrivate {
				if err := deleteTags(tx, reviewTags(post.Tags)); err != nil {
					return err
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return mediaContents, nil
}

func (s *tweetManageSrv) deleteCommentByPostId(db *gorm.DB, postId int64) ([]string, error) {
	comment := &dbr.Comment{}
	commentContent := &dbr.CommentContent{}

	// 获取推文的所有评论id
	commentIds, err := comment.CommentIdsByPostId(db, postId)
	if err != nil {
		return nil, err
	}
	var replyIDs []int64
	if err := db.Model(&ms.CommentReply{}).Where("comment_id IN ?", commentIds).Pluck("id", &replyIDs).Error; err != nil {
		return nil, err
	}
	if err := cancelTargetReviewsTx(db, ms.ReviewComment, commentIds); err != nil {
		return nil, err
	}
	if err := cancelTargetReviewsTx(db, ms.ReviewReply, replyIDs); err != nil {
		return nil, err
	}

	// 获取评论的媒体内容
	mediaContents, err := commentContent.MediaContentsByCommentId(db, commentIds)
	if err != nil {
		return nil, err
	}

	// 删评论
	if err = comment.DeleteByPostId(db, postId); err != nil {
		return nil, err
	}

	// 删评论内容
	if err = commentContent.DeleteByCommentIds(db, commentIds); err != nil {
		return nil, err
	}

	// 删评论的评论
	if err = (&dbr.CommentReply{}).DeleteByCommentIds(db, commentIds); err != nil {
		return nil, err
	}

	return mediaContents, nil
}

type postFlag struct {
	column string
	status func(*ms.Post) int
}

func (s *tweetManageSrv) LockPost(post *ms.Post) (int, error) {
	return s.togglePostFlag(post, postFlag{
		column: "is_lock",
		status: func(post *ms.Post) int { return post.IsLock },
	})
}

func (s *tweetManageSrv) StickPost(post *ms.Post) (int, error) {
	status, err := s.togglePostFlag(post, postFlag{
		column: "is_top",
		status: func(post *ms.Post) int { return post.IsTop },
	})
	if err != nil {
		return 0, err
	}
	s.cacheIndex.SendAction(core.IdxActStickPost, post)
	return status, nil
}

func (s *tweetManageSrv) togglePostFlag(post *ms.Post, flag postFlag) (int, error) {
	if post == nil || post.Model == nil || post.ID <= 0 {
		return 0, gorm.ErrInvalidData
	}
	column := clause.Column{Name: flag.column}
	// GORM uses the model's primary key and scans the returned flag into post.
	result := s.db.Model(post).
		Clauses(clause.Returning{Columns: []clause.Column{column}}).
		Where("is_del = 0").
		UpdateColumn(flag.column, gorm.Expr("1 - ?", column))
	if result.Error != nil {
		return 0, result.Error
	}
	if result.RowsAffected == 0 {
		return 0, gorm.ErrRecordNotFound
	}
	return flag.status(post), nil
}

func (s *tweetManageSrv) HighlightPost(userId int64, postId int64) (res int, err error) {
	var post dbr.Post
	tx := s.db.Begin()
	defer tx.Rollback()
	post.Get(tx)
	if err = tx.Where("id = ? AND is_del = 0", postId).First(&post).Error; err != nil {
		return
	}
	if post.UserID != userId {
		return 0, cs.ErrNoPermission
	}
	post.IsEssence = 1 - post.IsEssence
	if err = post.Update(tx, "is_essence"); err != nil {
		return
	}
	tx.Commit()
	return post.IsEssence, nil
}

func (s *tweetSrv) GetPostByID(id int64) (*ms.Post, error) {
	post := &dbr.Post{
		Model: &dbr.Model{
			ID: id,
		},
	}
	return post.Get(s.db)
}

func (s *tweetSrv) GetPosts(conditions ms.ConditionsT, offset, limit int) ([]*ms.Post, error) {
	return (&dbr.Post{}).List(s.db, conditions, offset, limit)
}

func (s *tweetSrv) ListUserTweets(userId int64, style uint8, justEssence bool, limit, offset int) (res []*ms.Post, total int64, err error) {
	db := s.db.Model(&dbr.Post{}).Where("user_id = ?", userId)
	switch style {
	case cs.StyleUserTweetsAdmin:
		fallthrough
	case cs.StyleUserTweetsSelf:
		// 作者/管理员可见全部状态(含待审核)
		db = db.Where("visibility >= ?", cs.TweetVisitPrivate)
	case cs.StyleUserTweetsFriend:
		db = db.Where("visibility >= ? AND audit_status = ?", cs.TweetVisitFriend, dbr.PostAuditApproved)
	case cs.StyleUserTweetsFollowing:
		db = db.Where("visibility >= ? AND audit_status = ?", cs.TweetVisitFollowing, dbr.PostAuditApproved)
	case cs.StyleUserTweetsGuest:
		fallthrough
	default:
		db = db.Where("visibility >= ? AND audit_status = ?", cs.TweetVisitPublic, dbr.PostAuditApproved)
	}
	if justEssence {
		db = db.Where("is_essence=1")
	}
	if err = db.Count(&total).Error; err != nil {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Offset(offset).Limit(limit)
	}
	if err = db.Order("is_top DESC, latest_replied_on DESC").Find(&res).Error; err != nil {
		return
	}
	return
}

func (s *tweetSrv) ListIndexNewestTweets(limit, offset int) (res []*ms.Post, total int64, err error) {
	// 公共广场仅展示已过审的公开帖
	db := s.db.Model(&dbr.Post{}).Where("visibility >= ? AND audit_status = ?", cs.TweetVisitPublic, dbr.PostAuditApproved)
	if err = db.Count(&total).Error; err != nil {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Offset(offset).Limit(limit)
	}
	if err = db.Order("is_top DESC, latest_replied_on DESC").Find(&res).Error; err != nil {
		return
	}
	return
}

func (s *tweetSrv) ListIndexHotsTweets(limit, offset int) (res []*ms.Post, total int64, err error) {
	db := s.db.Model(&dbr.Post{}).
		Joins(fmt.Sprintf("LEFT JOIN %s metric ON %s.id=metric.post_id", _post_metric_, _post_)).
		Where("visibility >= ? AND audit_status = ? AND metric.is_del = 0", cs.TweetVisitPublic, dbr.PostAuditApproved)
	if err = db.Count(&total).Error; err != nil {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Offset(offset).Limit(limit)
	}
	if err = db.Order("is_top DESC, metric.rank_score DESC, latest_replied_on DESC").Find(&res).Error; err != nil {
		return
	}
	return
}

func (s *tweetSrv) ListSyncSearchTweets(limit, offset int) (res []*ms.Post, total int64, err error) {
	// 搜索引擎仅同步已过审且可见性在搜索白名单内的帖子
	db := s.db.Model(&dbr.Post{}).
		Where("audit_status = ? AND visibility IN ?", dbr.PostAuditApproved, searchindex.SearchableVisibilities())
	if err = db.Count(&total).Error; err != nil {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Offset(offset).Limit(limit)
	}
	if err = db.Find(&res).Error; err != nil {
		return
	}
	return
}

func (s *tweetSrv) ListUnindexableSearchTweets(limit, offset int) (res []*ms.Post, total int64, err error) {
	// 搜索引擎清理待审/拒绝、非搜索白名单可见性、保留值以及已删除等不应保留索引的帖子
	db := s.db.Unscoped().Model(&dbr.Post{}).
		Where("is_del <> 0 OR audit_status <> ? OR visibility NOT IN ?",
			dbr.PostAuditApproved, searchindex.SearchableVisibilities())
	if err = db.Count(&total).Error; err != nil {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Offset(offset).Limit(limit)
	}
	if err = db.Find(&res).Error; err != nil {
		return
	}
	return
}

func (s *tweetSrv) ListFollowingTweets(userId int64, limit, offset int) (res []*ms.Post, total int64, err error) {
	// 好友功能已移除: 仅按关注关系查询(关注可见=60 公开=90 均满足 visibility>=60)
	var beFollowIds []int64
	if err = s.db.Table(_following_).Where("user_id=? AND is_del=0", userId).Select("follow_id").Find(&beFollowIds).Error; err != nil {
		return
	}
	db := s.db.Model(&dbr.Post{})
	// 私密帖免审仅作者可见 关注/公开帖需过审后才对他人可见
	if len(beFollowIds) > 0 {
		db = db.Where("user_id=? OR ((visibility>=60 AND audit_status=1) AND user_id IN(?))", userId, beFollowIds)
	} else {
		db = db.Where("user_id = ?", userId)
	}
	if err = db.Count(&total).Error; err != nil {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Offset(offset).Limit(limit)
	}
	if err = db.Order("is_top DESC, latest_replied_on DESC").Find(&res).Error; err != nil {
		return
	}
	return
}

func (s *tweetSrv) GetPostCount(conditions ms.ConditionsT) (int64, error) {
	return (&dbr.Post{}).Count(s.db, conditions)
}

func (s *tweetSrv) GetUserPostStar(postID, userID int64) (*ms.PostStar, error) {
	star := &dbr.PostStar{
		PostID: postID,
		UserID: userID,
	}
	return star.Get(s.db)
}

func (s *tweetSrv) GetUserPostStars(userID int64, limit int, offset int) ([]*ms.PostStar, error) {
	star := &dbr.PostStar{
		UserID: userID,
	}
	return star.List(s.db, &dbr.ConditionsT{
		"ORDER": s.db.NamingStrategy.TableName("PostStar") + ".id DESC",
	}, s.starListViewer(userID), limit, offset)
}

// GetUserPostStarsWithCount reuses one resolved viewer for both queries. This
// keeps List and Count on the same authorization identity and avoids loading
// the current user's admin/role fields twice for a single GetStars request.
func (s *tweetSrv) GetUserPostStarsWithCount(userID int64, limit int, offset int) (res []*ms.PostStar, total int64, err error) {
	star := &dbr.PostStar{
		UserID: userID,
	}
	viewer := s.starListViewer(userID)
	if total, err = star.Count(s.db, viewer, &dbr.ConditionsT{}); err != nil {
		return
	}
	res, err = star.List(s.db, &dbr.ConditionsT{
		"ORDER": s.db.NamingStrategy.TableName("PostStar") + ".id DESC",
	}, viewer, limit, offset)
	return
}

func (s *tweetSrv) ListUserStarTweets(user *cs.VistUser, viewer *ms.User, limit int, offset int) (res []*ms.PostStar, total int64, err error) {
	star := &dbr.PostStar{
		UserID: user.UserId,
	}
	if total, err = star.Count(s.db, viewer, &dbr.ConditionsT{}); err != nil {
		return
	}
	res, err = star.List(s.db, &dbr.ConditionsT{
		"ORDER": s.db.NamingStrategy.TableName("PostStar") + ".id DESC",
	}, viewer, limit, offset)
	return
}

// starListViewer reloads current permissions and fails closed on lookup errors.
func (s *tweetSrv) starListViewer(userID int64) *dbr.User {
	viewer := &dbr.User{Model: &dbr.Model{ID: userID}}
	var me dbr.User
	if userID > 0 && s.db.Where("id = ?", userID).First(&me).Error == nil {
		if dbr.LoadUserIdentities(s.db, &me) == nil {
			return &me
		}
	}
	return viewer
}

func (s *tweetSrv) getUserTweets(db *gorm.DB, user *cs.VistUser, limit int, offset int) (res []*ms.Post, total int64, err error) {
	visibilities := []core.PostVisibleT{core.PostVisitPublic}
	switch user.RelTyp {
	// 好友功能已移除: 好友可见按私密口径(仅作者/管理员可见)
	case cs.RelationAdmin, cs.RelationSelf:
		visibilities = append(visibilities, core.PostVisitPrivate, core.PostVisitFriend)
	case cs.RelationGuest:
		fallthrough
	default:
		// nothing
	}
	db = db.Where("visibility IN ? AND is_del=0", visibilities)
	// 非作者/管理员关系: 仅已过审帖可见(私密帖本就不在可见性列表中)
	if user.RelTyp != cs.RelationAdmin && user.RelTyp != cs.RelationSelf {
		db = db.Where("audit_status = ?", dbr.PostAuditApproved)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Offset(offset).Limit(limit)
	}
	err = db.Order("latest_replied_on DESC").Find(&res).Error
	return
}

func (s *tweetSrv) ListUserMediaTweets(user *cs.VistUser, limit int, offset int) ([]*ms.Post, int64, error) {
	db := s.db.Table(_post_by_media_).Where("user_id=?", user.UserId)
	return s.getUserTweets(db, user, limit, offset)
}

func (s *tweetSrv) ListUserCommentTweets(user *cs.VistUser, limit int, offset int) ([]*ms.Post, int64, error) {
	db := s.db.Table(_post_by_comment_).Where("comment_user_id=?", user.UserId)
	return s.getUserTweets(db, user, limit, offset)
}

func (s *tweetSrv) GetUserPostStarCount(userID int64) (int64, error) {
	star := &dbr.PostStar{
		UserID: userID,
	}
	return star.Count(s.db, s.starListViewer(userID), &dbr.ConditionsT{})
}

func (s *tweetSrv) GetUserPostCollection(postID, userID int64) (*ms.PostCollection, error) {
	star := &dbr.PostCollection{
		PostID: postID,
		UserID: userID,
	}
	return star.Get(s.db)
}

func (s *tweetSrv) GetUserPostCollections(userID int64, offset, limit int) ([]*ms.PostCollection, error) {
	collection := &dbr.PostCollection{
		UserID: userID,
	}

	return collection.List(s.db, &dbr.ConditionsT{
		"ORDER": s.db.NamingStrategy.TableName("PostCollection") + ".id DESC",
	}, offset, limit)
}

func (s *tweetSrv) GetUserPostCollectionCount(userID int64) (int64, error) {
	collection := &dbr.PostCollection{
		UserID: userID,
	}
	return collection.Count(s.db, &dbr.ConditionsT{})
}

func (s *tweetSrv) GetPostContentsByIDs(ids []int64) ([]*ms.PostContent, error) {
	return (&dbr.PostContent{}).List(s.db, &dbr.ConditionsT{
		"post_id IN ?": ids,
		"ORDER":        "sort ASC",
	}, 0, 0)
}

func (s *tweetSrv) GetPostContentByID(id int64) (*ms.PostContent, error) {
	return (&dbr.PostContent{
		Model: &dbr.Model{
			ID: id,
		},
	}).Get(s.db)
}

func (s *tweetSrvA) TweetInfoById(id int64) (*cs.TweetInfo, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetSrvA) TweetItemById(id int64) (*cs.TweetItem, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetSrvA) UserTweets(visitorId, userId int64) (cs.TweetList, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetSrvA) ReactionByTweetId(userId int64, tweetId int64) (*cs.ReactionItem, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetSrvA) UserReactions(userId int64, offset int, limit int) (cs.ReactionList, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetSrvA) FavoriteByTweetId(userId int64, tweetId int64) (*cs.FavoriteItem, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetSrvA) UserFavorites(userId int64, offset int, limit int) (cs.FavoriteList, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetSrvA) AttachmentByTweetId(userId int64, tweetId int64) (*cs.AttachmentBill, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetManageSrvA) CreateAttachment(obj *cs.Attachment) (int64, error) {
	// TODO
	return 0, debug.ErrNotImplemented
}

func (s *tweetManageSrvA) CreateTweet(userId int64, req *cs.NewTweetReq) (*cs.TweetItem, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetManageSrvA) DeleteTweet(userId int64, tweetId int64) ([]string, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetManageSrvA) LockTweet(userId int64, tweetId int64) error {
	// TODO
	return debug.ErrNotImplemented
}

func (s *tweetManageSrvA) StickTweet(userId int64, tweetId int64) error {
	// TODO
	return debug.ErrNotImplemented
}

func (s *tweetManageSrvA) VisibleTweet(userId int64, visibility cs.TweetVisibleType) error {
	// TODO
	return debug.ErrNotImplemented
}

func (s *tweetManageSrvA) CreateReaction(userId int64, tweetId int64) error {
	// TODO
	return debug.ErrNotImplemented
}

func (s *tweetManageSrvA) DeleteReaction(userId int64, reactionId int64) error {
	// TODO
	return debug.ErrNotImplemented
}

func (s *tweetManageSrvA) CreateFavorite(userId int64, tweetId int64) error {
	// TODO
	return debug.ErrNotImplemented
}

func (s *tweetManageSrvA) DeleteFavorite(userId int64, favoriteId int64) error {
	// TODO
	return debug.ErrNotImplemented
}

func (s *tweetHelpSrvA) RevampTweets(tweets cs.TweetList) (cs.TweetList, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}

func (s *tweetHelpSrvA) MergeTweets(tweets cs.TweetInfo) (cs.TweetList, error) {
	// TODO
	return nil, debug.ErrNotImplemented
}
