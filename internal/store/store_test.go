package store

import (
	"path/filepath"
	"testing"

	"task178-occupyreview/internal/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestMigrateAndMeta(t *testing.T) {
	st := newTestStore(t)
	if err := st.SetMeta("k", "v"); err != nil {
		t.Fatalf("set meta: %v", err)
	}
	v, err := st.GetMeta("k")
	if err != nil || v != "v" {
		t.Fatalf("get meta: %q %v", v, err)
	}
	n, err := st.CountTable("meta")
	if err != nil || n != 1 {
		t.Fatalf("count meta: %d %v", n, err)
	}
}

func TestSiteCRUDAndDuplicate(t *testing.T) {
	st := newTestStore(t)
	site := &model.Site{
		ID: "s1", Code: "S1", Name: "样地一", Latitude: 30, Longitude: 120,
		MinVisits: 3, TargetRounds: 2,
	}
	if err := st.CreateSite(site); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := st.CreateSite(site); err == nil {
		t.Fatalf("expected duplicate error")
	}
	got, err := st.GetSite("s1")
	if err != nil || got.Code != "S1" {
		t.Fatalf("get: %v %v", got, err)
	}
	if _, err := st.GetSite("nope"); err == nil {
		t.Fatalf("expected not found")
	}
	if err := st.UpdateSiteState("s1", model.SiteSurveyable); err != nil {
		t.Fatalf("update state: %v", err)
	}
}

func TestVisitFingerprintUnique(t *testing.T) {
	st := newTestStore(t)
	site := &model.Site{ID: "s1", Code: "S1", Name: "样地一", Latitude: 30, Longitude: 120, MinVisits: 2}
	if err := st.CreateSite(site); err != nil {
		t.Fatalf("create site: %v", err)
	}
	v1 := &model.Visit{ID: "v1", SiteID: "s1", Round: 1, ObserverID: "o1", Result: model.ResultDetected, Fingerprint: "fp1"}
	if err := st.CreateVisit(v1); err != nil {
		t.Fatalf("create visit: %v", err)
	}
	v2 := &model.Visit{ID: "v2", SiteID: "s1", Round: 1, ObserverID: "o1", Result: model.ResultDetected, Fingerprint: "fp1"}
	if err := st.CreateVisit(v2); err == nil {
		t.Fatalf("expected duplicate fingerprint error")
	}
}

func TestEffortAndCovariatePersistence(t *testing.T) {
	st := newTestStore(t)
	site := &model.Site{ID: "s1", Code: "S1", Name: "样地一", Latitude: 30, Longitude: 120, MinVisits: 2}
	_ = st.CreateSite(site)
	_ = st.CreateVisit(&model.Visit{ID: "v1", SiteID: "s1", Round: 1, ObserverID: "o1", Fingerprint: "fp1"})
	eff := &model.Effort{VisitID: "v1", Minutes: 60, DistanceKm: 2.0, Observers: 2}
	if err := st.SaveEffort(eff); err != nil {
		t.Fatalf("save effort: %v", err)
	}
	got, err := st.GetEffort("v1")
	if err != nil || got.Minutes != 60 {
		t.Fatalf("get effort: %+v %v", got, err)
	}
	cov := &model.Covariate{VisitID: "v1", Name: "temp", Value: 21.5, IsMissing: true, Degraded: true}
	if err := st.SaveCovariate(cov); err != nil {
		t.Fatalf("save covariate: %v", err)
	}
	covs, err := st.ListCovariatesByVisit("v1")
	if err != nil || len(covs) != 1 || !covs[0].IsMissing || !covs[0].Degraded {
		t.Fatalf("list covariates: %+v %v", covs, err)
	}
}

func TestRunInputSetAndExclusion(t *testing.T) {
	st := newTestStore(t)
	_ = st.CreateSite(&model.Site{ID: "s1", Code: "S1", Name: "样地一", Latitude: 30, Longitude: 120, MinVisits: 2})
	_ = st.CreateAssumption(&model.Assumption{ID: "a1", SiteID: "s1", Name: "假设一", Version: 1})
	_ = st.CreateRun(&model.ModelRun{ID: "r1", AssumptionID: "a1", SiteID: "s1", Seed: 1})
	_ = st.CreateVisit(&model.Visit{ID: "v1", SiteID: "s1", Round: 1, ObserverID: "o1", Fingerprint: "fp1"})
	_ = st.CreateVisit(&model.Visit{ID: "v2", SiteID: "s1", Round: 2, ObserverID: "o1", Fingerprint: "fp2"})

	if err := st.ReplaceInputSet("r1", "set1", []string{"v1", "v2"}); err != nil {
		t.Fatalf("replace input set: %v", err)
	}
	ids, err := st.GetRunInputVisitIDs("r1")
	if err != nil || len(ids) != 2 {
		t.Fatalf("get input ids: %v %v", ids, err)
	}
	if err := st.SetRunFitting("r1"); err != nil {
		t.Fatalf("set fitting: %v", err)
	}
	if err := st.SetRunFitting("r1"); err == nil {
		t.Fatalf("expected conflict on double fitting")
	}
	_ = st.CreateExclusion(&model.ExclusionDecision{ID: "e1", RunID: "r1", VisitID: "v1"})
	_ = st.MarkExclusionApplied("e1")
	n, err := st.CountAppliedExclusions("r1")
	if err != nil || n != 1 {
		t.Fatalf("count applied exclusions: %d %v", n, err)
	}
}

func TestPublishSnapshotRoundtrip(t *testing.T) {
	st := newTestStore(t)
	_ = st.CreateSite(&model.Site{ID: "s1", Code: "S1", Name: "样地一", Latitude: 30, Longitude: 120, MinVisits: 2})
	_ = st.CreateAssumption(&model.Assumption{ID: "a1", SiteID: "s1", Name: "假设一", Version: 1})
	_ = st.CreateRun(&model.ModelRun{ID: "r1", AssumptionID: "a1", SiteID: "s1", Seed: 9})
	snap := &model.PublishSnapshot{
		RunID: "r1", InputSetID: "set1", AssumptionID: "a1", SiteID: "s1",
		Seed: 9, FitSummary: "{}", ExclusionIDs: "e1", VisitIDs: "v1",
	}
	if err := st.SavePublishSnapshot(snap); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}
	got, err := st.GetPublishSnapshot("r1")
	if err != nil || got.InputSetID != "set1" || got.Seed != 9 {
		t.Fatalf("get snapshot: %+v %v", got, err)
	}
}
