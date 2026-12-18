package server

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/xpier/xissue/internal/store"
)

func TestManualIssueActionsWriteFeedback(t *testing.T) {
	srv, st, _ := newTestServer(t)
	ctx := context.Background()
	proj, err := st.CreateProject(ctx, "FB", "")
	if err != nil {
		t.Fatal(err)
	}
	issue, err := st.CreateLocalIssue(ctx, proj.ID, "perf: slow", "", nil)
	if err != nil {
		t.Fatal(err)
	}

	// 手动改标签 → label_edit
	w := doJSON(t, srv, http.MethodPatch, "/api/issues/"+itoa(issue.ID), map[string]any{"labels": []string{"bug"}})
	if w.Code != http.StatusOK {
		t.Fatalf("label patch: %d %s", w.Code, w.Body.String())
	}
	// 手动关闭 → issue_close
	w = doJSON(t, srv, http.MethodPatch, "/api/issues/"+itoa(issue.ID), map[string]any{"status": "done"})
	if w.Code != http.StatusOK {
		t.Fatalf("close patch: %d %s", w.Code, w.Body.String())
	}

	items, total, err := st.ListFeedbacks(ctx, proj.ID, "", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 {
		t.Fatalf("expected 2 feedback rows, got %d (%+v)", total, items)
	}
	if items[0].Kind != store.FeedbackKindIssueClose || items[1].Kind != store.FeedbackKindLabelEdit {
		t.Fatalf("unexpected kinds: %s, %s", items[0].Kind, items[1].Kind)
	}

	// GET API 可查
	w = doJSON(t, srv, http.MethodGet, "/api/feedbacks?projectId="+itoa(proj.ID), nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"total":2`) {
		t.Fatalf("list api: %d %s", w.Code, w.Body.String())
	}
}
