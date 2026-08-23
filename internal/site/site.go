// Package site 管理野外调查单元（样地）的生命周期与配置。
package site

import (
	"context"
	"fmt"
	"strings"
	"time"

	"task178-occupyreview/internal/model"
)

// Store 定义样地模块所需的持久化能力。
type Store interface {
	CreateSite(site *model.Site) error
	GetSite(id string) (*model.Site, error)
	GetSiteByCode(code string) (*model.Site, error)
	ListSites() ([]*model.Site, error)
	UpdateSite(site *model.Site) error
	UpdateSiteState(id string, state model.SiteState) error
	CountSitesByState() (map[model.SiteState]int, error)
	ListVisits(siteID string, round int) ([]*model.Visit, error)
}

// Service 提供样地领域操作。
type Service struct {
	store Store
	now   func() time.Time
}

// NewService 构造样地服务。
func NewService(st Store) *Service {
	return &Service{store: st, now: time.Now}
}

// Create 创建样地（初始状态 pending）。
func (s *Service) Create(ctx context.Context, site *model.Site) (*model.Site, error) {
	site.Code = strings.TrimSpace(strings.ToUpper(site.Code))
	if site.Code == "" {
		return nil, model.ErrFieldRequired("code")
	}
	if err := site.Validate(); err != nil {
		return nil, err
	}
	site.ID = newID("site")
	site.State = model.SitePending
	site.CreatedAt = s.now().UTC()
	site.UpdatedAt = site.CreatedAt
	if err := s.store.CreateSite(site); err != nil {
		return nil, err
	}
	return site, nil
}

// Get 查询样地。
func (s *Service) Get(ctx context.Context, id string) (*model.Site, error) {
	return s.store.GetSite(id)
}

// List 列出全部样地。
func (s *Service) List(ctx context.Context) ([]*model.Site, error) {
	return s.store.ListSites()
}

// Update 更新样地可变字段；已封存样地禁止修改。
func (s *Service) Update(ctx context.Context, site *model.Site) error {
	existing, err := s.store.GetSite(site.ID)
	if err != nil {
		return err
	}
	if existing.State == model.SiteSealed {
		return model.ErrPublishedImmutable(model.KindSite, site.ID)
	}
	site.Code = existing.Code
	site.CreatedAt = existing.CreatedAt
	if err := site.Validate(); err != nil {
		return err
	}
	return s.store.UpdateSite(site)
}

// Seal 封存样地：禁止新增访视与修改。
func (s *Service) Seal(ctx context.Context, id string) (*model.Site, error) {
	return s.transition(ctx, id, model.SiteSealed)
}

// Reopen 重新打开样地（从 sealed 回到 surveyable）。
func (s *Service) Reopen(ctx context.Context, id string) (*model.Site, error) {
	site, err := s.store.GetSite(id)
	if err != nil {
		return nil, err
	}
	if site.State != model.SiteSealed {
		return nil, model.ErrStateTransition(site.State, model.SiteSurveyable)
	}
	// sealed -> surveyable 不在标准迁移表内，仅允许显式 reopen 恢复。
	if err := s.store.UpdateSiteState(id, model.SiteSurveyable); err != nil {
		return nil, err
	}
	site.State = model.SiteSurveyable
	return site, nil
}

// transition 执行一次标准状态迁移。
func (s *Service) transition(ctx context.Context, id string, next model.SiteState) (*model.Site, error) {
	site, err := s.store.GetSite(id)
	if err != nil {
		return nil, err
	}
	if !site.CanTransitionTo(next) {
		return nil, model.ErrStateTransition(site.State, next)
	}
	if err := s.store.UpdateSiteState(id, next); err != nil {
		return nil, err
	}
	site.State = next
	site.UpdatedAt = s.now().UTC()
	return site, nil
}

// RefreshState 根据访视数据自动校准样地状态：
//   - 无访视：保持 pending/surveyable
//   - 有效访视不足 min_visits：insufficient
//   - 足够且至少一轮完成：surveyable
//
// sealed 不受影响。
func (s *Service) RefreshState(ctx context.Context, siteID string) (*model.Site, error) {
	site, err := s.store.GetSite(siteID)
	if err != nil {
		return nil, err
	}
	if site.State == model.SiteSealed {
		return site, nil
	}
	visits, err := s.store.ListVisits(siteID, 0)
	if err != nil {
		return nil, err
	}
	valid := 0
	for _, v := range visits {
		if v.Completed() {
			valid++
		}
	}
	target := site.MinVisits
	if valid >= target {
		if site.State != model.SiteSurveyable {
			if err := s.store.UpdateSiteState(siteID, model.SiteSurveyable); err != nil {
				return nil, err
			}
			site.State = model.SiteSurveyable
		}
	} else {
		if site.State != model.SiteInsufficient {
			if err := s.store.UpdateSiteState(siteID, model.SiteInsufficient); err != nil {
				return nil, err
			}
			site.State = model.SiteInsufficient
		}
	}
	site.UpdatedAt = s.now().UTC()
	return site, nil
}

// Stats 返回样地状态统计。
func (s *Service) Stats(ctx context.Context) (map[model.SiteState]int, error) {
	return s.store.CountSitesByState()
}

// ValidateSeasonWindow 判断日期是否落在样地季节窗口内。
// 窗口按月-日循环比较、忽略年份，因此支持跨年季节窗口
// （如冬季 11-01..02-28，start 的月-日可晚于 end 的月-日）。
// 边界语义：排除 start 当日、包含 end 当日，与历史行为一致。
func ValidateSeasonWindow(site *model.Site, date string) error {
	if site.SeasonStart == "" || site.SeasonEnd == "" {
		return nil // 未配置窗口不检查
	}
	ok, err := dateInSeasonWindow(date, site.SeasonStart, site.SeasonEnd)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: visit date %s outside season window %s..%s",
			model.ErrInvalidField, date, site.SeasonStart, site.SeasonEnd)
	}
	return nil
}

// dateInSeasonWindow 判断 date 是否落在 start..end 季节窗口内。
// 三者均为 YYYY-MM-DD；比较按年内日序（YearDay）进行，忽略年份，
// 使同一自然年的循环窗口每年生效。start 的月-日可晚于 end 的月-日，
// 表示跨年窗口（start..年末 ∪ 年初..end）。
func dateInSeasonWindow(date, start, end string) (bool, error) {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return false, fmt.Errorf("%w: date %s", model.ErrInvalidField, date)
	}
	s, err := time.Parse("2006-01-02", start)
	if err != nil {
		return false, fmt.Errorf("%w: season_start %s", model.ErrInvalidField, start)
	}
	e, err := time.Parse("2006-01-02", end)
	if err != nil {
		return false, fmt.Errorf("%w: season_end %s", model.ErrInvalidField, end)
	}
	dy, sy, ey := d.YearDay(), s.YearDay(), e.YearDay()
	switch {
	case sy < ey:
		// 同年窗口：排除 start、包含 end。
		return dy > sy && dy <= ey, nil
	case sy > ey:
		// 跨年窗口：start..年末 ∪ 年初..end。
		return dy > sy || dy <= ey, nil
	default:
		// start 与 end 同日：窗口覆盖全年。
		return true, nil
	}
}
