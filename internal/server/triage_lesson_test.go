package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/xpier/xissue/internal/domain"
)

// A manual relabel that contradicts the keyword heuristic teaches the
// classifier; the next sync classification reads the lesson from the store.
func TestUpdateIssueLabelsTeachesTriage(t *testing.T) {
	srv, st, _ := newTestServer(t)
	proj, _ := st.CreateProject(t.Context(), "Meta", "")
	w := doJSON(t, srv, http.MethodPost, "/api/projects/"+itoa(proj.ID)+"/issues", map[string]any{
		"title": "登录页面崩溃了",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var issue domain.Issue
	if err := json.Unmarshal(w.Body.Bytes(), &issue); err != nil {
		t.Fatal(err)
	}

	w = doJSON(t, srv, http.MethodPatch, "/api/issues/"+itoa(issue.ID), map[string]any{
		"labels": []string{"enhancement"},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}

	lessons, err := st.ListTriageLessons(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if lessons["崩溃"] != "feature" {
		t.Fatalf("lessons = %+v", lessons)
	}

	// An agreeing relabel adds no lesson.
	w = doJSON(t, srv, http.MethodPost, "/api/projects/"+itoa(proj.ID)+"/issues", map[string]any{
		"title": "支持导出 PDF",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create 2: %d %s", w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &issue); err != nil {
		t.Fatal(err)
	}
	w = doJSON(t, srv, http.MethodPatch, "/api/issues/"+itoa(issue.ID), map[string]any{
		"labels": []string{"enhancement"},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("patch 2: %d %s", w.Code, w.Body.String())
	}
	lessons, _ = st.ListTriageLessons(t.Context())
	if _, ok := lessons["支持"]; ok {
		t.Fatalf("agreeing edit wrote a lesson = %+v", lessons)
	}
}
