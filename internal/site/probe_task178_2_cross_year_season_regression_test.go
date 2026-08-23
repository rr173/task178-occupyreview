package site_test

import (
	"testing"
	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/site"
)

func TestBug02_CrossYearSeasonWindow(t *testing.T) {
	s := &model.Site{Code: "X", Latitude: 1, Longitude: 1, MinVisits: 1, TargetRounds: 1,
		SeasonStart: "2026-11-01", SeasonEnd: "2026-02-28"}
	if err := s.Validate(); err != nil {
		t.Fatalf("cross-year season window should validate: %v", err)
	}
	if err := site.ValidateSeasonWindow(s, "2026-01-15"); err != nil {
		t.Fatalf("date inside cross-year window rejected: %v", err)
	}
}
