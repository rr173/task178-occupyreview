package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

const exclCols = `id, run_id, visit_id, reason, note, applied, created_at, applied_at`

func scanExclusion(row interface{ Scan(...any) error }) (*model.ExclusionDecision, error) {
	var e model.ExclusionDecision
	var applied int
	var appliedAt sql.NullString
	var createdAt string
	if err := row.Scan(&e.ID, &e.RunID, &e.VisitID, &e.Reason, &e.Note, &applied, &createdAt, &appliedAt); err != nil {
		return nil, err
	}
	e.Applied = applied == 1
	e.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if appliedAt.Valid {
		t, _ := time.Parse(time.RFC3339, appliedAt.String)
		e.AppliedAt = &t
	}
	return &e, nil
}

// CreateExclusion 插入排除裁决。
func (s *Store) CreateExclusion(e *model.ExclusionDecision) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(`INSERT INTO exclusion_decisions(`+exclCols+`) VALUES(?,?,?,?,?,?,?,?)`,
		e.ID, e.RunID, e.VisitID, e.Reason, e.Note, boolInt(e.Applied), now, nullTime(e.AppliedAt))
	return err
}

// GetExclusion 按 ID 查询排除裁决。
func (s *Store) GetExclusion(id string) (*model.ExclusionDecision, error) {
	row := s.db.QueryRow(`SELECT `+exclCols+` FROM exclusion_decisions WHERE id = ?`, id)
	e, err := scanExclusion(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: exclusion %s", model.ErrNotFound, id)
	}
	return e, err
}

// ListExclusions 列出运行下的排除裁决。
func (s *Store) ListExclusions(runID string) ([]*model.ExclusionDecision, error) {
	q := `SELECT ` + exclCols + ` FROM exclusion_decisions`
	var args []any
	if runID != "" {
		q += ` WHERE run_id = ?`
		args = append(args, runID)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ExclusionDecision
	for rows.Next() {
		e, err := scanExclusion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// MarkExclusionApplied 标记排除裁决已应用。
func (s *Store) MarkExclusionApplied(id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`UPDATE exclusion_decisions SET applied=1, applied_at=? WHERE id=?`, now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: exclusion %s", model.ErrNotFound, id)
	}
	return nil
}

// DeleteExclusion 撤销（删除）未应用的排除裁决。
func (s *Store) DeleteExclusion(id string) error {
	res, err := s.db.Exec(`DELETE FROM exclusion_decisions WHERE id=? AND applied=0`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: exclusion %s is applied or missing", model.ErrConflict, id)
	}
	return nil
}

// CountAppliedExclusions 统计运行下已应用排除数。
func (s *Store) CountAppliedExclusions(runID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM exclusion_decisions WHERE run_id=? AND applied=1`, runID).Scan(&n)
	return n, err
}

const importCols = `id, source, total, imported, skipped, rejected, created_at`

// CreateImportEvent 记录一次导入事件。
func (s *Store) CreateImportEvent(ev *model.ImportEvent) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if ev.CreatedAt.IsZero() {
		ev.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(`INSERT INTO import_events(`+importCols+`) VALUES(?,?,?,?,?,?,?)`,
		ev.ID, ev.Source, ev.Total, ev.Imported, ev.Skipped, ev.Rejected, now)
	return err
}

// ListImportEvents 列出导入事件。
func (s *Store) ListImportEvents(limit int) ([]*model.ImportEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`SELECT `+importCols+` FROM import_events ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ImportEvent
	for rows.Next() {
		var ev model.ImportEvent
		var createdAt string
		if err := rows.Scan(&ev.ID, &ev.Source, &ev.Total, &ev.Imported, &ev.Skipped, &ev.Rejected, &createdAt); err != nil {
			return nil, err
		}
		ev.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		out = append(out, &ev)
	}
	return out, rows.Err()
}
