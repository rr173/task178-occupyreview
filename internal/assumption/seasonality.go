package assumption

import (
	"context"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/site"
)

// checkSeasonality 检查「访视落在季节窗口内」假设：
// 实际观测日期必须落在样地季节窗口内；窗口外的访视视为违反。
// 季节窗口按月-日循环比较、忽略年份，因此支持跨年窗口
// （如冬季 11-01..02-28，start 的月-日可晚于 end 的月-日）。
func (s *Service) checkSeasonality(ctx context.Context, a *model.Assumption) ([]model.AssumptionCheck, error) {
	siteModel, err := s.store.GetSite(a.SiteID)
	if err != nil {
		return nil, err
	}
	visits, err := s.store.ListVisits(a.SiteID, 0)
	if err != nil {
		return nil, err
	}
	if siteModel.SeasonStart == "" || siteModel.SeasonEnd == "" {
		return []model.AssumptionCheck{{
			ID: checkID(), AssumptionID: a.ID, CheckName: CheckSeasonality,
			Level:    model.CheckWarning,
			Detail:   "样地未配置季节窗口，季节假设无法验证",
			Evidence: "season_start= season_end=", CreatedAt: s.now().UTC(),
		}}, nil
	}
	// 提前校验窗口可解析，避免逐条访视重复解析报错。
	if _, err := time.Parse("2006-01-02", siteModel.SeasonStart); err != nil {
		return nil, fmt.Errorf("%w: invalid season window on site", model.ErrInvalidField)
	}
	if _, err := time.Parse("2006-01-02", siteModel.SeasonEnd); err != nil {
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
		if _, err := time.Parse("2006-01-02", date); err != nil {
			continue
		}
		if err := site.ValidateSeasonWindow(siteModel, date); err != nil {
			outside++
			offenders = append(offenders, v.ID)
		}
	}
	level := model.CheckPass
	detail := fmt.Sprintf("%d/%d 个已完成访视落在季节窗口 %s..%s 内",
		checked-outside, checked, siteModel.SeasonStart, siteModel.SeasonEnd)
	if outside > 0 {
		level = model.CheckViolation
		detail = fmt.Sprintf("%d 个访视落在季节窗口 %s..%s 之外，违反季节假设",
			outside, siteModel.SeasonStart, siteModel.SeasonEnd)
	}
	return []model.AssumptionCheck{{
		ID: checkID(), AssumptionID: a.ID, CheckName: CheckSeasonality,
		Level: level, Detail: detail,
		Evidence:  fmt.Sprintf("checked=%d outside=%d window=%s..%s", checked, outside, siteModel.SeasonStart, siteModel.SeasonEnd),
		CreatedAt: s.now().UTC(),
	}}, nil
}
