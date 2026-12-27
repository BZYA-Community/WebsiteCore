package content

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// PrepareMessages enriches one recipient's page in place. Only the IDs on
// notification rows are authoritative. Rebuild previews on every read.
// A lookup error reports incomplete enrichment. The page is still safe to
// serve with placeholders, but should not be cached.
func (s *Views) PrepareMessages(viewer *ms.User, messages []*ms.MessageFormated) error {
	for _, msg := range messages {
		msg.Post, msg.Comment, msg.Reply = nil, nil, nil
	}
	if !activeProfileUser(viewer) || len(messages) == 0 {
		return nil
	}

	people := make(map[int64]bool)
	byPost := make(map[int64][]*ms.MessageFormated)
	for _, msg := range messages {
		if msg.SenderUserID > 0 {
			people[msg.SenderUserID] = true
		}
		switch msg.Type {
		case ms.MsgTypeWhisper:
			if msg.ReceiverUserID > 0 && msg.ReceiverUserID != viewer.ID {
				people[msg.ReceiverUserID] = true
			}
		case ms.MsgTypePost, ms.MsgtypeComment, ms.MsgTypeReply, ms.MsgTypeSystem:
			if msg.PostID > 0 {
				byPost[msg.PostID] = append(byPost[msg.PostID], msg)
			}
		}
	}

	posts := s.messagePosts(viewer, byPost)
	for _, post := range posts {
		people[post.UserID] = true
	}
	users, follows, lookupErr := s.messageUsers(viewer.ID, people)
	for _, msg := range messages {
		msg.SenderUser = messageParticipant(users[msg.SenderUserID])
		if msg.Type == ms.MsgTypeWhisper && msg.ReceiverUserID != viewer.ID {
			msg.ReceiverUser = messageParticipant(users[msg.ReceiverUserID])
		}
	}

	for id, post := range posts {
		if post.rule == requireFollow && !follows[post.UserID] {
			delete(posts, id)
		}
	}
	for id, preview := range s.messagePreviews(posts, users) {
		for _, msg := range byPost[id] {
			msg.Post = preview
		}
	}
	s.prepareDiscussion(viewer, messages)
	return lookupErr
}

func messageParticipant(user *ms.UserFormated) *ms.UserFormated {
	if user == nil {
		return &ms.UserFormated{}
	}
	return user
}

func (s *Views) messageUsers(viewerID int64, people map[int64]bool) (map[int64]*ms.UserFormated, map[int64]bool, error) {
	if len(people) == 0 {
		return nil, nil, nil
	}
	ids := slices.Collect(maps.Keys(people))
	// IsMyFollow is a cached display hint. Access requires current rows.
	follows, followErr := s.store.CurrentFollows(viewerID, ids)
	if followErr != nil {
		// Discard even partial results before checking follower-only posts.
		follows = nil
		followErr = fmt.Errorf("message follows: %w", followErr)
	}
	rows, err := s.store.GetUsersByIDs(ids)
	if err != nil {
		return nil, follows, errors.Join(followErr, fmt.Errorf("message participants: %w", err))
	}
	users := make(map[int64]*ms.UserFormated, len(rows))
	for _, user := range rows {
		if user != nil && user.Model != nil && user.IsDel == 0 {
			users[user.ID] = user.Format()
			users[user.ID].IsFollowing = follows[user.ID]
		}
	}
	return users, follows, followErr
}

type messagePost struct {
	*ms.Post
	rule postReadRule
}

// Missing targets or a failed preview lookup leave the message itself intact.
func (s *Views) messagePosts(viewer *ms.User, ids map[int64][]*ms.MessageFormated) map[int64]messagePost {
	if len(ids) == 0 || !viewer.HasPermission(authz.PostView) {
		return nil
	}
	rows, err := s.store.GetPostsByIDs(slices.Collect(maps.Keys(ids)))
	if err != nil {
		return nil
	}
	posts := make(map[int64]messagePost, len(rows))
	var reviewIDs []int64
	for _, p := range rows {
		if p == nil || p.Model == nil || p.IsDel != 0 || len(ids[p.ID]) == 0 {
			continue
		}
		access, _ := postAccessInfo(p)
		rule := access.readRule(viewer)
		switch rule {
		case denyPost:
			continue
		case requireAssignment:
			reviewIDs = append(reviewIDs, p.ID)
		}
		posts[p.ID] = messagePost{p, rule}
	}
	if len(reviewIDs) != 0 {
		assigned, err := s.store.AssignedPostIDs(viewer, reviewIDs)
		for _, id := range reviewIDs {
			if err != nil || !assigned[id] {
				delete(posts, id)
			}
		}
	}
	return posts
}

func (s *Views) messagePreviews(posts map[int64]messagePost, users map[int64]*ms.UserFormated) map[int64]*ms.PostFormated {
	if len(posts) == 0 {
		return nil
	}
	rows, err := s.store.GetPostContentsByIDs(slices.Collect(maps.Keys(posts)))
	if err != nil {
		return nil
	}
	contents := make(map[int64][]*ms.PostContent, len(posts))
	for _, row := range rows {
		contents[row.PostID] = append(contents[row.PostID], row)
	}
	previews := make(map[int64]*ms.PostFormated, len(posts))
	for id, post := range posts {
		previews[id] = formatPost(post.Post, users[post.UserID], contents[id])
	}
	return previews
}

func (s *Views) prepareDiscussion(viewer *ms.User, messages []*ms.MessageFormated) {
	byComment := make(map[int64][]*ms.MessageFormated)
	for _, msg := range messages {
		if msg.Post != nil && msg.CommentID > 0 {
			byComment[msg.CommentID] = append(byComment[msg.CommentID], msg)
		}
	}
	if len(byComment) == 0 {
		return
	}
	comments, err := s.store.GetCommentsByIDs(slices.Collect(maps.Keys(byComment)))
	if err != nil {
		return
	}
	byReply := make(map[int64][]*ms.MessageFormated)
	for _, c := range comments {
		if c == nil || !visibleDiscussionItem(viewer, c.Model, c.UserID, c.AuditStatus) {
			continue
		}
		for _, msg := range byComment[c.ID] {
			if c.PostID != msg.Post.ID {
				continue
			}
			msg.Comment = c.Format()
			if msg.ReplyID > 0 {
				byReply[msg.ReplyID] = append(byReply[msg.ReplyID], msg)
			}
		}
	}
	if len(byReply) == 0 {
		return
	}
	replies, err := s.store.GetRepliesByIDs(slices.Collect(maps.Keys(byReply)))
	if err != nil {
		return
	}
	for _, r := range replies {
		if r == nil || !visibleDiscussionItem(viewer, r.Model, r.UserID, r.AuditStatus) {
			continue
		}
		for _, msg := range byReply[r.ID] {
			if r.CommentID == msg.Comment.ID {
				msg.Reply = r.Format()
			}
		}
	}
}

func visibleDiscussionItem(viewer *ms.User, row *ms.Model, authorID int64, status ms.PostAuditT) bool {
	return row != nil && row.IsDel == 0 &&
		(status == ms.PostAuditApproved || viewer.ID == authorID || viewer.HasPermission(authz.AuditViewAll))
}
