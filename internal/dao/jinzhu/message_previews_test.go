package jinzhu

import (
	"fmt"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"gorm.io/gorm"
)

func TestMessagePreviewQueries(t *testing.T) {
	conn, db := newReviewTestDatabase(t)
	execReviewTestSQL(t, conn, `
		INSERT INTO p_user (id, username, status) SELECT n, 'user_' || n, 1 FROM generate_series(1,21) n;
		INSERT INTO p_following (user_id, follow_id) SELECT 21, n FROM generate_series(1,20) n;
		INSERT INTO p_post (id, user_id, visibility, audit_status) SELECT n, n, 60, 1 FROM generate_series(1,20) n;
		INSERT INTO p_post_content (post_id, user_id, content) SELECT n, n, 'body ' || n FROM generate_series(1,20) n;
		INSERT INTO p_message (sender_user_id, receiver_user_id, type, post_id)
			SELECT 1, 21, 1, 1 FROM generate_series(1,20);`)

	var queries int
	trace := queryTrace{Interface: db.Logger, trace: func(string, int64) { queries++ }}
	db = db.Session(&gorm.Session{Logger: trace})
	store := &dataSrv{
		MessageService:      newMessageService(db),
		TweetService:        newTweetService(db),
		CommentService:      newCommentService(db),
		UserManageService:   newUserManageService(db, nil),
		UserRelationService: newUserRelationService(db),
		ReviewService:       newReviewService(db, nil),
	}
	viewer := &ms.User{Model: &ms.Model{ID: 21}, Status: ms.UserStatusNormal, Permissions: []string{authz.PostView}}
	views := content.New(store)
	read := func(limit int) ([]*ms.MessageFormated, int) {
		t.Helper()
		queries = 0
		rows, _, err := store.GetMessages(viewer.ID, cs.StyleMsgSystem, limit, 0)
		requireReviewTest(t, err)
		requireReviewTest(t, views.PrepareMessages(viewer, rows))
		if len(rows) != limit {
			t.Fatalf("got %d messages, want %d", len(rows), limit)
		}
		return rows, queries
	}

	check := func(withReplies bool) {
		t.Helper()
		_, single := read(1)
		page, batch := read(20)
		t.Logf("replies=%v: one notification used %d statements, twenty used %d", withReplies, single, batch)
		if batch > single || batch > 9 {
			t.Errorf("page took %d queries, want at most %d", batch, min(single, 9))
		}
		for i, msg := range page {
			id := int64(1)
			if withReplies {
				id = int64(20 - i)
			}
			if msg.SenderUser.ID != id || !msg.SenderUser.IsFollowing || msg.Post == nil || msg.Post.User.ID != id ||
				len(msg.Post.Contents) != 1 || msg.Post.Contents[0].Content != fmt.Sprintf("body %d", id) {
				t.Fatalf("unexpected preview at index %d: %+v", i, msg)
			}
			if withReplies && (msg.Comment == nil || msg.Comment.ID != id || msg.Reply == nil || msg.Reply.Content != fmt.Sprintf("reply %d", id)) {
				t.Fatalf("unexpected discussion at index %d: %+v", i, msg)
			}
		}
	}
	check(false)
	execReviewTestSQL(t, conn, `
		INSERT INTO p_comment (id, post_id, user_id, audit_status) SELECT n, n, n, 1 FROM generate_series(1,20) n;
		INSERT INTO p_comment_reply (id, comment_id, user_id, audit_status, content)
			SELECT n, n, n, 1, 'reply ' || n FROM generate_series(1,20) n;
		INSERT INTO p_message (sender_user_id, receiver_user_id, type, post_id, comment_id, reply_id)
			SELECT n, 21, 3, n, n, n FROM generate_series(1,20) n;`)
	check(true)

	execReviewTestSQL(t, conn, `
		UPDATE p_user SET status=2 WHERE id=20;
		DELETE FROM p_following WHERE user_id=21 AND follow_id=19;
		UPDATE p_comment SET is_del=1 WHERE id=18;
		UPDATE p_comment_reply SET audit_status=0 WHERE id=17;`)
	page, _ := read(20)
	if page[0].Post != nil || page[1].Post != nil || page[2].Post == nil || page[2].Comment != nil || page[2].Reply != nil ||
		page[3].Comment == nil || page[3].Reply != nil || page[4].Reply == nil {
		t.Fatal("page did not reflect current account, follow, deletion and moderation state")
	}

	// The discussion view applies the same moderation rules in SQL.
	for _, tc := range []struct {
		id      int64
		auditor bool
		want    int
	}{{viewer.ID, false, 0}, {17, false, 1}, {viewer.ID, true, 1}} {
		replies, err := store.GetCommentRepliesByID([]int64{17}, tc.id, tc.auditor)
		requireReviewTest(t, err)
		if len(replies) != tc.want {
			t.Fatalf("reader %d (auditor=%v) saw %d replies, want %d", tc.id, tc.auditor, len(replies), tc.want)
		}
	}

	// Missing or out-of-scope tasks must not hide other assigned posts.
	execReviewTestSQL(t, conn, `
		INSERT INTO p_user_identity_group (user_id,group_id)
			SELECT 21,id FROM p_identity_group WHERE key='reviewer';
		UPDATE p_post SET audit_status=0;
		INSERT INTO p_review_task (kind, target_id, author_id, assignee_id)
			SELECT 'post',n,n,CASE WHEN n=19 THEN 1 ELSE 21 END FROM generate_series(2,20) n;`)
	viewer.Permissions = append(viewer.Permissions, authz.ContentReview)
	_, single := read(1)
	page, batch := read(20)
	t.Logf("reviewer: one notification used %d statements, twenty used %d", single, batch)
	if batch > single || page[0].Post == nil || page[1].Post != nil || page[2].Post == nil || page[19].Post != nil {
		t.Fatalf("incorrect assignment filtering or query count: %d queries for one, %d for twenty", single, batch)
	}
}
