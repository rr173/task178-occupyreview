package occmodel_test

import (
	"testing"
	"task178-occupyreview/internal/occmodel"
)

func TestBug06_BootstrapSEKeepsValidReplicates(t *testing.T) {
	h := []occmodel.Hist{{K: 5, D: 3}, {K: 5, D: 2}, {K: 5, D: 0}, {K: 5, D: 1}}
	psiSE, pSE := occmodel.BootstrapSE(h, 0.6, 0.4, 42, 20)
	if psiSE <= 0 || pSE <= 0 {
		t.Fatalf("bootstrap standard errors must be positive, got psi=%v p=%v", psiSE, pSE)
	}
}
