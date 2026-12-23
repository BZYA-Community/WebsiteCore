package searchindex_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/searchindex"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type memoryStore struct {
	posts       []*ms.Post
	unindexable []*ms.Post
	contents    []*ms.PostContent
	err         error
	mismatch    bool
}

func pagePosts(posts []*ms.Post, limit, offset int) ([]*ms.Post, int64) {
	total := len(posts)
	if offset >= total {
		return nil, int64(total)
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return posts[offset:end], int64(total)
}

func (s *memoryStore) ListSyncSearchTweets(limit, offset int) ([]*ms.Post, int64, error) {
	posts, total := pagePosts(s.posts, limit, offset)
	return posts, total, s.err
}

func (s *memoryStore) ListUnindexableSearchTweets(limit, offset int) ([]*ms.Post, int64, error) {
	posts, total := pagePosts(s.unindexable, limit, offset)
	return posts, total, s.err
}
func (s *memoryStore) MergePosts(posts []*ms.Post) ([]*ms.PostFormated, error) {
	if s.mismatch {
		return nil, nil
	}
	result := make([]*ms.PostFormated, 0, len(posts))
	for _, post := range posts {
		item := post.Format()
		for _, c := range s.contents {
			if c.PostID == post.ID {
				item.Contents = append(item.Contents, c.Format())
			}
		}
		result = append(result, item)
	}
	return result, s.err
}
func (s *memoryStore) GetPostContentsByIDs(ids []int64) ([]*ms.PostContent, error) {
	var result []*ms.PostContent
	for _, c := range s.contents {
		for _, id := range ids {
			if c.PostID == id {
				result = append(result, c)
			}
		}
	}
	return result, s.err
}

type memoryWriter struct {
	docs        []core.TsDocItem
	deleted     []string
	deleteCalls [][]string
	err         error
	afterWrite  func()
}

func (s *memoryWriter) AddDocuments(docs []core.TsDocItem, _ ...string) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	s.docs = append(s.docs, docs...)
	if s.afterWrite != nil {
		s.afterWrite()
	}
	return true, nil
}
func (s *memoryWriter) DeleteDocuments(ids []string) error {
	s.deleteCalls = append(s.deleteCalls, append([]string(nil), ids...))
	s.deleted = append(s.deleted, ids...)
	return s.err
}

type memoryLock struct {
	held bool
	err  error
}

func (l *memoryLock) SetPushToSearchJob(context.Context) error {
	if l.err != nil {
		return l.err
	}
	if l.held {
		return errors.New("already locked")
	}
	l.held = true
	return nil
}
func (l *memoryLock) DelPushToSearchJob(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.held = false
	return nil
}

func post(id int64) *ms.Post {
	return &ms.Post{Model: &ms.Model{ID: id}, UserID: 1, AuditStatus: ms.PostAuditApproved, Visibility: ms.PostVisitPublic}
}
func TestSingleAndFullSyncHaveIdenticalTextProjection(t *testing.T) {
	store := &memoryStore{posts: []*ms.Post{post(1)}, contents: []*ms.PostContent{
		{Model: &ms.Model{ID: 1}, PostID: 1, Content: "title", Type: ms.ContentTypeTitle},
		{Model: &ms.Model{ID: 2}, PostID: 1, Content: "image.jpg", Type: ms.ContentTypeImage},
		{Model: &ms.Model{ID: 3}, PostID: 1, Content: "body", Type: ms.ContentTypeText},
		{Model: &ms.Model{ID: 4}, PostID: 1, Content: "**markdown**", Type: ms.ContentTypeMarkdown},
	}}
	writer := &memoryWriter{}
	lock := &memoryLock{}
	index := searchindex.New(store, writer, lock)
	if err := index.Put(store.posts[0]); err != nil {
		t.Fatal(err)
	}
	if err := index.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(writer.docs) != 2 || !reflect.DeepEqual(writer.docs[0], writer.docs[1]) || writer.docs[0].Content != "title\nbody\n**markdown**\n" {
		t.Fatalf("documents = %+v", writer.docs)
	}
	if err := index.Delete(store.posts[0]); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(writer.deleted, []string{"1"}) || lock.held {
		t.Fatalf("delete = %v, held = %v", writer.deleted, lock.held)
	}
}

func TestSyncCoversEveryPageAndCanRunAgain(t *testing.T) {
	store := &memoryStore{}
	for i := int64(1); i <= 1001; i++ {
		store.posts = append(store.posts, post(i))
	}
	writer := &memoryWriter{}
	lock := &memoryLock{}
	index := searchindex.New(store, writer, lock)
	for run := 0; run < 2; run++ {
		if err := index.Sync(context.Background()); err != nil {
			t.Fatal(err)
		}
		if lock.held {
			t.Fatal("sync retained lock")
		}
	}
	if len(writer.docs) != 2002 || writer.docs[1000].Post.ID != 1001 || writer.docs[1001].Post.ID != 1 {
		t.Fatalf("sync missed a page: %d documents", len(writer.docs))
	}
}

func TestSyncReturnsFailuresAndReleasesAcquiredLock(t *testing.T) {
	failure := errors.New("unavailable")
	for _, tc := range []struct {
		name   string
		store  *memoryStore
		writer *memoryWriter
		lock   *memoryLock
	}{
		{"read", &memoryStore{err: failure}, &memoryWriter{}, &memoryLock{}},
		{"projection", &memoryStore{posts: []*ms.Post{post(1)}, mismatch: true}, &memoryWriter{}, &memoryLock{}},
		{"write", &memoryStore{posts: []*ms.Post{post(1)}}, &memoryWriter{err: failure}, &memoryLock{}},
		{"lock", &memoryStore{}, &memoryWriter{}, &memoryLock{err: failure}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := searchindex.New(tc.store, tc.writer, tc.lock)
			if err := index.Sync(context.Background()); err == nil {
				t.Fatal("failure swallowed")
			}
			if tc.lock.held {
				t.Fatal("failure retained lock")
			}
		})
	}
}

func TestPutRemovesUnindexablePostsInsteadOfWriting(t *testing.T) {
	for _, tc := range []struct {
		name       string
		audit      ms.PostAuditT
		visibility ms.PostVisibleT
	}{
		{"pending public", ms.PostAuditPending, ms.PostVisitPublic},
		{"rejected public", ms.PostAuditRejected, ms.PostVisitPublic},
		{"approved private", ms.PostAuditApproved, ms.PostVisitPrivate},
		{"approved friend", ms.PostAuditApproved, ms.PostVisitFriend},
		{"approved hidden", ms.PostAuditApproved, ms.PostVisibleT(40)},
		{"approved reserved", ms.PostAuditApproved, ms.PostVisibleT(70)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := post(42)
			item.AuditStatus = tc.audit
			item.Visibility = tc.visibility
			store := &memoryStore{contents: []*ms.PostContent{
				{Model: &ms.Model{ID: 1}, PostID: 42, Content: "UNREVIEWED PENDING BODY", Type: ms.ContentTypeText},
			}}
			writer := &memoryWriter{}
			index := searchindex.New(store, writer, nil)
			if err := index.Put(item); err != nil {
				t.Fatal(err)
			}
			if len(writer.docs) != 0 {
				t.Fatalf("unindexable post was written: %+v", writer.docs)
			}
			if !reflect.DeepEqual(writer.deleted, []string{"42"}) {
				t.Fatalf("stale document was not removed: %v", writer.deleted)
			}
		})
	}
}

func TestPutAllowsApprovedSearchablePostsAndIgnoresNil(t *testing.T) {
	for _, visibility := range []ms.PostVisibleT{ms.PostVisitFollowing, ms.PostVisitPublic} {
		item := post(7)
		item.Visibility = visibility
		store := &memoryStore{contents: []*ms.PostContent{
			{Model: &ms.Model{ID: 1}, PostID: 7, Content: "visible body", Type: ms.ContentTypeText},
		}}
		writer := &memoryWriter{}
		index := searchindex.New(store, writer, nil)
		if err := index.Put(item); err != nil {
			t.Fatal(err)
		}
		if len(writer.docs) != 1 || writer.docs[0].Post.ID != 7 || len(writer.deleted) != 0 {
			t.Fatalf("visibility %d: docs=%+v deleted=%v", visibility, writer.docs, writer.deleted)
		}
	}
	writer := &memoryWriter{}
	index := searchindex.New(&memoryStore{}, writer, nil)
	if err := index.Put(nil); err != nil || len(writer.docs) != 0 || len(writer.deleted) != 0 {
		t.Fatalf("nil put: err=%v docs=%v deleted=%v", err, writer.docs, writer.deleted)
	}
	if err := index.Delete(nil); err != nil || len(writer.deleted) != 0 || len(writer.deleteCalls) != 0 {
		t.Fatalf("nil delete: err=%v deleted=%v calls=%v", err, writer.deleted, writer.deleteCalls)
	}
}

func TestSearchAllowlistEnumeratesExactVisibilities(t *testing.T) {
	if got := searchindex.SearchableVisibilities(); !reflect.DeepEqual(got, []ms.PostVisibleT{ms.PostVisitFollowing, ms.PostVisitPublic}) {
		t.Fatalf("searchable visibilities = %v", got)
	}
	for _, tc := range []struct {
		name       string
		audit      ms.PostAuditT
		visibility ms.PostVisibleT
		want       bool
	}{
		{"approved public", ms.PostAuditApproved, ms.PostVisitPublic, true},
		{"approved following", ms.PostAuditApproved, ms.PostVisitFollowing, true},
		{"approved friend", ms.PostAuditApproved, ms.PostVisitFriend, false},
		{"approved private", ms.PostAuditApproved, ms.PostVisitPrivate, false},
		{"approved hidden", ms.PostAuditApproved, ms.PostVisibleT(40), false},
		{"approved reserved", ms.PostAuditApproved, ms.PostVisibleT(70), false},
		{"pending public", ms.PostAuditPending, ms.PostVisitPublic, false},
		{"rejected public", ms.PostAuditRejected, ms.PostVisitPublic, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			post := post(9)
			post.AuditStatus, post.Visibility = tc.audit, tc.visibility
			if got := searchindex.Indexable(post); got != tc.want {
				t.Fatalf("Indexable() = %v, want %v", got, tc.want)
			}
			if got := searchindex.SearchResultAllowed(post.Format()); got != tc.want {
				t.Fatalf("SearchResultAllowed() = %v, want %v", got, tc.want)
			}
		})
	}
	if searchindex.Indexable(nil) || searchindex.SearchResultAllowed(nil) {
		t.Fatal("nil post is searchable")
	}
}

func TestSyncDeletesUnindexablePosts(t *testing.T) {
	pending := post(2)
	pending.AuditStatus = ms.PostAuditPending
	private := post(3)
	private.Visibility = ms.PostVisitPrivate
	// Production's eligible query cannot return pending/private rows; stale
	// documents are discovered through the separate cleanup enumeration.
	store := &memoryStore{
		posts:       []*ms.Post{post(1)},
		unindexable: []*ms.Post{pending, private},
	}
	writer := &memoryWriter{}
	index := searchindex.New(store, writer, &memoryLock{})
	if err := index.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(writer.docs) != 1 || writer.docs[0].Post.ID != 1 {
		t.Fatalf("sync wrote unindexable posts: %+v", writer.docs)
	}
	if !reflect.DeepEqual(writer.deleted, []string{"2", "3"}) {
		t.Fatalf("sync did not delete unindexable posts: %v", writer.deleted)
	}
	if !reflect.DeepEqual(writer.deleteCalls, [][]string{{"2", "3"}}) {
		t.Fatalf("sync did not batch unindexable deletes: %v", writer.deleteCalls)
	}
}

func TestSyncDeletesUnindexablePostsAcrossPages(t *testing.T) {
	store := &memoryStore{posts: []*ms.Post{post(1)}}
	for i := int64(2); i <= 1002; i++ {
		item := post(i)
		item.AuditStatus = ms.PostAuditPending
		store.unindexable = append(store.unindexable, item)
	}
	writer := &memoryWriter{}
	index := searchindex.New(store, writer, &memoryLock{})
	if err := index.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(writer.deleted) != 1001 || writer.deleted[0] != "2" || writer.deleted[1000] != "1002" {
		t.Fatalf("cleanup missed a page: %d deletions", len(writer.deleted))
	}
	if len(writer.deleteCalls) != 2 || len(writer.deleteCalls[0]) != 1000 || !reflect.DeepEqual(writer.deleteCalls[1], []string{"1002"}) {
		t.Fatalf("cleanup did not batch one delete call per page: sizes=%d", len(writer.deleteCalls))
	}
	if len(writer.docs) != 1 || writer.docs[0].Post.ID != 1 {
		t.Fatalf("unexpected eligible docs: %+v", writer.docs)
	}
}

func TestSyncCancellationReleasesLock(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &memoryStore{}
	for i := int64(1); i <= 1001; i++ {
		store.posts = append(store.posts, post(i))
	}
	lock := &memoryLock{}
	writer := &memoryWriter{afterWrite: cancel}
	index := searchindex.New(store, writer, lock)
	if err := index.Sync(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
	if lock.held {
		t.Fatal("canceled context prevented unlock")
	}
}
