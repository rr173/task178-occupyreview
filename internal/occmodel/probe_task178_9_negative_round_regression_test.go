package occmodel_test

import (
	"math"
	"testing"
	"task178-occupyreview/internal/occmodel"
)

func TestBug09_NegativeComparisonRounding(t *testing.T) {
	base := &occmodel.Result{Psi: 0.5, P: 0.5}
	other := &occmodel.Result{Psi: 0.37655, P: 0.5}
	m := occmodel.Compare(base, other, "base", "other", 1, 0)
	if got, ok := m["delta_psi"].(float64); !ok || math.Abs(got-(-0.1235)) > 1e-9 {
		t.Fatalf("delta_psi = %v, want -0.1235", m["delta_psi"])
	}
}
