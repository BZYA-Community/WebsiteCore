package content_test

import (
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

func TestMessageCommentAndReplyVisibility(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		change                 func(*memoryStore, *ms.User)
		wantComment, wantReply bool
	}{
		{"other post", func(d *memoryStore, _ *ms.User) { d.comment.PostID++ }, false, false},
		{"missing comment", func(d *memoryStore, _ *ms.User) { d.comment = nil }, false, false},
		{"deleted comment", func(d *memoryStore, _ *ms.User) { d.comment.IsDel = 1 }, false, false},
		{"pending comment", func(d *memoryStore, _ *ms.User) { d.comment.AuditStatus = ms.PostAuditPending }, false, false},
		{"rejected comment", func(d *memoryStore, _ *ms.User) { d.comment.AuditStatus = ms.PostAuditRejected }, false, false},
		{"other comment", func(d *memoryStore, _ *ms.User) { d.reply.CommentID++ }, true, false},
		{"deleted reply", func(d *memoryStore, _ *ms.User) { d.reply.IsDel = 1 }, true, false},
		{"pending reply", func(d *memoryStore, _ *ms.User) { d.reply.AuditStatus = ms.PostAuditPending }, true, false},
		{"rejected reply", func(d *memoryStore, _ *ms.User) { d.reply.AuditStatus = ms.PostAuditRejected }, true, false},
		{"comment author", func(d *memoryStore, viewer *ms.User) {
			d.comment.UserID, d.comment.AuditStatus = viewer.ID, ms.PostAuditPending
			d.reply.AuditStatus = ms.PostAuditPending
		}, true, false},
		{"reply author", func(d *memoryStore, viewer *ms.User) {
			d.reply.UserID, d.reply.AuditStatus = viewer.ID, ms.PostAuditPending
		}, true, true},
		{"auditor", func(d *memoryStore, viewer *ms.User) {
			viewer.Permissions = append(viewer.Permissions, authz.AuditViewAll)
			d.comment.AuditStatus, d.reply.AuditStatus = ms.PostAuditPending, ms.PostAuditRejected
		}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &memoryStore{
				post:    &ms.Post{Model: &ms.Model{ID: 10}, UserID: 1, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
				comment: &ms.Comment{Model: &ms.Model{ID: 11}, PostID: 10, UserID: 2, AuditStatus: ms.PostAuditApproved},
				reply:   &ms.CommentReply{Model: &ms.Model{ID: 12}, CommentID: 11, UserID: 3, AuditStatus: ms.PostAuditApproved},
			}
			viewer := user(20)
			tc.change(d, viewer)
			msg := &ms.MessageFormated{Type: ms.MsgTypeReply, PostID: 10, CommentID: 11, ReplyID: 12}
			if err := content.New(d).PrepareMessages(viewer, []*ms.MessageFormated{msg}); err != nil {
				t.Fatal(err)
			}
			if msg.Post == nil || (msg.Comment != nil) != tc.wantComment || (msg.Reply != nil) != tc.wantReply {
				t.Fatalf("visible post/comment/reply = %v/%v/%v, want true/%v/%v", msg.Post != nil, msg.Comment != nil, msg.Reply != nil, tc.wantComment, tc.wantReply)
			}
		})
	}
}

func TestMessageParticipantsAndPreviewIsolation(t *testing.T) {
	viewer := user(20)
	author := user(1)
	other := user(2)
	store := &memoryStore{
		post:    &ms.Post{Model: &ms.Model{ID: 10}, UserID: author.ID, Visibility: ms.PostVisitFollowing, AuditStatus: ms.PostAuditApproved},
		users:   []*ms.User{viewer, author, other},
		follows: map[int64]bool{author.ID: true, other.ID: true},
	}
	views := content.New(store)
	rows := []*ms.MessageFormated{
		{Type: ms.MsgTypePost, SenderUserID: author.ID, ReceiverUserID: viewer.ID, PostID: 10},
		{Type: ms.MsgTypeWhisper, SenderUserID: viewer.ID, ReceiverUserID: other.ID, PostID: 10},
		{Type: ms.MsgTypeWhisper, SenderUserID: other.ID, ReceiverUserID: viewer.ID, PostID: 10},
		{Type: 5, SenderUserID: other.ID, ReceiverUserID: viewer.ID, PostID: 10},
	}
	if err := views.PrepareMessages(viewer, rows); err != nil {
		t.Fatal(err)
	}
	if rows[0].Post == nil || rows[0].SenderUser.ID != author.ID || !rows[0].SenderUser.IsFollowing ||
		rows[1].ReceiverUser.ID != other.ID || !rows[1].ReceiverUser.IsFollowing || rows[2].ReceiverUser != nil {
		t.Fatal("incorrect notification or whisper participants")
	}
	for _, row := range rows[1:] {
		if row.Post != nil {
			t.Fatal("a whisper or contact request inherited another notification's preview")
		}
	}
	delete(store.follows, author.ID)
	if err := views.PrepareMessages(viewer, rows); err != nil {
		t.Fatal(err)
	}
	if rows[0].Post != nil || rows[0].SenderUser.IsFollowing {
		t.Fatal("reused rows retained a preview or follow status after unfollowing")
	}
}
