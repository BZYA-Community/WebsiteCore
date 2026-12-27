package content_test

import (
	"errors"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type memoryStore struct {
	post         *ms.Post
	comment      *ms.Comment
	reply        *ms.CommentReply
	contents     []*ms.PostContent
	users        []*ms.User
	follows      map[int64]bool
	err          error
	reviewTask   *ms.ReviewTask
	reviewErr    error
	reviewTarget int64
}

func (s *memoryStore) IsMyFollow(_ int64, _ ...int64) (map[int64]bool, error) {
	return s.follows, s.err
}
func (s *memoryStore) CurrentFollows(_ int64, _ []int64) (map[int64]bool, error) {
	return s.follows, s.err
}
func (s *memoryStore) AssignedPostIDs(viewer *ms.User, ids []int64) (map[int64]bool, error) {
	s.reviewTarget = ids[0]
	if s.reviewTask != nil && s.reviewTask.AssigneeID == viewer.ID {
		return map[int64]bool{s.reviewTarget: true}, s.reviewErr
	}
	return nil, s.reviewErr
}
func (s *memoryStore) GetPostsByIDs([]int64) ([]*ms.Post, error) {
	return []*ms.Post{s.post}, s.err
}
func (s *memoryStore) GetCommentsByIDs([]int64) ([]*ms.Comment, error) {
	return []*ms.Comment{s.comment}, s.err
}
func (s *memoryStore) GetRepliesByIDs([]int64) ([]*ms.CommentReply, error) {
	return []*ms.CommentReply{s.reply}, s.err
}
func (s *memoryStore) GetPostByID(_ int64) (*ms.Post, error) { return s.post, s.err }
func (s *memoryStore) GetPostContentsByIDs(_ []int64) ([]*ms.PostContent, error) {
	return s.contents, s.err
}
func (s *memoryStore) GetUsersByIDs(_ []int64) ([]*ms.User, error) { return s.users, s.err }
func (s *memoryStore) GetUserByUsername(name string) (*ms.User, error) {
	for _, user := range s.users {
		if user.Username == name {
			return user, s.err
		}
	}
	return nil, errors.New("missing user")
}
func user(id int64, permissions ...string) *ms.User {
	return &ms.User{Model: &ms.Model{ID: id}, Status: ms.UserStatusNormal, Permissions: append([]string{"post.view"}, permissions...)}
}

func TestReadPolicyAcrossRepresentations(t *testing.T) {
	store := &memoryStore{follows: map[int64]bool{10: true}, reviewTask: &ms.ReviewTask{AssigneeID: 20}}
	views := content.New(store)
	for _, tc := range []struct {
		name       string
		viewer     *ms.User
		visibility ms.PostVisibleT
		audit      ms.PostAuditT
		want       bool
	}{
		{"public guest", nil, ms.PostVisitPublic, ms.PostAuditApproved, true},
		{"pending guest", nil, ms.PostVisitPublic, ms.PostAuditPending, false},
		{"pending author", user(10), ms.PostVisitPrivate, ms.PostAuditPending, true},
		{"legacy admin", &ms.User{Model: &ms.Model{ID: 20}, Status: ms.UserStatusNormal, IsAdmin: true, Permissions: []string{"post.view"}}, ms.PostVisitPrivate, ms.PostAuditPending, false},
		{"legacy auditor", &ms.User{Model: &ms.Model{ID: 20}, Status: ms.UserStatusNormal, Roles: "auditor", Permissions: []string{"post.view"}}, ms.PostVisitPrivate, ms.PostAuditPending, false},
		{"assigned reviewer", user(20, "content.review"), ms.PostVisitPrivate, ms.PostAuditPending, true},
		{"unassigned reviewer", user(30, "content.review"), ms.PostVisitPrivate, ms.PostAuditPending, false},
		{"global review reader", user(20, "audit.view_all"), ms.PostVisitPrivate, ms.PostAuditPending, true},
		{"private access does not grant review", user(20, "content.view_private"), ms.PostVisitPrivate, ms.PostAuditPending, false},
		{"review does not grant private access", user(20, "content.review"), ms.PostVisitPrivate, ms.PostAuditApproved, false},
		{"private reader", user(20, "content.view_private"), ms.PostVisitPrivate, ms.PostAuditApproved, true},
		{"owner view revoked", &ms.User{Model: &ms.Model{ID: 10}, Status: ms.UserStatusNormal}, ms.PostVisitPrivate, ms.PostAuditApproved, false},
		{"following guest", nil, ms.PostVisitFollowing, ms.PostAuditApproved, false},
		{"following user", user(20), ms.PostVisitFollowing, ms.PostAuditApproved, true},
		{"legacy friend", user(20), ms.PostVisitFriend, ms.PostAuditApproved, false},
		{"unknown", user(20), 99, ms.PostAuditApproved, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			post := &ms.Post{Model: &ms.Model{ID: 1}, UserID: 10, Visibility: tc.visibility, AuditStatus: tc.audit}
			for _, value := range []any{post, post.Format()} {
				store.reviewTarget = 0
				if got := views.CanViewTweet(tc.viewer, value); got != tc.want {
					t.Fatalf("CanViewTweet(%T) = %v, want %v", value, got, tc.want)
				}
				if tc.audit != ms.PostAuditApproved && tc.viewer.HasPermission("content.review") && store.reviewTarget != post.ID {
					t.Fatal("review lookup did not use the post target")
				}
			}
		})
	}
	for _, post := range []any{nil, (*ms.Post)(nil), (*ms.PostFormated)(nil), "invalid"} {
		if views.CanViewTweet(user(10), post) {
			t.Fatalf("invalid post %T accepted", post)
		}
	}
	post := &ms.Post{Model: &ms.Model{ID: 1}, UserID: 10, AuditStatus: ms.PostAuditPending}
	store.reviewTask = nil
	if views.CanViewTweet(user(20, "content.review"), post) {
		t.Fatal("missing assignment accepted")
	}
	store.reviewTask, store.reviewErr = &ms.ReviewTask{AssigneeID: 20}, errors.New("review unavailable")
	if views.CanViewTweet(user(20, "content.review"), post) {
		t.Fatal("failed assignment lookup accepted")
	}
}

func TestInteractionPolicyUsesViewAndAuditRules(t *testing.T) {
	store := &memoryStore{follows: map[int64]bool{10: true}}
	views := content.New(store)
	publicApproved := &ms.Post{Model: &ms.Model{ID: 1}, UserID: 10, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved}
	pending := &ms.Post{Model: &ms.Model{ID: 2}, UserID: 10, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditPending}
	privateApproved := &ms.Post{Model: &ms.Model{ID: 3}, UserID: 10, Visibility: ms.PostVisitPrivate, AuditStatus: ms.PostAuditApproved}
	following := &ms.Post{Model: &ms.Model{ID: 4}, UserID: 10, Visibility: ms.PostVisitFollowing, AuditStatus: ms.PostAuditApproved}
	for _, tc := range []struct {
		name            string
		viewer          *ms.User
		post            *ms.Post
		requireApproved bool
		want            bool
	}{
		{"guest", nil, publicApproved, false, false},
		{"interaction grant", user(20), publicApproved, false, false},
		{"view grant required", &ms.User{Model: &ms.Model{ID: 20}, Status: ms.UserStatusNormal, Permissions: []string{"community.interact"}}, publicApproved, false, false},
		{"public approved", user(20, "community.interact"), publicApproved, false, true},
		{"pending requires approval on create", user(10, "community.interact"), pending, true, false},
		{"author pending can delete", user(10, "community.interact"), pending, false, true},
		{"author private", user(10, "community.interact"), privateApproved, true, true},
		{"private reader denied", user(20, "community.interact", "content.view_private"), privateApproved, false, false},
		{"following viewer", user(20, "community.interact"), following, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, value := range []any{tc.post, tc.post.Format()} {
				if got := views.CanInteractWithPost(tc.viewer, value, tc.requireApproved); got != tc.want {
					t.Fatalf("CanInteractWithPost(%T) = %v, want %v", value, got, tc.want)
				}
			}
		})
	}
	store.follows = nil
	if views.CanInteractWithPost(user(20, "community.interact"), following, false) {
		t.Fatal("non-following viewer accepted")
	}
	for _, value := range []any{nil, (*ms.Post)(nil), (*ms.PostFormated)(nil), "invalid"} {
		if views.CanInteractWithPost(user(10, "community.interact"), value, false) {
			t.Fatalf("invalid post %T accepted", value)
		}
	}
}

func TestReadAssemblesContentAndIsolatesDeletedAuthors(t *testing.T) {
	store := &memoryStore{
		post:     &ms.Post{Model: &ms.Model{ID: 5}, UserID: 10, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
		contents: []*ms.PostContent{{Model: &ms.Model{ID: 8}, PostID: 5, Content: "hello", Type: ms.ContentTypeText}},
		follows:  map[int64]bool{10: true},
	}
	views := content.New(store)
	first, err := views.GetTweetBy(5)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Contents) != 1 || first.Contents[0].Content != "hello" || first.User.ID != ms.GhostUserFormated.ID {
		t.Fatalf("view = %+v", first)
	}
	if err = views.PrepareTweet(user(20), first); err != nil {
		t.Fatal(err)
	}
	second, err := views.GetTweetBy(5)
	if err != nil {
		t.Fatal(err)
	}
	if !first.User.IsFollowing || second.User.IsFollowing || ms.GhostUserFormated.IsFollowing {
		t.Fatal("viewer state leaked across responses")
	}
	store.users = []*ms.User{{Model: &ms.Model{ID: 10}, Username: "author", Nickname: "Author"}}
	third, err := views.GetTweetBy(5)
	if err != nil || third.User.Username != "author" {
		t.Fatalf("author view = %+v, %v", third, err)
	}
}

func TestEnrichmentReturnsStoreFailuresAndAllowsGuests(t *testing.T) {
	failure := errors.New("store unavailable")
	views := content.New(&memoryStore{err: failure})
	if _, err := views.GetTweetBy(5); !errors.Is(err, failure) {
		t.Fatalf("read error = %v", err)
	}
	whisper := &ms.MessageFormated{
		Type: ms.MsgTypeWhisper, SenderUserID: 20, ReceiverUserID: 10,
		SenderUser: &ms.UserFormated{ID: 20}, ReceiverUser: &ms.UserFormated{ID: 10, IsFollowing: true},
	}
	people := []*ms.MessageFormated{whisper}
	if err := views.PrepareMessages(user(20), people); !errors.Is(err, failure) {
		t.Fatalf("enrichment error = %v", err)
	}
	if whisper.SenderUser == nil || whisper.SenderUser.ID != 0 || whisper.ReceiverUser == nil ||
		whisper.ReceiverUser.ID != 0 || whisper.ReceiverUser.IsFollowing {
		t.Fatal("failed lookup did not replace stale whisper participants with placeholders")
	}
	if err := views.PrepareMessages(nil, people); err != nil {
		t.Fatalf("guest enrichment = %v", err)
	}
}

func TestProfileRelationUsesAuthenticatedIdentity(t *testing.T) {
	self := &ms.User{Model: &ms.Model{ID: 10}, Username: "me", Status: ms.UserStatusNormal}
	closed := &ms.User{Model: &ms.Model{ID: 11}, Username: "closed", Status: ms.UserStatusClosed}
	views := content.New(&memoryStore{users: []*ms.User{self, closed}})
	for _, tc := range []struct {
		viewer *ms.User
		name   string
		want   cs.RelationTyp
	}{
		{self, "me", cs.RelationSelf},
		{nil, "me", cs.RelationGuest},
		{&ms.User{Model: &ms.Model{ID: 20}, Status: ms.UserStatusNormal, Username: "admin", IsAdmin: true}, "me", cs.RelationGuest},
		{user(20, "content.view_private"), "me", cs.RelationAdmin},
		{user(20), "me", cs.RelationGuest},
	} {
		got, err := views.RelationTypFrom(tc.viewer, tc.name)
		if err != nil || got.UserId != 10 || got.RelTyp != tc.want {
			t.Fatalf("relation = %+v, %v", got, err)
		}
	}
	if _, err := views.RelationTypFrom(nil, "deleted"); err == nil {
		t.Fatal("missing profile accepted")
	}
	if _, err := views.RelationTypFrom(user(20, "content.view_private"), "closed"); err == nil {
		t.Fatal("closed profile accepted")
	}
}
