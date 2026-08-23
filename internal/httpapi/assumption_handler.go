package httpapi

import (
	"net/http"

	"task178-occupyreview/internal/model"
)

func (s *Server) handleCreateAssumption(w http.ResponseWriter, r *http.Request) {
	var a model.Assumption
	if err := decodeJSON(r, &a); err != nil {
		writeErr(w, err)
		return
	}
	created, err := s.svc.Assumptions.Create(r.Context(), &a)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleListAssumptions(w http.ResponseWriter, r *http.Request) {
	list, err := s.svc.Assumptions.List(r.Context(), r.URL.Query().Get("site_id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetAssumption(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.Assumptions.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleRunChecks(w http.ResponseWriter, r *http.Request) {
	res, err := s.svc.Assumptions.RunChecks(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListChecks(w http.ResponseWriter, r *http.Request) {
	checks, err := s.svc.Assumptions.Checks(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, checks)
}

func (s *Server) handleApproveAssumption(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.Assumptions.Approve(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleDeprecateAssumption(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.Assumptions.Deprecate(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}
