package occmodel_test

import (
	"testing"
	"task178-occupyreview/internal/occmodel"
)

func TestBug07_EstimateReportsConvergence(t *testing.T) {
	h := []occmodel.Hist{{K: 5, D: 3}, {K: 5, D: 2}, {K: 5, D: 0}, {K: 5, D: 1}}
	r, err := occmodel.Estimate(h)
	if err != nil { t.Fatal(err) }
	if !r.Converged { t.Fatal("finite optimum must be reported as converged") }
}
