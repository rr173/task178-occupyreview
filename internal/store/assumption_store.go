package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

const assumptionCols = `id, version, site_id, name, desc, const_detect, indep_visits,
	season_window, observer_cover, no_covariate_gap, state, created_at, updated_at`

func scanAssumption(row interface{ Scan(...any) error }) (*model.Assumption, error) {
	var a model.Assumption
	var cd, iv, sw, oc, ng int
	var createdAt, updatedAt string
	if err := row.Scan(&a.ID, &a.Version, &a.SiteID, &a.Name, &a.Desc, &cd, &iv, &sw, &oc, &ng,
		&a.State, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	a.ConstDetect = cd == 1
	a.IndepVisits = iv == 1
	a.SeasonWindow = sw == 1
	a.ObserverCover = oc == 1
	a.NoCovariateGap = ng == 1
	a.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	a.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	return &a, nil
}

// CreateAssumption 插入假设。
func (s *Store) CreateAssumption(a *model.Assumption) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	a.UpdatedAt = a.CreatedAt
	_, err := s.db.Exec(`INSERT INTO assumptions(`+assumptionCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.Version, a.SiteID, a.Name, a.Desc, boolInt(a.ConstDetect), boolInt(a.IndepVisits),
		boolInt(a.SeasonWindow), boolInt(a.ObserverCover), boolInt(a.NoCovariateGap),
		a.State, a.CreatedAt.Format(time.RFC3339), now)
	return err
}

// GetAssumption 按 ID 查询假设。
func (s *Store) GetAssumption(id string) (*model.Assumption, error) {
	row := s.db.QueryRow(`SELECT `+assumptionCols+` FROM assumptions WHERE id = ?`, id)
	a, err := scanAssumption(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: assumption %s", model.ErrNotFound, id)
	}
	return a, err
}

// ListAssumptions 按样地列出假设（可选过滤 siteID）。
func (s *Store) ListAssumptions(siteID string) ([]*model.Assumption, error) {
	q := `SELECT ` + assumptionCols + ` FROM assumptions`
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
	var out []*model.Assumption
	for rows.Next() {
		a, err := scanAssumption(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// NextAssumptionVersion 返回样地下一个假设版本号。
func (s *Store) NextAssumptionVersion(siteID string) (int, error) {
	var max int
	err := s.db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM assumptions WHERE site_id = ?`, siteID).Scan(&max)
	if err != nil {
		return 0, err
	}
	return max + 1, nil
}

// UpdateAssumption 更新假设（含状态迁移）。
func (s *Store) UpdateAssumption(a *model.Assumption) error {
	a.UpdatedAt = time.Now().UTC()
	_, err := s.db.Exec(`UPDATE assumptions SET const_detect=?, indep_visits=?, season_window=?,
		observer_cover=?, no_covariate_gap=?, state=?, updated_at=? WHERE id=?`,
		boolInt(a.ConstDetect), boolInt(a.IndepVisits), boolInt(a.SeasonWindow),
		boolInt(a.ObserverCover), boolInt(a.NoCovariateGap), a.State,
		a.UpdatedAt.Format(time.RFC3339), a.ID)
	return err
}

// UpdateAssumptionState 仅更新假设状态。
func (s *Store) UpdateAssumptionState(id string, state model.AssumptionState) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`UPDATE assumptions SET state=?, updated_at=? WHERE id=?`, string(state), now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: assumption %s", model.ErrNotFound, id)
	}
	return nil
}

// SaveCheck 保存一次假设检查结果。
func (s *Store) SaveCheck(c *model.AssumptionCheck) error {
	_, err := s.db.Exec(`INSERT INTO assumption_checks(id, assumption_id, check_name, level, detail, evidence, created_at)
		VALUES(?,?,?,?,?,?,?)`, c.ID, c.AssumptionID, c.CheckName, c.Level, c.Detail, c.Evidence,
		c.CreatedAt.Format(time.RFC3339))
	return err
}

// ListChecks 列出假设的全部检查结果。
func (s *Store) ListChecks(assumptionID string) ([]*model.AssumptionCheck, error) {
	rows, err := s.db.Query(`SELECT id, assumption_id, check_name, level, detail, evidence, created_at
		FROM assumption_checks WHERE assumption_id = ? ORDER BY created_at DESC`, assumptionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.AssumptionCheck
	for rows.Next() {
		var c model.AssumptionCheck
		var createdAt string
		if err := rows.Scan(&c.ID, &c.AssumptionID, &c.CheckName, &c.Level, &c.Detail, &c.Evidence, &createdAt); err != nil {
			return nil, err
		}
		c.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		out = append(out, &c)
	}
	return out, rows.Err()
}

// DeleteChecks 清空假设的检查结果（重新检查时使用）。
func (s *Store) DeleteChecks(assumptionID string) error {
	_, err := s.db.Exec(`DELETE FROM assumption_checks WHERE assumption_id = ?`, assumptionID)
	return err
}
