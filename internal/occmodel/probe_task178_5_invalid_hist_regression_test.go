package occmodel_test

import (
	"testing"
	"task178-occupyreview/internal/occmodel"
)

func TestBug05_InvalidHistogramRejected(t *testing.T) {
	if _, err := occmodel.Estimate([]occmodel.Hist{{SiteID: "a", K: 2, D: 3}, {SiteID: "b", K: 2, D: 0}}); err == nil {
		t.Fatal("histogram with detections greater than visits must be rejected")
	}
}
