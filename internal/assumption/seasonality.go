package assumption

import (
	"context"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

// checkSeasonality 检查「访视落在季节窗口内」假设：
// 实际观测日期必须落在样地季节窗口内；窗口外的访视视为违反。
func (s *Service) checkSeasonality(ctx context.Context, a *model.Assumption) ([]model.AssumptionCheck, error) {
	site, err := s.store.GetSite(a.SiteID)
	if err != nil {
		return nil, err
	}
	visits, err := s.store.ListVisits(a.SiteID, 0)
	if err != nil {
		return nil, err
	}
	if site.SeasonStart == "" || site.SeasonEnd == "" {
		return []model.AssumptionCheck{{
			ID: checkID(), AssumptionID: a.ID, CheckName: CheckSeasonality,
			Level:    model.CheckWarning,
			Detail:   "样地未配置季节窗口，季节假设无法验证",
			Evidence: "season_start= season_end=", CreatedAt: s.now().UTC(),
		}}, nil
	}
	start, err1 := time.Parse("2006-01-02", site.SeasonStart)
	end, err2 := time.Parse("2006-01-02", site.SeasonEnd)
	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("%w: invalid season window on site", model.ErrInvalidField)
	}
	outside := 0
	checked := 0
	var offenders []string
	for _, v := range visits {
		if !v.Completed() {
			continue
		}
		checked++
		date := v.ObservedAt
		if date == "" {
			date = v.PlannedDate
		}
		d, err := time.Parse("2006-01-02", date)
		if err != nil {
			continue
		}
		if !d.After(start) || d.After(end) {
			outside++
			offenders = append(offenders, v.ID)
		}
	}
	level := model.CheckPass
	detail := fmt.Sprintf("%d/%d 个已完成访视落在季节窗口 %s..%s 内",
		checked-outside, checked, site.SeasonStart, site.SeasonEnd)
	if outside > 0 {
		level = model.CheckViolation
		detail = fmt.Sprintf("%d 个访视落在季节窗口 %s..%s 之外，违反季节假设",
			outside, site.SeasonStart, site.SeasonEnd)
	}
	return []model.AssumptionCheck{{
		ID: checkID(), AssumptionID: a.ID, CheckName: CheckSeasonality,
		Level: level, Detail: detail,
		Evidence:  fmt.Sprintf("checked=%d outside=%d window=%s..%s", checked, outside, site.SeasonStart, site.SeasonEnd),
		CreatedAt: s.now().UTC(),
	}}, nil
}
