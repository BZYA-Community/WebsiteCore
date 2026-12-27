package dbr

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestPostCollectionListUsesCurrentVisibility(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true, NamingStrategy: schema.NamingStrategy{
		TablePrefix: "ut_collection_" + hex.EncodeToString(buf) + "_", SingularTable: true,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Post{}, &PostCollection{}, &Following{}, &User{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Migrator().DropTable(&PostCollection{}, &Following{}, &Post{}, &User{}) })

	const viewer int64 = 10
	for _, id := range []int64{viewer, 30} {
		if err := db.Create(&User{Model: &Model{ID: id}, Status: UserStatusNormal}).Error; err != nil {
			t.Fatal(err)
		}
	}
	posts := []*Post{
		{Model: &Model{}, UserID: 20, Visibility: PostVisitPublic, AuditStatus: PostAuditApproved},
		{Model: &Model{}, UserID: 20, Visibility: PostVisitPublic, AuditStatus: PostAuditPending},
		{Model: &Model{}, UserID: 30, Visibility: PostVisitFollowing, AuditStatus: PostAuditApproved},
		{Model: &Model{}, UserID: 40, Visibility: PostVisitFollowing, AuditStatus: PostAuditApproved},
		{Model: &Model{}, UserID: viewer, Visibility: PostVisitPrivate, AuditStatus: PostAuditPending},
		{Model: &Model{}, UserID: 50, Visibility: PostVisitPublic, AuditStatus: PostAuditApproved},
	}
	for _, post := range posts {
		if err := db.Create(post).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&PostCollection{Model: &Model{}, PostID: post.ID, UserID: viewer}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&Following{Model: &Model{}, UserId: viewer, FollowId: 30}).Error; err != nil {
		t.Fatal(err)
	}
	// Joined associations do not inherit Post's soft-delete scope. Keep a
	// collection pointing at a deleted post to prove List/Count exclude it.
	if err := db.Model(posts[5]).Update("is_del", 1).Error; err != nil {
		t.Fatal(err)
	}

	collection := &PostCollection{UserID: viewer}
	got, err := collection.List(db, &ConditionsT{}, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	count, err := collection.Count(db, &ConditionsT{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || count != 3 {
		t.Fatalf("list=%d count=%d, want 3 visible collections", len(got), count)
	}

	// Visibility filtering belongs to list/count. The toggle identity lookup
	// must still find an existing collection on a pending post, otherwise every
	// click inserts another row and the user cannot uncollect it.
	pending := &PostCollection{PostID: posts[1].ID, UserID: viewer}
	found, err := pending.Get(db)
	if err != nil {
		t.Fatalf("get pending-post collection: %v", err)
	}
	if found.PostID != posts[1].ID || found.UserID != viewer {
		t.Fatalf("unexpected collection identity: post=%d user=%d", found.PostID, found.UserID)
	}
}
