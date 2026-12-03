package database

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestPurgeProcessDetailsBefore(t *testing.T) {
	db, err := NewDB(filepath.Join(t.TempDir(), "retention.db"), zap.NewNop())
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	defer db.Close()

	now := time.Now().UTC()
	stamp := formatSQLiteUTC(now)
	if _, err := db.Exec(`INSERT INTO conversations (id, title, created_at, updated_at) VALUES (?, ?, ?, ?)`, "c1", "retention-test", stamp, stamp); err != nil {
		t.Fatalf("seed conversation: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO messages (id, conversation_id, role, content, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`, "m1", "c1", "assistant", "", stamp, stamp); err != nil {
		t.Fatalf("seed message: %v", err)
	}
	rows := []struct {
		id        string
		createdAt time.Time
	}{
		{"old", now.AddDate(0, 0, -100)},
		{"fresh", now.AddDate(0, 0, -1)},
	}
	for _, r := range rows {
		_, err := db.Exec(
			`INSERT INTO process_details (id, message_id, conversation_id, event_type, message, data, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.id, "m1", "c1", "tool_call", "", "{}", formatSQLiteUTC(r.createdAt),
		)
		if err != nil {
			t.Fatalf("seed %s: %v", r.id, err)
		}
	}

	cutoff := now.AddDate(0, 0, -90)
	n, err := db.PurgeProcessDetailsBefore(cutoff)
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if n != 1 {
		t.Fatalf("deleted = %d, want 1", n)
	}

	var remaining string
	if err := db.QueryRow(`SELECT id FROM process_details`).Scan(&remaining); err != nil {
		t.Fatalf("remaining: %v", err)
	}
	if remaining != "fresh" {
		t.Fatalf("remaining = %s, want fresh", remaining)
	}
}

func TestProcessDetailsConversationEventCreatedIndexExists(t *testing.T) {
	db, err := NewDB(filepath.Join(t.TempDir(), "index.db"), zap.NewNop())
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	defer db.Close()

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_process_details_conv_event_created'`).Scan(&count); err != nil {
		t.Fatalf("query index: %v", err)
	}
	if count != 1 {
		t.Fatal(fmt.Sprintf("index count = %d, want 1", count))
	}
}
