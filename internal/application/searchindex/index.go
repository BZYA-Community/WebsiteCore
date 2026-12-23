// Package searchindex prepares and synchronizes post documents. Event dispatch
// and concrete database, lock, and search adapters belong to the caller.
package searchindex

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// Store supplies the same eligible posts and enrichment used by existing syncs.
// ListSyncSearchTweets and ListUnindexableSearchTweets must partition every
// persisted post row by Indexable: the eligible query returns only non-deleted
// rows for which Indexable is true, while the cleanup query returns every other
// persisted row, including soft-deleted rows. A row must never appear in both
// queries; Sync writes every eligible row and deletes every cleanup row.
type Store interface {
	ListSyncSearchTweets(limit, offset int) ([]*ms.Post, int64, error)
	ListUnindexableSearchTweets(limit, offset int) ([]*ms.Post, int64, error)
	MergePosts(posts []*ms.Post) ([]*ms.PostFormated, error)
	GetPostContentsByIDs(ids []int64) ([]*ms.PostContent, error)
}

type Writer interface {
	AddDocuments(data []core.TsDocItem, primaryKey ...string) (bool, error)
	DeleteDocuments(identifiers []string) error
}

// Lock serializes full sync jobs. Production uses the existing Redis job lock.
type Lock interface {
	SetPushToSearchJob(ctx context.Context) error
	DelPushToSearchJob(ctx context.Context) error
}

type Index struct {
	store  Store
	writer Writer
	lock   Lock
}

func New(store Store, writer Writer, lock Lock) *Index {
	return &Index{store: store, writer: writer, lock: lock}
}

var searchableVisibilities = [...]ms.PostVisibleT{ms.PostVisitFollowing, ms.PostVisitPublic}

// SearchableVisibilities returns the exact post visibility allowlist shared by
// search indexing, cleanup queries, and result checks. Friend follows the
// legacy private policy; reserved values are never searchable.
func SearchableVisibilities() []ms.PostVisibleT {
	result := make([]ms.PostVisibleT, len(searchableVisibilities))
	copy(result, searchableVisibilities[:])
	return result
}

// SearchableVisibility reports whether visibility is eligible for search.
func SearchableVisibility(visibility ms.PostVisibleT) bool {
	for _, allowed := range searchableVisibilities {
		if visibility == allowed {
			return true
		}
	}
	return false
}

func approvedForSearch(audit ms.PostAuditT, visibility ms.PostVisibleT) bool {
	return audit == ms.PostAuditApproved && SearchableVisibility(visibility)
}

// Indexable reports whether a post satisfies the moderation and visibility
// allowlist shared by the search index. Private, friend, reserved, hidden,
// pending, and rejected posts must never be written to or returned from search.
func Indexable(post *ms.Post) bool {
	return post != nil && approvedForSearch(post.AuditStatus, post.Visibility)
}

// SearchResultAllowed reports whether a formatted search hit satisfies the
// same moderation and visibility allowlist before viewer-specific read checks.
func SearchResultAllowed(post *ms.PostFormated) bool {
	return post != nil && approvedForSearch(post.AuditStatus, post.Visibility)
}

// Sync indexes the snapshot page count reported by the first query. It always
// releases an acquired lock, and returns failures without retrying indefinitely.
// Successful writes mean acceptance by the writer (which may itself be queued).
func (s *Index) Sync(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.lock.SetPushToSearchJob(ctx); err != nil {
		return fmt.Errorf("redis: set JOB_PUSH_TO_SEARCH error: %w", err)
	}
	defer s.lock.DelPushToSearchJob(context.WithoutCancel(ctx))
	const pageSize = 1000
	if err := s.deleteUnindexable(ctx, pageSize); err != nil {
		return err
	}
	var total int64
	for page := 0; ; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		posts, count, err := s.store.ListSyncSearchTweets(pageSize, page*pageSize)
		if err != nil {
			return fmt.Errorf("list search posts at offset %d: %w", page*pageSize, err)
		}
		if page == 0 {
			total = count
		}
		formatted, err := s.store.MergePosts(posts)
		if err != nil {
			return fmt.Errorf("merge search posts: %w", err)
		}
		if len(formatted) != len(posts) {
			return fmt.Errorf("merge search posts: got %d views for %d posts", len(formatted), len(posts))
		}
		for i, post := range posts {
			if err := s.write(post, formatted[i].Contents); err != nil {
				return err
			}
		}
		if int64(page+1)*pageSize >= total {
			return nil
		}
	}
}

// deleteUnindexable removes documents for posts that no longer satisfy the
// moderation/visibility gate. The eligible sync query cannot see those rows.
func (s *Index) deleteUnindexable(ctx context.Context, pageSize int) error {
	var total int64
	for page := 0; ; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		posts, count, err := s.store.ListUnindexableSearchTweets(pageSize, page*pageSize)
		if err != nil {
			return fmt.Errorf("list unindexable search posts at offset %d: %w", page*pageSize, err)
		}
		if page == 0 {
			total = count
		}
		if err := s.deletePosts(posts); err != nil {
			return fmt.Errorf("delete unindexable search posts at offset %d: %w", page*pageSize, err)
		}
		if int64(page+1)*int64(pageSize) >= total {
			return nil
		}
	}
}

// Put uses the same text projection as a full sync. A post that is not
// eligible for search is removed instead of written, so every caller shares
// the moderation gate.
func (s *Index) Put(post *ms.Post) error {
	if post == nil {
		return nil
	}
	if !Indexable(post) {
		return s.Delete(post)
	}
	contents, err := s.store.GetPostContentsByIDs([]int64{post.ID})
	if err != nil {
		return fmt.Errorf("get search post contents: %w", err)
	}
	formatted := make([]*ms.PostContentFormated, 0, len(contents))
	for _, item := range contents {
		formatted = append(formatted, item.Format())
	}
	return s.write(post, formatted)
}

func (s *Index) Delete(post *ms.Post) error {
	if post == nil {
		return nil
	}
	return s.writer.DeleteDocuments([]string{strconv.FormatInt(post.ID, 10)})
}

func (s *Index) deletePosts(posts []*ms.Post) error {
	identifiers := make([]string, 0, len(posts))
	for _, post := range posts {
		if post != nil {
			identifiers = append(identifiers, strconv.FormatInt(post.ID, 10))
		}
	}
	if len(identifiers) == 0 {
		return nil
	}
	return s.writer.DeleteDocuments(identifiers)
}

func (s *Index) write(post *ms.Post, contents []*ms.PostContentFormated) error {
	var text strings.Builder
	for _, item := range contents {
		switch item.Type {
		case ms.ContentTypeText, ms.ContentTypeTitle, ms.ContentTypeMarkdown:
			text.WriteString(item.Content)
			text.WriteByte('\n')
		}
	}
	_, err := s.writer.AddDocuments([]core.TsDocItem{{Post: post, Content: text.String()}}, strconv.FormatInt(post.ID, 10))
	return err
}
