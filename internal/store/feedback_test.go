package store

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/xpier/xissue/internal/domain"
)

func TestFeedbackAddListFilter(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	proj, err := st.CreateProject(ctx, "FB", "")
	if err != nil {
		t.Fatal(err)
	}
	// 新项目默认关任务清单不影响 feedback（独立机制）。
	issueID := int64(7)
	runID := int64(9)
	for i := 0; i < 3; i++ {
		if _, err := st.AddFeedback(ctx, &domain.Feedback{
			ProjectID: proj.ID, Kind: FeedbackKindLabelEdit, IssueID: &issueID,
			Payload: json.RawMessage(`{"new":["bug"]}`), Actor: "user",
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.AddFeedback(ctx, &domain.Feedback{
		ProjectID: proj.ID, Kind: FeedbackKindRunCancel, RunID: &runID,
		Payload: json.RawMessage(`{"runId":9}`), Actor: "user",
	}); err != nil {
		t.Fatal(err)
	}

	items, total, err := st.ListFeedbacks(ctx, proj.ID, "", 100, 0)
	if err != nil || total != 4 || len(items) != 4 {
		t.Fatalf("list = %d/%d, %v", len(items), total, err)
	}
	if items[0].Kind != FeedbackKindRunCancel {
		t.Fatalf("newest first expected run_cancel, got %s", items[0].Kind)
	}
	if _, err := st.GetFeedback(ctx, items[0].ID); err != nil {
		t.Fatalf("get: %v", err)
	}

	items, total, err = st.ListFeedbacks(ctx, proj.ID, FeedbackKindLabelEdit, 2, 0)
	if err != nil || total != 3 || len(items) != 2 {
		t.Fatalf("filtered list = %d/%d, %v", len(items), total, err)
	}

	if _, err := st.AddFeedback(ctx, &domain.Feedback{ProjectID: proj.ID}); err == nil {
		t.Fatal("missing kind should fail")
	}
	if _, err := st.AddFeedback(ctx, &domain.Feedback{Kind: FeedbackKindLabelEdit}); err == nil {
		t.Fatal("missing project should fail")
	}
}
