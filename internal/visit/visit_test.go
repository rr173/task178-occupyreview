package visit

import (
	"testing"

	"task178-occupyreview/internal/model"
)

func TestFingerprintDeterministic(t *testing.T) {
	a := Fingerprint("s1", 1, "2026-05-10", "OBS-1", model.ResultDetected)
	b := Fingerprint("s1", 1, "2026-05-10", "OBS-1", model.ResultDetected)
	if a != b {
		t.Fatalf("fingerprint not deterministic: %s vs %s", a, b)
	}
	if a == Fingerprint("s1", 1, "2026-05-10", "OBS-1", model.ResultUndetected) {
		t.Fatalf("fingerprint must differ by result")
	}
	if a == Fingerprint("s2", 1, "2026-05-10", "OBS-1", model.ResultDetected) {
		t.Fatalf("fingerprint must differ by site")
	}
	if len(a) != 64 {
		t.Fatalf("fingerprint length = %d, want 64", len(a))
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
