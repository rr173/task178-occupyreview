package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

const runCols = `id, assumption_id, site_id, label, input_set_id, seed, state, fit_summary,
	reject_reason, created_at, fitted_at, published_at`

func scanRun(row interface{ Scan(...any) error }) (*model.ModelRun, error) {
	var r model.ModelRun
	var fittedAt, publishedAt sql.NullString
	var createdAt string
	if err := row.Scan(&r.ID, &r.AssumptionID, &r.SiteID, &r.Label, &r.InputSetID, &r.Seed,
		&r.State, &r.FitSummary, &r.RejectReason, &createdAt, &fittedAt, &publishedAt); err != nil {
		return nil, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if fittedAt.Valid {
		t, _ := time.Parse(time.RFC3339, fittedAt.String)
		r.FittedAt = &t
	}
	if publishedAt.Valid {
		t, _ := time.Parse(time.RFC3339, publishedAt.String)
		r.PublishedAt = &t
	}
	return &r, nil
}

// CreateRun 插入模型运行；state 缺省为 queued。
func (s *Store) CreateRun(r *model.ModelRun) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now().UTC()
	}
	if r.State == "" {
		r.State = model.RunQueued
	}
	_, err := s.db.Exec(`INSERT INTO model_runs(`+runCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.AssumptionID, r.SiteID, r.Label, r.InputSetID, r.Seed, r.State, r.FitSummary,
		r.RejectReason, now, nullTime(r.FittedAt), nullTime(r.PublishedAt))
	return err
}

// GetRun 按 ID 查询运行。
func (s *Store) GetRun(id string) (*model.ModelRun, error) {
	row := s.db.QueryRow(`SELECT `+runCols+` FROM model_runs WHERE id = ?`, id)
	r, err := scanRun(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: run %s", model.ErrNotFound, id)
	}
	return r, err
}

// ListRuns 列出运行，可按样地过滤。
func (s *Store) ListRuns(siteID string) ([]*model.ModelRun, error) {
	q := `SELECT ` + runCols + ` FROM model_runs`
	var args []any
	if siteID != "" {
		q += ` WHERE site_id = ?`
		args = append(args, siteID)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ModelRun
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateRun 更新运行（含状态与拟合摘要）。
func (s *Store) UpdateRun(r *model.ModelRun) error {
	_, err := s.db.Exec(`UPDATE model_runs SET state=?, fit_summary=?, reject_reason=?,
		fitted_at=?, published_at=? WHERE id=?`,
		r.State, r.FitSummary, r.RejectReason, nullTime(r.FittedAt), nullTime(r.PublishedAt), r.ID)
	return err
}

// UpdateRunState 仅更新运行状态。
func (s *Store) UpdateRunState(id string, state model.RunState) error {
	res, err := s.db.Exec(`UPDATE model_runs SET state=? WHERE id=?`, string(state), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: run %s", model.ErrNotFound, id)
	}
	return nil
}

// SetRunFitting 尝试把运行从 queued 原子地转为 fitting（同一运行仅允许一个拟合任务）。
func (s *Store) SetRunFitting(id string) error {
	res, err := s.db.Exec(`UPDATE model_runs SET state=? WHERE id=? AND state=?`,
		string(model.RunFitting), id, string(model.RunQueued))
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: run %s is not queued (concurrent fit guard)", model.ErrConflict, id)
	}
	return nil
}

// ReplaceInputSet 重建运行输入集（排除裁决应用后）。
func (s *Store) ReplaceInputSet(runID, inputSetID string, visitIDs []string) error {
	return s.WithTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM run_input_sets WHERE input_set_id IN
			(SELECT DISTINCT input_set_id FROM model_runs WHERE id = ?)`, runID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE model_runs SET input_set_id=? WHERE id=?`, inputSetID, runID); err != nil {
			return err
		}
		for _, vid := range visitIDs {
			if _, err := tx.Exec(`INSERT INTO run_input_sets(input_set_id, visit_id) VALUES(?,?)`, inputSetID, vid); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetRunInputVisitIDs 返回运行输入集的访视 ID 列表。
func (s *Store) GetRunInputVisitIDs(runID string) ([]string, error) {
	var inputSetID string
	err := s.db.QueryRow(`SELECT input_set_id FROM model_runs WHERE id = ?`, runID).Scan(&inputSetID)
	if err != nil {
		return nil, err
	}
	if inputSetID == "" {
		return nil, nil
	}
	rows, err := s.db.Query(`SELECT visit_id FROM run_input_sets WHERE input_set_id = ? ORDER BY visit_id`, inputSetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var vid string
		if err := rows.Scan(&vid); err != nil {
			return nil, err
		}
		out = append(out, vid)
	}
	return out, rows.Err()
}

// SavePublishSnapshot 写入发布快照（幂等覆盖）。
func (s *Store) SavePublishSnapshot(snap *model.PublishSnapshot) error {
	_, err := s.db.Exec(`INSERT INTO publish_snapshots(run_id, input_set_id, assumption_id, site_id, seed,
		fit_summary, exclusion_ids, visit_ids, published_at) VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(run_id) DO UPDATE SET fit_summary=excluded.fit_summary,
			exclusion_ids=excluded.exclusion_ids, visit_ids=excluded.visit_ids,
			published_at=excluded.published_at`,
		snap.RunID, snap.InputSetID, snap.AssumptionID, snap.SiteID, snap.Seed,
		snap.FitSummary, snap.ExclusionIDs, snap.VisitIDs, snap.PublishedAt.Format(time.RFC3339))
	return err
}

// GetPublishSnapshot 查询发布快照。
func (s *Store) GetPublishSnapshot(runID string) (*model.PublishSnapshot, error) {
	var snap model.PublishSnapshot
	var publishedAt string
	err := s.db.QueryRow(`SELECT run_id, input_set_id, assumption_id, site_id, seed,
		fit_summary, exclusion_ids, visit_ids, published_at FROM publish_snapshots WHERE run_id = ?`, runID).
		Scan(&snap.RunID, &snap.InputSetID, &snap.AssumptionID, &snap.SiteID, &snap.Seed,
			&snap.FitSummary, &snap.ExclusionIDs, &snap.VisitIDs, &publishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: publish snapshot for run %s", model.ErrNotFound, runID)
	}
	snap.PublishedAt, _ = time.Parse(time.RFC3339, publishedAt)
	return &snap, err
}

// ListPublishedSnapshots 列出已发布运行快照。
func (s *Store) ListPublishedSnapshots() ([]*model.PublishSnapshot, error) {
	rows, err := s.db.Query(`SELECT run_id, input_set_id, assumption_id, site_id, seed,
		fit_summary, exclusion_ids, visit_ids, published_at FROM publish_snapshots ORDER BY published_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.PublishSnapshot
	for rows.Next() {
		var snap model.PublishSnapshot
		var publishedAt string
		if err := rows.Scan(&snap.RunID, &snap.InputSetID, &snap.AssumptionID, &snap.SiteID, &snap.Seed,
			&snap.FitSummary, &snap.ExclusionIDs, &snap.VisitIDs, &publishedAt); err != nil {
			return nil, err
		}
		snap.PublishedAt, _ = time.Parse(time.RFC3339, publishedAt)
		out = append(out, &snap)
	}
	return out, rows.Err()
}

func nullTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(time.RFC3339)
}
