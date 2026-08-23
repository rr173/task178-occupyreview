package assumption

import (
	"context"
	"fmt"
	"math"

	"task178-occupyreview/internal/model"
)

// constancyThreshold 轮次间检测率最大允许偏差：超过则判定违反恒定检测假设。
const constancyThreshold = 0.20

// minSitesForConstancy 少于该样地数时不做轮次间比较（数据不足 -> warning）。
const minSitesForConstancy = 2

// checkConstancy 检查「检测概率恒定」假设：
// 比较各轮次的观测检测率，若任一轮次与总体检测率偏差超过阈值，标记违反。
// 数据不足（仅一轮）时降级为 warning。
func (s *Service) checkConstancy(ctx context.Context, a *model.Assumption) ([]model.AssumptionCheck, error) {
	visits, err := s.store.ListVisits(a.SiteID, 0)
	if err != nil {
		return nil, err
	}
	roundDetected := map[int]int{}
	roundTotal := map[int]int{}
	valid := 0
	detected := 0
	for _, v := range visits {
		if !v.Completed() {
			continue
		}
		valid++
		roundTotal[v.Round]++
		if v.IsDetected() {
			detected++
			roundDetected[v.Round]++
		}
	}
	if valid == 0 {
		return []model.AssumptionCheck{{
			ID: checkID(), AssumptionID: a.ID, CheckName: CheckConstancy,
			Level: model.CheckViolation, Detail: "无任何已完成访视，无法评估检测概率恒定假设",
			Evidence: "completed=0", CreatedAt: s.now().UTC(),
		}}, nil
	}
	overall := float64(detected) / float64(valid)
	rounds := make([]int, 0, len(roundTotal))
	for r := range roundTotal {
		rounds = append(rounds, r)
	}
	if len(rounds) < minSitesForConstancy {
		return []model.AssumptionCheck{{
			ID: checkID(), AssumptionID: a.ID, CheckName: CheckConstancy,
			Level: model.CheckWarning,
			Detail: fmt.Sprintf("仅 %d 个轮次，轮次间检测率比较的证据不足，按恒定处理",
				len(rounds)),
			Evidence: fmt.Sprintf("rounds=%d overall_rate=%.3f", len(rounds), overall),
			CreatedAt: s.now().UTC(),
		}}, nil
	}
	var worstDelta float64
	var worstRound int
	var evidenceParts []string
	for _, r := range rounds {
		rate := 0.0
		if roundTotal[r] > 0 {
			rate = float64(roundDetected[r]) / float64(roundTotal[r])
		}
		delta := math.Abs(rate - overall)
		if delta > worstDelta {
			worstDelta = delta
			worstRound = r
		}
		evidenceParts = append(evidenceParts, fmt.Sprintf("r%d=%.3f", r, rate))
	}
	level := model.CheckPass
	detail := fmt.Sprintf("各轮次检测率偏差最大 %.3f（第 %d 轮），总体检测率 %.3f",
		worstDelta, worstRound, overall)
	if worstDelta > constancyThreshold {
		level = model.CheckViolation
		detail = fmt.Sprintf("第 %d 轮检测率与总体偏差 %.3f 超过阈值 %.3f，恒定检测假设可能不成立",
			worstRound, worstDelta, constancyThreshold)
	}
	return []model.AssumptionCheck{{
		ID: checkID(), AssumptionID: a.ID, CheckName: CheckConstancy,
		Level: level, Detail: detail,
		Evidence: fmt.Sprintf("overall=%.3f delta=%.3f %s", overall, worstDelta, join(evidenceParts, " ")),
		CreatedAt: s.now().UTC(),
	}}, nil
}
