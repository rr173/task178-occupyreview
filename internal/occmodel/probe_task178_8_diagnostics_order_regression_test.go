package occmodel_test

import "testing"
import "task178-occupyreview/internal/occmodel"

func TestBug08_DiagnosticsAreStableBySiteID(t *testing.T) {
	h := []occmodel.Hist{{SiteID: "site-b", K: 2, D: 1}, {SiteID: "site-a", K: 2, D: 0}}
	r := &occmodel.Result{Psi: 0.7, P: 0.5, LogLik: -2}
	d, err := occmodel.BuildDiagnostics(h, r)
	if err != nil { t.Fatal(err) }
	if len(d.Items) != 2 || d.Items[0].SiteID != "site-a" || d.Items[1].SiteID != "site-b" {
		t.Fatalf("diagnostics order = %+v, want site-a then site-b", d.Items)
	}
}
