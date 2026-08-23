package assumption

import (
	"testing"

	"task178-occupyreview/internal/model"
)

func TestAssumptionStateTransitions(t *testing.T) {
	a := &model.Assumption{State: model.AssumptionDraft}
	if !a.CanTransitionTo(model.AssumptionFittable) {
		t.Fatalf("draft -> fittable should be allowed")
	}
	if a.CanTransitionTo(model.AssumptionApproved) {
		t.Fatalf("draft -> approved should be forbidden")
	}
	a.State = model.AssumptionApproved
	if !a.CanTransitionTo(model.AssumptionDeprecated) {
		t.Fatalf("approved -> deprecated should be allowed")
	}
	if a.CanTransitionTo(model.AssumptionFittable) {
		t.Fatalf("approved -> fittable should be forbidden")
	}
}

// TestAssumptionSameStateIdempotent 验证相同状态迁移被视为合法（幂等），
// 与 Site/Run 状态机一致：重复 Approve/Deprecate 不应被错误拒绝。
func TestAssumptionSameStateIdempotent(t *testing.T) {
	states := []model.AssumptionState{
		model.AssumptionDraft,
		model.AssumptionFittable,
		model.AssumptionViolated,
		model.AssumptionApproved,
		model.AssumptionDeprecated,
	}
	for _, st := range states {
		a := &model.Assumption{State: st}
		if !a.CanTransitionTo(st) {
			t.Fatalf("state %s -> same should be allowed (idempotent)", st)
		}
	}
}


func TestSeverityRank(t *testing.T) {
	if model.SeverityRank(model.CheckViolation) <= model.SeverityRank(model.CheckWarning) {
		t.Fatalf("violation must rank above warning")
	}
	if model.SeverityRank(model.CheckWarning) <= model.SeverityRank(model.CheckPass) {
		t.Fatalf("warning must rank above pass")
	}
}

func TestCheckResultFail(t *testing.T) {
	ok := &model.CheckResult{Level: model.CheckWarning}
	if ok.Fail() {
		t.Fatalf("warning should not fail")
	}
	bad := &model.CheckResult{Level: model.CheckViolation}
	if !bad.Fail() {
		t.Fatalf("violation should fail")
	}
}
