package assumption

import (
	"context"
	"fmt"

	"task178-occupyreview/internal/model"
)

// checkCovariate 检查「协变量无缺失」假设：
// 缺失协变量必须被显式降级（degraded + degrade_note），
// 静默缺失（未降级）视为违反；全部已降级则降为 warning。
func (s *Service) checkCovariate(ctx context.Context, a *model.Assumption) ([]model.AssumptionCheck, error) {
	covs, err := s.store.ListCovariatesBySite(a.SiteID)
	if err != nil {
		return nil, err
	}
	if len(covs) == 0 {
		return []model.AssumptionCheck{{
			ID: checkID(), AssumptionID: a.ID, CheckName: CheckCovariate,
			Level: model.CheckPass, Detail: "样地无协变量声明，不存在缺失",
			Evidence: "covariates=0", CreatedAt: s.now().UTC(),
		}}, nil
	}
	missing := 0
	missingDegraded := 0
	names := map[string]bool{}
	for _, c := range covs {
		names[c.Name] = true
		if c.IsMissing {
			missing++
			if c.Degraded {
				missingDegraded++
			}
		}
	}
	level := model.CheckPass
	detail := fmt.Sprintf("%d 个协变量，%d 个缺失", len(covs), missing)
	if missing > 0 && missingDegraded == missing {
		level = model.CheckWarning
		detail = fmt.Sprintf("%d 个缺失协变量均已显式降级；缺失将不参与模型，结果需谨慎解释",
			missing)
	} else if missing > 0 {
		level = model.CheckViolation
		detail = fmt.Sprintf("%d 个协变量缺失且未显式降级（静默缺失），违反协变量完整性假设",
			missing-missingDegraded)
	}
	return []model.AssumptionCheck{{
		ID: checkID(), AssumptionID: a.ID, CheckName: CheckCovariate,
		Level: level, Detail: detail,
		Evidence: fmt.Sprintf("covariates=%d missing=%d degraded=%d names=%s",
			len(covs), missing, missingDegraded, keys(names)),
		CreatedAt: s.now().UTC(),
	}}, nil
}
