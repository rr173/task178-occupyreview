package assumption

import (
	"context"
	"fmt"

	"task178-occupyreview/internal/model"
)

// minObserverCoverRounds 观察者覆盖充分所需的最少不同观察者数（同轮次内）。
const minObserverCoverRounds = 1

// maxAnonymousRate 匿名（无 observer_id）访视允许比例，超过则观察者覆盖不足。
const maxAnonymousRate = 0.5

// checkCoverage 检查「观察者覆盖充分」假设：
// 每个样地至少由 1 位具名观察者执行；匿名访视比例过高或完全匿名视为违反。
func (s *Service) checkCoverage(ctx context.Context, a *model.Assumption) ([]model.AssumptionCheck, error) {
	visits, err := s.store.ListVisits(a.SiteID, 0)
	if err != nil {
		return nil, err
	}
	named := map[string]bool{}
	anonymous := 0
	completed := 0
	for _, v := range visits {
		if !v.Completed() {
			continue
		}
		completed++
		if v.ObserverID == "" {
			anonymous++
			continue
		}
		named[v.ObserverID] = true
	}
	if completed == 0 {
		return []model.AssumptionCheck{{
			ID: checkID(), AssumptionID: a.ID, CheckName: CheckCoverage,
			Level: model.CheckViolation, Detail: "无已完成访视，无法确认观察者覆盖",
			Evidence: "completed=0", CreatedAt: s.now().UTC(),
		}}, nil
	}
	anonymousRate := float64(anonymous) / float64(completed)
	level := model.CheckPass
	detail := fmt.Sprintf("观察者覆盖：%d 位具名观察者，匿名比例 %.1f%%",
		len(named), anonymousRate*100)
	if anonymousRate > maxAnonymousRate {
		level = model.CheckViolation
		detail = fmt.Sprintf("匿名访视比例 %.1f%% 超过阈值 %.0f%%，观察者覆盖不足",
			anonymousRate*100, maxAnonymousRate*100)
	}
	return []model.AssumptionCheck{{
		ID: checkID(), AssumptionID: a.ID, CheckName: CheckCoverage,
		Level: level, Detail: detail,
		Evidence: fmt.Sprintf("named=%d anonymous=%d completed=%d", len(named), anonymous, completed),
		CreatedAt: s.now().UTC(),
	}}, nil
}
