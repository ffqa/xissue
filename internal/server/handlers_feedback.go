package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/xpier/xissue/internal/domain"
	"github.com/xpier/xissue/internal/store"
)

func (s *Server) handleListFeedbacks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	projectID, _ := strconv.ParseInt(q.Get("projectId"), 10, 64)
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	items, total, err := s.st.ListFeedbacks(r.Context(), projectID, q.Get("kind"), limit, offset)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if items == nil {
		items = []domain.Feedback{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

// Explicit writes exist for future remote sources (e.g. Telegram commands).
// Automatic paths write through the store directly, never here.
func (s *Server) handleCreateFeedback(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProjectID int64           `json:"projectId"`
		IssueID   *int64          `json:"issueId"`
		RunID     *int64          `json:"runId"`
		Kind      string          `json:"kind"`
		Payload   json.RawMessage `json:"payload"`
		Actor     string          `json:"actor"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	f, err := s.st.AddFeedback(r.Context(), &domain.Feedback{
		ProjectID: body.ProjectID,
		IssueID:   body.IssueID,
		RunID:     body.RunID,
		Kind:      body.Kind,
		Payload:   body.Payload,
		Actor:     body.Actor,
	})
	if err != nil {
		if errors.Is(err, store.ErrInvalidFeedback) {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}
