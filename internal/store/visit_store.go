package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

const visitCols = `id, site_id, round, planned_date, observed_at, observer_id, result, state, fingerprint, created_at, updated_at`

func scanVisit(row interface{ Scan(...any) error }) (*model.Visit, error) {
	var v model.Visit
	var result int
	var createdAt, updatedAt string
	if err := row.Scan(&v.ID, &v.SiteID, &v.Round, &v.PlannedDate, &v.ObservedAt,
		&v.ObserverID, &result, &v.State, &v.Fingerprint, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	v.Result = model.DetectionResult(result)
	v.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	v.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	return &v, nil
}

// CreateVisit 插入访视；指纹冲突返回 ErrDuplicateFingerprint。
func (s *Store) CreateVisit(v *model.Visit) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if v.CreatedAt.IsZero() {
		v.CreatedAt = time.Now().UTC()
	}
	v.UpdatedAt = v.CreatedAt
	_, err := s.db.Exec(`INSERT INTO visits(`+visitCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		v.ID, v.SiteID, v.Round, v.PlannedDate, v.ObservedAt, v.ObserverID,
		v.Result, v.State, v.Fingerprint, v.CreatedAt.Format(time.RFC3339), now)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ErrDuplicateFingerprint(v.Fingerprint)
		}
		return err
	}
	return nil
}

// GetVisit 按 ID 查询访视。
func (s *Store) GetVisit(id string) (*model.Visit, error) {
	row := s.db.QueryRow(`SELECT `+visitCols+` FROM visits WHERE id = ?`, id)
	v, err := scanVisit(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: visit %s", model.ErrNotFound, id)
	}
	return v, err
}

// GetVisitByFingerprint 按幂等指纹查询访视（不存在返回 ErrNotFound）。
func (s *Store) GetVisitByFingerprint(fp string) (*model.Visit, error) {
	row := s.db.QueryRow(`SELECT `+visitCols+` FROM visits WHERE fingerprint = ?`, fp)
	v, err := scanVisit(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: fingerprint %s", model.ErrNotFound, fp)
	}
	return v, err
}

// ListVisits 列出访视，可按样地与轮次过滤。
func (s *Store) ListVisits(siteID string, round int) ([]*model.Visit, error) {
	q := `SELECT ` + visitCols + ` FROM visits`
	var args []any
	var where string
	if siteID != "" {
		where = " WHERE site_id = ?"
		args = append(args, siteID)
		if round > 0 {
			where += " AND round = ?"
			args = append(args, round)
		}
	}
	q += where + " ORDER BY round, planned_date"
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Visit
	for rows.Next() {
		v, err := scanVisit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ListVisitsBySite 查询样地全部访视（按轮次与日期排序）。
func (s *Store) ListVisitsBySite(siteID string) ([]*model.Visit, error) {
	return s.ListVisits(siteID, 0)
}

// UpdateVisit 更新访视可变字段（不含指纹与创建时间）。
// Fingerprint is intentionally kept stable for legacy imports.
func (s *Store) UpdateVisit(v *model.Visit) error {
	v.UpdatedAt = time.Now().UTC()
	_, err := s.db.Exec(`UPDATE visits SET planned_date=?, observed_at=?, observer_id=?,
		result=?, state=?, updated_at=? WHERE id=?`,
		v.PlannedDate, v.ObservedAt, v.ObserverID, v.Result, v.State,
		v.UpdatedAt.Format(time.RFC3339), v.ID)
	return err
}

// UpdateVisitState 仅更新访视状态。
func (s *Store) UpdateVisitState(id string, state model.VisitState) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`UPDATE visits SET state=?, updated_at=? WHERE id=?`, string(state), now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: visit %s", model.ErrNotFound, id)
	}
	return nil
}

// SaveEffort 写入/更新访视努力量。
func (s *Store) SaveEffort(e *model.Effort) error {
	_, err := s.db.Exec(`INSERT INTO efforts(visit_id, minutes, distance_km, observers, method, coverage_percent, note)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(visit_id) DO UPDATE SET minutes=excluded.minutes,
			distance_km=excluded.distance_km, observers=excluded.observers,
			method=excluded.method, coverage_percent=excluded.coverage_percent, note=excluded.note`,
		e.VisitID, e.Minutes, e.DistanceKm, e.Observers, e.Method, e.CoveragePercent, e.Note)
	return err
}

// GetEffort 查询访视努力量。
func (s *Store) GetEffort(visitID string) (*model.Effort, error) {
	var e model.Effort
	err := s.db.QueryRow(`SELECT visit_id, minutes, distance_km, observers, method, coverage_percent, note
		FROM efforts WHERE visit_id = ?`, visitID).
		Scan(&e.VisitID, &e.Minutes, &e.DistanceKm, &e.Observers, &e.Method, &e.CoveragePercent, &e.Note)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: effort for visit %s", model.ErrNotFound, visitID)
	}
	return &e, err
}

// ListEffortsBySite 查询样地下全部访视的努力量。
func (s *Store) ListEffortsBySite(siteID string) ([]*model.Effort, error) {
	rows, err := s.db.Query(`SELECT e.visit_id, e.minutes, e.distance_km, e.observers, e.method, e.coverage_percent, e.note
		FROM efforts e JOIN visits v ON v.id = e.visit_id WHERE v.site_id = ?`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Effort
	for rows.Next() {
		var e model.Effort
		if err := rows.Scan(&e.VisitID, &e.Minutes, &e.DistanceKm, &e.Observers, &e.Method, &e.CoveragePercent, &e.Note); err != nil {
			return nil, err
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

// SaveCovariate 写入访视协变量。
func (s *Store) SaveCovariate(c *model.Covariate) error {
	_, err := s.db.Exec(`INSERT INTO covariates(visit_id, name, value, unit, source, is_missing, degraded, degrade_note)
		VALUES(?,?,?,?,?,?,?,?)`, c.VisitID, c.Name, c.Value, c.Unit, c.Source,
		boolInt(c.IsMissing), boolInt(c.Degraded), c.DegradeNote)
	return err
}

// ListCovariatesByVisit 查询访视协变量列表。
func (s *Store) ListCovariatesByVisit(visitID string) ([]*model.Covariate, error) {
	rows, err := s.db.Query(`SELECT visit_id, name, value, unit, source, is_missing, degraded, degrade_note
		FROM covariates WHERE visit_id = ?`, visitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Covariate
	for rows.Next() {
		var c model.Covariate
		var miss, deg int
		if err := rows.Scan(&c.VisitID, &c.Name, &c.Value, &c.Unit, &c.Source, &miss, &deg, &c.DegradeNote); err != nil {
			return nil, err
		}
		c.IsMissing = miss == 1
		c.Degraded = deg == 1
		out = append(out, &c)
	}
	return out, rows.Err()
}

// ListCovariatesBySite 查询样地全部协变量。
func (s *Store) ListCovariatesBySite(siteID string) ([]*model.Covariate, error) {
	rows, err := s.db.Query(`SELECT c.visit_id, c.name, c.value, c.unit, c.source, c.is_missing, c.degraded, c.degrade_note
		FROM covariates c JOIN visits v ON v.id = c.visit_id WHERE v.site_id = ? ORDER BY c.visit_id`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Covariate
	for rows.Next() {
		var c model.Covariate
		var miss, deg int
		if err := rows.Scan(&c.VisitID, &c.Name, &c.Value, &c.Unit, &c.Source, &miss, &deg, &c.DegradeNote); err != nil {
			return nil, err
		}
		c.IsMissing = miss == 1
		c.Degraded = deg == 1
		out = append(out, &c)
	}
	return out, rows.Err()
}

// CountVisitsByState 统计访视状态分布。
func (s *Store) CountVisitsByState(siteID string) (map[model.VisitState]int, error) {
	q := `SELECT state, COUNT(*) FROM visits`
	var args []any
	if siteID != "" {
		q += ` WHERE site_id = ?`
		args = append(args, siteID)
	}
	q += ` GROUP BY state`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.VisitState]int{}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[model.VisitState(st)] = n
	}
	return out, rows.Err()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
