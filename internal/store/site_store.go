package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

const siteCols = `id, code, name, latitude, longitude, region, habitat,
	season_start, season_end, min_visits, target_rounds, boundary_area,
	boundary_note, state, created_at, updated_at`

func scanSite(row interface{ Scan(...any) error }) (*model.Site, error) {
	var s model.Site
	var lat, lng, area float64
	var minV, rounds int
	var createdAt, updatedAt string
	if err := row.Scan(&s.ID, &s.Code, &s.Name, &lat, &lng, &s.Region, &s.Habitat,
		&s.SeasonStart, &s.SeasonEnd, &minV, &rounds, &area, &s.BoundaryNote,
		&s.State, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	s.Latitude = lat
	s.Longitude = lng
	s.BoundaryArea = area
	s.MinVisits = minV
	s.TargetRounds = rounds
	s.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	s.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	return &s, nil
}

// CreateSite 插入样地；code 冲突返回 ErrDuplicate。
func (s *Store) CreateSite(site *model.Site) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if site.CreatedAt.IsZero() {
		site.CreatedAt = time.Now().UTC()
	}
	site.UpdatedAt = site.CreatedAt
	_, err := s.db.Exec(`INSERT INTO sites(`+siteCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		site.ID, site.Code, site.Name, site.Latitude, site.Longitude, site.Region, site.Habitat,
		site.SeasonStart, site.SeasonEnd, site.MinVisits, site.TargetRounds, site.BoundaryArea,
		site.BoundaryNote, site.State, site.CreatedAt.Format(time.RFC3339), now)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("%w: site code %s", model.ErrDuplicate, site.Code)
		}
		return err
	}
	return nil
}

// GetSite 按 ID 查询样地。
func (s *Store) GetSite(id string) (*model.Site, error) {
	row := s.db.QueryRow(`SELECT `+siteCols+` FROM sites WHERE id = ?`, id)
	site, err := scanSite(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: site %s", model.ErrNotFound, id)
	}
	return site, err
}

// GetSiteByCode 按编号查询样地。
func (s *Store) GetSiteByCode(code string) (*model.Site, error) {
	row := s.db.QueryRow(`SELECT `+siteCols+` FROM sites WHERE code = ?`, code)
	site, err := scanSite(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: site code %s", model.ErrNotFound, code)
	}
	return site, err
}

// ListSites 列出全部样地，按创建时间排序。
func (s *Store) ListSites() ([]*model.Site, error) {
	rows, err := s.db.Query(`SELECT ` + siteCols + ` FROM sites ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Site
	for rows.Next() {
		site, err := scanSite(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, site)
	}
	return out, rows.Err()
}

// UpdateSite 更新样地可变字段；不更新 ID/Code/CreatedAt。
func (s *Store) UpdateSite(site *model.Site) error {
	site.UpdatedAt = time.Now().UTC()
	_, err := s.db.Exec(`UPDATE sites SET name=?, latitude=?, longitude=?, region=?, habitat=?,
		season_start=?, season_end=?, min_visits=?, target_rounds=?, boundary_area=?,
		boundary_note=?, state=?, updated_at=? WHERE id=?`,
		site.Name, site.Latitude, site.Longitude, site.Region, site.Habitat,
		site.SeasonStart, site.SeasonEnd, site.MinVisits, site.TargetRounds, site.BoundaryArea,
		site.BoundaryNote, site.State, site.UpdatedAt.Format(time.RFC3339), site.ID)
	return err
}

// UpdateSiteState 仅更新样地状态（原子状态迁移）。
func (s *Store) UpdateSiteState(id string, state model.SiteState) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`UPDATE sites SET state=?, updated_at=? WHERE id=?`, string(state), now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: site %s", model.ErrNotFound, id)
	}
	return nil
}

// CountSitesByState 统计各状态样地数量。
func (s *Store) CountSitesByState() (map[model.SiteState]int, error) {
	rows, err := s.db.Query(`SELECT state, COUNT(*) FROM sites GROUP BY state`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.SiteState]int{}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[model.SiteState(st)] = n
	}
	return out, rows.Err()
}
