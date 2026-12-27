// Package content assembles content views and applies the shared read policy.
// It accepts persistence at its seam and does not initialize backing services.
package content

import (
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/pkg/types"
)

// Store is the subset of persistence needed to enrich content for a viewer.
// Production uses the cached GORM adapter; tests use an in-memory adapter.
type Store interface {
	IsMyFollow(userID int64, ids ...int64) (map[int64]bool, error)
	CurrentFollows(userID int64, ids []int64) (map[int64]bool, error)
	AssignedPostIDs(viewer *ms.User, ids []int64) (map[int64]bool, error)
	GetPostsByIDs(ids []int64) ([]*ms.Post, error)
	GetCommentsByIDs(ids []int64) ([]*ms.Comment, error)
	GetRepliesByIDs(ids []int64) ([]*ms.CommentReply, error)
	GetPostByID(id int64) (*ms.Post, error)
	GetPostContentsByIDs(ids []int64) ([]*ms.PostContent, error)
	GetUsersByIDs(ids []int64) ([]*ms.User, error)
	GetUserByUsername(username string) (*ms.User, error)
}

// Views hides bulk enrichment, deleted authors, and the shared read policy.
// Prepare methods retain the existing in-place enrichment contract.
type Views struct{ store Store }

func New(store Store) *Views { return &Views{store: store} }

func (s *Views) PrepareUser(userId int64, user *ms.UserFormated) error {
	// guest用户的userId<0
	if userId < 0 {
		return nil
	}
	followMap, err := s.store.IsMyFollow(userId, user.ID)
	if err != nil {
		return err
	}
	user.IsFollowing = followMap[user.ID]
	return nil
}

func (s *Views) PrepareTweet(user *ms.User, tweet *ms.PostFormated) error {
	// guest用户
	if user == nil {
		return nil
	}
	// 转换一下可见性的值
	tweet.Visibility = ms.PostVisibleT(tweet.Visibility.ToOutValue())
	followMap, err := s.store.IsMyFollow(user.ID, tweet.UserID)
	if err != nil {
		return err
	}
	tweet.User.IsFollowing = followMap[tweet.UserID]
	return nil
}

// postAccess is the minimal raw state needed by post authorization policies.
type postAccess struct {
	userID  int64
	postID  int64
	visible ms.PostVisibleT
	audit   ms.PostAuditT
}

// postAccessInfo accepts both post representations used across HTTP and
// application boundaries.
func postAccessInfo(post any) (postAccess, bool) {
	switch p := post.(type) {
	case *ms.Post:
		if p != nil {
			access := postAccess{userID: p.UserID, visible: p.Visibility, audit: p.AuditStatus}
			if p.Model != nil {
				access.postID = p.ID
			}
			return access, true
		}
	case *ms.PostFormated:
		if p != nil {
			return postAccess{userID: p.UserID, postID: p.ID, visible: p.Visibility, audit: p.AuditStatus}, true
		}
	}
	return postAccess{}, false
}

// CanViewTweet 统一校验用户对帖子的读权限(与TweetDetail的可见性判定保持同口径):
// Ownership, moderation and private-content access are independent of identity names.
// post 同时兼容 *ms.Post 与 *ms.PostFormated
func (s *Views) CanViewTweet(user *ms.User, post any) bool {
	access, ok := postAccessInfo(post)
	if !ok {
		return false
	}
	return s.canViewPost(user, access)
}

type postReadRule uint8

const (
	denyPost postReadRule = iota
	allowPost
	requireAssignment
	requireFollow
)

// Both detail and page reads use this policy. Only the way they resolve
// follow relationships and review assignments differs.
func (p postAccess) readRule(user *ms.User) postReadRule {
	switch {
	case user != nil && !user.HasPermission(authz.PostView):
		return denyPost
	case user != nil && user.ID == p.userID:
		return allowPost
	case p.audit != ms.PostAuditApproved:
		if user.HasPermission(authz.AuditViewAll) {
			return allowPost
		}
		if user.HasPermission(authz.ContentReview) {
			return requireAssignment
		}
		return denyPost
	case p.visible == ms.PostVisitPublic || user.HasPermission(authz.ContentViewPrivate):
		return allowPost
	case p.visible == ms.PostVisitFollowing && user != nil:
		return requireFollow
	default:
		return denyPost
	}
}

func (s *Views) canViewPost(user *ms.User, access postAccess) bool {
	switch access.readRule(user) {
	case allowPost:
		return true
	case requireAssignment:
		if s.store == nil {
			return false
		}
		assigned, err := s.store.AssignedPostIDs(user, []int64{access.postID})
		return err == nil && assigned[access.postID]
	case requireFollow:
		follows, err := s.store.CurrentFollows(user.ID, []int64{access.userID})
		return err == nil && follows[access.userID]
	default:
		return false
	}
}

// CanInteractWithPost is the shared write policy for likes, collections and
// comment reactions. requireApproved additionally rejects pending/rejected
// posts (including the author) so interaction counts cannot leak them.
func (s *Views) CanInteractWithPost(user *ms.User, post any, requireApproved bool) bool {
	access, ok := postAccessInfo(post)
	if !ok || user == nil || !user.HasPermission("community.interact") || !s.canViewPost(user, access) {
		return false
	}
	if requireApproved && access.audit != ms.PostAuditApproved {
		return false
	}
	// Private posts remain author-only for writes; review/admin read access
	// does not extend to interactions.
	return access.visible != ms.PostVisitPrivate || access.userID == user.ID
}

func (s *Views) PrepareTweets(userId int64, tweets []*ms.PostFormated) error {
	userIdSet := make(map[int64]types.Empty, len(tweets))
	for _, tweet := range tweets {
		userIdSet[tweet.UserID] = types.Empty{}
		// 顺便转换一下可见性的值
		tweet.Visibility = ms.PostVisibleT(tweet.Visibility.ToOutValue())
	}
	// guest用户的userId<0
	if userId < 0 {
		return nil
	}
	userIds := make([]int64, 0, len(userIdSet))
	for id := range userIdSet {
		userIds = append(userIds, id)
	}
	followMap, err := s.store.IsMyFollow(userId, userIds...)
	if err != nil {
		return err
	}
	for _, tweet := range tweets {
		tweet.User.IsFollowing = followMap[tweet.UserID]
	}
	return nil
}

func (s *Views) GetTweetBy(id int64) (*ms.PostFormated, error) {
	post, err := s.store.GetPostByID(id)
	if err != nil {
		return nil, err
	}
	contents, err := s.store.GetPostContentsByIDs([]int64{post.ID})
	if err != nil {
		return nil, err
	}
	users, err := s.store.GetUsersByIDs([]int64{post.UserID})
	if err != nil {
		return nil, err
	}
	var author *ms.UserFormated
	for _, user := range users {
		if user.ID == post.UserID {
			author = user.Format()
		}
	}
	return formatPost(post, author, contents), nil
}

func formatPost(post *ms.Post, author *ms.UserFormated, contents []*ms.PostContent) *ms.PostFormated {
	formatted := post.Format()
	if author == nil {
		ghost := *ms.GhostUserFormated
		author = &ghost
	}
	formatted.User = author
	for _, content := range contents {
		if content.PostID == post.ID {
			formatted.Contents = append(formatted.Contents, content.Format())
		}
	}
	return formatted
}

func (s *Views) RelationTypFrom(me *ms.User, username string) (res *cs.VistUser, err error) {
	res = &cs.VistUser{
		RelTyp:   cs.RelationSelf,
		Username: username,
	}
	// visit by self
	if me != nil && me.Username == username && activeProfileUser(me) {
		res.UserId = me.ID
		return
	}
	he, xerr := s.store.GetUserByUsername(username)
	if xerr != nil || !activeProfileUser(he) {
		return nil, fmt.Errorf("get user failed with username: %s", username)
	}
	res.UserId = he.ID
	// visit by guest
	if me == nil {
		res.RelTyp = cs.RelationGuest
		return
	}
	// visit by admin/other(好友功能已移除 不存在好友关系)
	if me.HasPermission("content.view_private") {
		res.RelTyp = cs.RelationAdmin
	} else {
		res.RelTyp = cs.RelationGuest
	}
	return
}

func activeProfileUser(user *ms.User) bool {
	return user != nil && user.Model != nil && user.ID > 0 && user.IsDel == 0 && user.Status == ms.UserStatusNormal
}
