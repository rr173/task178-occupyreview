package visit

import (
	"testing"

	"task178-occupyreview/internal/model"
)

func TestFingerprintDeterministic(t *testing.T) {
	a := Fingerprint("s1", 1, "2026-05-10", "2026-05-10", "OBS-1", model.ResultDetected)
	b := Fingerprint("s1", 1, "2026-05-10", "2026-05-10", "OBS-1", model.ResultDetected)
	if a != b {
		t.Fatalf("fingerprint not deterministic: %s vs %s", a, b)
	}
	if a == Fingerprint("s1", 1, "2026-05-10", "2026-05-10", "OBS-1", model.ResultUndetected) {
		t.Fatalf("fingerprint must differ by result")
	}
	if a == Fingerprint("s2", 1, "2026-05-10", "2026-05-10", "OBS-1", model.ResultDetected) {
		t.Fatalf("fingerprint must differ by site")
	}
	if len(a) != 64 {
		t.Fatalf("fingerprint length = %d, want 64", len(a))
	}
}

// TestFingerprintObservedDate 验证指纹纳入实际观测日期：
// 修正观测日期后的记录不应与原始计划记录判定为重复。
func TestFingerprintObservedDate(t *testing.T) {
	// 同样地、同轮次、同观察者、同结果：仅观测日期不同 -> 指纹不同。
	obs10 := Fingerprint("s1", 1, "2026-05-10", "2026-05-10", "OBS-1", model.ResultDetected)
	obs12 := Fingerprint("s1", 1, "2026-05-12", "2026-05-10", "OBS-1", model.ResultDetected)
	if obs10 == obs12 {
		t.Fatalf("fingerprint must differ by observed date: %s", obs10)
	}
	// 未观测（observed 为空）时退回计划日期；与计划日期相同的已观测记录等价。
	planOnly := Fingerprint("s1", 1, "", "2026-05-10", "OBS-1", model.ResultDetected)
	obsEqualsPlan := Fingerprint("s1", 1, "2026-05-10", "2026-05-10", "OBS-1", model.ResultDetected)
	if planOnly != obsEqualsPlan {
		t.Fatalf("planned visit must fingerprint as planned date when unobserved")
	}
	// FingerprintForVisit 应与显式调用一致。
	v := &model.Visit{SiteID: "s1", Round: 1, PlannedDate: "2026-05-10", ObservedAt: "2026-05-12", ObserverID: "OBS-1", Result: model.ResultDetected}
	if got := FingerprintForVisit(v); got != obs12 {
		t.Fatalf("FingerprintForVisit mismatch: %s vs %s", got, obs12)
	}
}

func TestEffectiveState(t *testing.T) {
	v := &model.Visit{State: "", Result: model.ResultDetected}
	if got := v.EffectiveState(); got != model.VisitDetected {
		t.Fatalf("effective state = %v, want detected", got)
	}
	v = &model.Visit{State: "", Result: model.ResultUndetected}
	if got := v.EffectiveState(); got != model.VisitUndetected {
		t.Fatalf("effective state = %v, want undetected", got)
	}
	v = &model.Visit{State: model.VisitUnavailable}
	if got := v.EffectiveState(); got != model.VisitUnavailable {
		t.Fatalf("effective state = %v, want unavailable", got)
	}
	// 显式 planned 的访视保持 planned，即使携带 result。
	v = &model.Visit{State: model.VisitPlanned, Result: model.ResultDetected}
	if got := v.EffectiveState(); got != model.VisitPlanned {
		t.Fatalf("effective state = %v, want planned", got)
	}
}

func TestVisitValidate(t *testing.T) {
	good := &model.Visit{SiteID: "s1", Round: 1, PlannedDate: "2026-05-10", Result: model.ResultDetected}
	if err := good.Validate(); err != nil {
		t.Fatalf("good visit rejected: %v", err)
	}
	bad := &model.Visit{SiteID: "s1", Round: 0}
	if err := bad.Validate(); err == nil {
		t.Fatalf("bad round accepted")
	}
	bad2 := &model.Visit{SiteID: "s1", Round: 1, PlannedDate: "2026-13-40"}
	if err := bad2.Validate(); err == nil {
		t.Fatalf("bad date accepted")
	}
}

func TestEffortValidate(t *testing.T) {
	e := &model.Effort{VisitID: "v1", Minutes: -1}
	if err := e.Validate(); err == nil {
		t.Fatalf("negative minutes accepted")
	}
	e2 := &model.Effort{VisitID: "v1", Minutes: 30, CoveragePercent: 120}
	if err := e2.Validate(); err == nil {
		t.Fatalf("coverage > 100 accepted")
	}
}
