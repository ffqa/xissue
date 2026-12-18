package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/xpier/xissue/internal/domain"
)

// ErrInvalidFeedback marks a malformed feedback record (missing kind or project).
var ErrInvalidFeedback = errors.New("invalid feedback")

// Feedback kinds written automatically by HTTP handlers for human actions.
const (
	FeedbackKindLabelEdit   = "label_edit"
	FeedbackKindIssueClose  = "issue_close"
	FeedbackKindRunCancel   = "run_cancel"
	FeedbackKindTelegramCmd = "telegram_cmd"
	FeedbackKindNotifyOpen  = "notify_open"
)

func (s *Store) AddFeedback(ctx context.Context, f *domain.Feedback) (*domain.Feedback, error) {
	if f == nil {
		return nil, fmt.Errorf("%w: nil record", ErrInvalidFeedback)
	}
	if strings.TrimSpace(f.Kind) == "" {
		return nil, fmt.Errorf("%w: kind is required", ErrInvalidFeedback)
	}
	if f.ProjectID <= 0 {
		return nil, fmt.Errorf("%w: projectId is required", ErrInvalidFeedback)
	}
	payload := f.Payload
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	var issueID, runID any
	if f.IssueID != nil {
		issueID = *f.IssueID
	}
	if f.RunID != nil {
		runID = *f.RunID
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO feedbacks(project_id, issue_id, run_id, kind, payload, actor, created_at) VALUES(?,?,?,?,?,?,?)`,
		f.ProjectID, issueID, runID, f.Kind, string(payload), f.Actor, now())
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetFeedback(ctx, id)
}

func (s *Store) GetFeedback(ctx context.Context, id int64) (*domain.Feedback, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, project_id, issue_id, run_id, kind, payload, actor, created_at FROM feedbacks WHERE id=?`, id)
	return scanFeedback(row)
}

func scanFeedback(row *sql.Row) (*domain.Feedback, error) {
	f := &domain.Feedback{}
	var issueID, runID sql.NullInt64
	var payload string
	err := row.Scan(&f.ID, &f.ProjectID, &issueID, &runID, &f.Kind, &payload, &f.Actor, &f.CreatedAt)
	f.Payload = json.RawMessage(payload)
	if err != nil {
		return nil, err
	}
	if issueID.Valid {
		v := issueID.Int64
		f.IssueID = &v
	}
	if runID.Valid {
		v := runID.Int64
		f.RunID = &v
	}
	return f, nil
}

// ListFeedbacks returns newest-first records. kind and projectID are optional
// filters (0 / "" = all). total counts the same filtered set.
func (s *Store) ListFeedbacks(ctx context.Context, projectID int64, kind string, limit, offset int) ([]domain.Feedback, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	where, args := feedbackWhere(projectID, kind)
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM feedbacks`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT id, project_id, issue_id, run_id, kind, payload, actor, created_at FROM feedbacks` + where +
		` ORDER BY id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]domain.Feedback, 0, limit)
	for rows.Next() {
		f := domain.Feedback{}
		var issueID, runID sql.NullInt64
		var payload string
		if err := rows.Scan(&f.ID, &f.ProjectID, &issueID, &runID, &f.Kind, &payload, &f.Actor, &f.CreatedAt); err != nil {
			return nil, 0, err
		}
		f.Payload = json.RawMessage(payload)
		if issueID.Valid {
			v := issueID.Int64
			f.IssueID = &v
		}
		if runID.Valid {
			v := runID.Int64
			f.RunID = &v
		}
		out = append(out, f)
	}
	return out, total, rows.Err()
}

func feedbackWhere(projectID int64, kind string) (string, []any) {
	conds := []string{}
	var args []any
	if projectID > 0 {
		conds = append(conds, "project_id=?")
		args = append(args, projectID)
	}
	if kind = strings.TrimSpace(kind); kind != "" {
		conds = append(conds, "kind=?")
		args = append(args, kind)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// feedback helper for handlers: payload from any value, never fatal.
func feedbackPayload(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 || string(b) == "null" {
		return json.RawMessage(`{}`)
	}
	if len(b) > 8192 {
		b = b[:8192]
	}
	return json.RawMessage(b)
}
