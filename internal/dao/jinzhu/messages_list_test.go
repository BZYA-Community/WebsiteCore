package jinzhu

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestLatestWhispersBeyondMessageWindow(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{NamingStrategy: schema.NamingStrategy{
		TablePrefix: "ut_chat_" + strings.ToLower(rand.Text()) + "_", SingularTable: true,
	}})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	db = db.Begin()
	defer db.Rollback()
	if err := db.AutoMigrate(&dbr.Message{}); err != nil {
		t.Fatal(err)
	}

	const owner = 1
	var messages []*dbr.Message
	var wantIDs []int64
	for peer := int64(2); peer <= 31; peer++ {
		count := 1
		if peer >= 22 {
			count = 52
		}
		for i := 0; i < count; i++ {
			sender, receiver := peer, int64(owner)
			if (int(peer)+i)%2 == 0 {
				sender, receiver = receiver, sender
			}
			messages = append(messages, &dbr.Message{Model: &dbr.Model{}, SenderUserID: sender, ReceiverUserID: receiver, Type: dbr.MsgTypeWhisper})
		}
		wantIDs = append(wantIDs, int64(len(messages)))
	}
	// Newer deleted, system and third-party rows must not displace any preview.
	messages = append(messages,
		&dbr.Message{Model: &dbr.Model{IsDel: 1}, SenderUserID: 31, ReceiverUserID: owner, Type: dbr.MsgTypeWhisper},
		&dbr.Message{Model: &dbr.Model{}, SenderUserID: 30, ReceiverUserID: owner, Type: dbr.MsgTypeSystem},
		&dbr.Message{Model: &dbr.Model{}, SenderUserID: 30, ReceiverUserID: 31, Type: dbr.MsgTypeWhisper},
	)
	if err := db.CreateInBatches(messages, 100).Error; err != nil {
		t.Fatal(err)
	}
	rows, err := (&messageSrv{db: db}).GetLatestWhispers(owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(wantIDs) {
		t.Fatalf("got %d conversations, want %d", len(rows), len(wantIDs))
	}
	for i, row := range rows {
		if want := wantIDs[len(wantIDs)-1-i]; row.ID != want {
			t.Errorf("conversation %d: got message %d, want %d", i, row.ID, want)
		}
	}
}
