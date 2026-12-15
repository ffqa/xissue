package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/xpier/xissue/internal/domain"
)

func TestUpdateIssueLabelsWritesFeedbackLedger(t *testing.T) {
	srv, st, _ := newTestServer(t)
	proj, _ := st.CreateProject(t.Context(), "Meta", "")
	w := doJSON(t, srv, http.MethodPost, "/api/projects/"+itoa(proj.ID)+"/issues", map[string]any{
		"title": "triage me", "labels": []string{"bug"},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var issue domain.Issue
	if err := json.Unmarshal(w.Body.Bytes(), &issue); err != nil {
		t.Fatal(err)
	}

	w = doJSON(t, srv, http.MethodPatch, "/api/issues/"+itoa(issue.ID), map[string]any{
		"labels": []string{"bug", "frontend"},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}

	w = doJSON(t, srv, http.MethodGet, "/api/issues/"+itoa(issue.ID)+"/feedbacks", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("feedbacks: %d %s", w.Code, w.Body.String())
	}
	var rows []domain.Feedback
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("feedback rows = %+v", rows)
	}
	row := rows[0]
	if row.IssueID != issue.ID || row.Kind != "label_edit" || row.Actor != "manual" {
		t.Fatalf("ledger row = %+v", row)
	}
	var detail struct {
		From []string `json:"from"`
		To   []string `json:"to"`
	}
	if err := json.Unmarshal([]byte(row.Detail), &detail); err != nil {
		t.Fatalf("detail %q: %v", row.Detail, err)
	}
	if len(detail.From) != 1 || detail.From[0] != "bug" || len(detail.To) != 2 || detail.To[1] != "frontend" {
		t.Fatalf("detail = %+v", detail)
	}

	// The automation path (AddIssueLabels, also used by sync and lifecycle)
	// must never append to the ledger. Only the PATCH handler does.
	if _, err := st.AddIssueLabels(t.Context(), issue.ID, "urgent"); err != nil {
		t.Fatal(err)
	}
	w = doJSON(t, srv, http.MethodGet, "/api/issues/"+itoa(issue.ID)+"/feedbacks", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("feedbacks after auto add: %d %s", w.Code, w.Body.String())
	}
	rows = nil
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("automation wrote feedback rows = %+v", rows)
	}
}
