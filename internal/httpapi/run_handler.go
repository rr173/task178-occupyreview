package httpapi

import (
	"net/http"
	"strconv"

	"task178-occupyreview/internal/model"
)

type createRunRequest struct {
	AssumptionID string `json:"assumption_id"`
	SiteID       string `json:"site_id"`
	Label        string `json:"label"`
	Seed         int64  `json:"seed"`
}

func (s *Server) handleCreateRun(w http.ResponseWriter, r *http.Request) {
	var req createRunRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	run, err := s.svc.CreateRun(r.Context(), req.AssumptionID, req.SiteID, req.Label, req.Seed)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, run)
}

func (s *Server) handleListRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := s.svc.Store.ListRuns(r.URL.Query().Get("site_id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, runs)
}

func (s *Server) handleGetRun(w http.ResponseWriter, r *http.Request) {
	run, err := s.svc.Store.GetRun(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) handleFitRun(w http.ResponseWriter, r *http.Request) {
	summary, err := s.svc.FitPipeline(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"run_id": r.PathValue("id"), "fit_summary": summary})
}

func (s *Server) handleRunDiagnostics(w http.ResponseWriter, r *http.Request) {
	diag, err := s.svc.DiagnosticsForRun(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, diag)
}

type rejectRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) handleRejectRun(w http.ResponseWriter, r *http.Request) {
	var req rejectRequest
	_ = decodeJSON(r, &req)
	run, err := s.svc.RejectRun(r.Context(), r.PathValue("id"), req.Reason)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) handlePublishRun(w http.ResponseWriter, r *http.Request) {
	snap, err := s.svc.Review.Publish(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleListPublished(w http.ResponseWriter, r *http.Request) {
	snaps, err := s.svc.Review.ListPublished(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, snaps)
}

func (s *Server) handleCompareRuns(w http.ResponseWriter, r *http.Request) {
	cmp, err := s.svc.CompareRuns(r.Context(), r.PathValue("id"), r.PathValue("other"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cmp)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	siteCounts, err := s.svc.Sites.Stats(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	visitCounts, err := s.svc.Store.CountVisitsByState("")
	if err != nil {
		writeErr(w, err)
		return
	}
	runs, err := s.svc.Store.ListRuns("")
	if err != nil {
		writeErr(w, err)
		return
	}
	runStates := map[model.RunState]int{}
	for _, run := range runs {
		runStates[run.State]++
	}
	snaps, err := s.svc.Review.ListPublished(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sites":    siteCounts,
		"visits":   visitCounts,
		"runs":     runStates,
		"published": len(snaps),
	})
}

// seedFromQuery 解析可选 seed 查询参数。
func seedFromQuery(r *http.Request, def int64) int64 {
	if raw := r.URL.Query().Get("seed"); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
			return v
		}
	}
	return def
}
