package store_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xpier/xissue/internal/store"
)

func TestFeedbacksRoundTrip(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()
	proj, err := st.CreateProject(ctx, "Ledger", "")
	if err != nil {
		t.Fatal(err)
	}
	issue, err := st.CreateLocalIssue(ctx, proj.ID, "led issue", "body", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := st.AddFeedback(ctx, issue.ID, "label_edit", "manual", `{"from":[],"to":["bug"]}`); err != nil {
		t.Fatalf("AddFeedback: %v", err)
	}
	if err := st.AddFeedback(ctx, issue.ID, "label_edit", "", `{"from":["bug"],"to":["bug","frontend"]}`); err != nil {
		t.Fatalf("AddFeedback: %v", err)
	}

	list, err := st.ListFeedbacks(ctx, issue.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("feedbacks = %+v", list)
	}
	if list[0].Kind != "label_edit" || list[0].Actor != "manual" || list[0].Detail != `{"from":[],"to":["bug"]}` {
		t.Fatalf("first row = %+v", list[0])
	}
	// An empty actor falls back to the manual default, and rows stay in order.
	if list[1].Actor != "manual" || list[1].Detail != `{"from":["bug"],"to":["bug","frontend"]}` {
		t.Fatalf("second row = %+v", list[1])
	}

	// Other issues stay untouched.
	list, err = st.ListFeedbacks(ctx, issue.ID+1)
	if err != nil || len(list) != 0 {
		t.Fatalf("unrelated issue feedbacks = %+v, %v", list, err)
	}
}

// A database written before the feedbacks table existed must start, gain the
// table from schema.sql, and serve the ledger without a manual migration.
func TestFeedbacksTableAppearsOnOldSchema(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "old.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	old := readSchemaWithoutFeedbacks(t)
	if _, err := raw.Exec(old); err != nil {
		t.Fatalf("build old schema: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("Open on old schema: %v", err)
	}
	defer st.Close()
	ctx := context.Background()
	proj, err := st.CreateProject(ctx, "Migrated", "")
	if err != nil {
		t.Fatalf("CreateProject after migration: %v", err)
	}
	issue, err := st.CreateLocalIssue(ctx, proj.ID, "old issue", "body", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddFeedback(ctx, issue.ID, "label_edit", "manual", `{"from":[],"to":["bug"]}`); err != nil {
		t.Fatalf("AddFeedback after migration: %v", err)
	}
	list, err := st.ListFeedbacks(ctx, issue.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("feedbacks after migration = %+v, %v", list, err)
	}
}

// readSchemaWithoutFeedbacks renders schema.sql the way the pre-ledger
// database shipped: identical except the feedbacks table and its index.
func readSchemaWithoutFeedbacks(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(".", "schema.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(raw)
	start := strings.Index(sqlText, "CREATE TABLE IF NOT EXISTS feedbacks")
	end := strings.Index(sqlText, "idx_feedbacks_issue")
	if start < 0 || end < 0 || end < start {
		t.Fatal("feedbacks block not found in schema.sql")
	}
	if semi := strings.Index(sqlText[end:], ";"); semi >= 0 {
		end += semi + 1
	}
	return sqlText[:start] + sqlText[end:]
}
