package visit_test

import (
	"context"
	"path/filepath"
	"testing"
	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/site"
	"task178-occupyreview/internal/store"
	"task178-occupyreview/internal/visit"
)

func TestBug04_CompletionRequiresObservedDate(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil { t.Fatal(err) }
	defer st.Close()
	s, err := site.NewService(st).Create(context.Background(), &model.Site{Code: "S", Latitude: 1, Longitude: 1, MinVisits: 1, TargetRounds: 1})
	if err != nil { t.Fatal(err) }
	v, err := visit.NewService(st).Create(context.Background(), &model.Visit{SiteID: s.ID, Round: 1, PlannedDate: "2026-05-01", State: model.VisitPlanned, Result: model.ResultUndetected}, nil, nil)
	if err != nil { t.Fatal(err) }
	if _, err := visit.NewService(st).CompleteVisit(context.Background(), v.ID, "", model.ResultDetected); err == nil {
		t.Fatal("completion without observed date must be rejected")
	}
}
