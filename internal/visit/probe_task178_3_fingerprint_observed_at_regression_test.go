package visit_test

import (
	"testing"
	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/visit"
)

func TestBug03_FingerprintIncludesObservedAt(t *testing.T) {
	a := &model.Visit{SiteID: "s1", Round: 1, PlannedDate: "2026-05-01", ObservedAt: "2026-05-02", ObserverID: "obs", Result: model.ResultDetected}
	b := *a
	b.ObservedAt = "2026-05-03"
	if visit.FingerprintForVisit(a) == visit.FingerprintForVisit(&b) {
		t.Fatal("corrected observed date must produce a distinct import fingerprint")
	}
}
