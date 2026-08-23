package httpapi

import (
	"net/http"
)

type createExclusionRequest struct {
	RunID   string `json:"run_id"`
	VisitID string `json:"visit_id"`
	Reason  string `json:"reason"`
	Note    string `json:"note"`
}

func (s *Server) handleCreateExclusion(w http.ResponseWriter, r *http.Request) {
	var req createExclusionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	e, err := s.svc.Review.CreateExclusion(r.Context(), req.RunID, req.VisitID, req.Reason, req.Note)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) handleListExclusions(w http.ResponseWriter, r *http.Request) {
	list, err := s.svc.Store.ListExclusions(r.URL.Query().Get("run_id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleDeleteExclusion(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.Review.DeleteExclusion(r.Context(), r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleApplyExclusions(w http.ResponseWriter, r *http.Request) {
	run, err := s.svc.Review.ApplyExclusions(r.Context(), r.PathValue("runID"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}
