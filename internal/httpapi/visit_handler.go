package httpapi

import (
	"net/http"
	"strconv"

	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/visit"
)

type createVisitRequest struct {
	Visit      model.Visit          `json:"visit"`
	Effort     *model.Effort        `json:"effort,omitempty"`
	Covariates []*model.Covariate   `json:"covariates,omitempty"`
}

func (s *Server) handleCreateVisit(w http.ResponseWriter, r *http.Request) {
	var req createVisitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	v, err := s.svc.Visits.Create(r.Context(), &req.Visit, req.Effort, req.Covariates)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

type importRequest struct {
	Source string                `json:"source"`
	Items  []visit.ImportItem    `json:"items"`
}

func (s *Server) handleImportVisits(w http.ResponseWriter, r *http.Request) {
	var req importRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Source == "" {
		req.Source = "api"
	}
	ev, err := s.svc.Visits.Import(r.Context(), req.Source, req.Items)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ev)
}

func (s *Server) handleListVisits(w http.ResponseWriter, r *http.Request) {
	siteID := r.URL.Query().Get("site_id")
	round, _ := strconv.Atoi(r.URL.Query().Get("round"))
	visits, err := s.svc.Store.ListVisits(siteID, round)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, visits)
}

func (s *Server) handleGetVisit(w http.ResponseWriter, r *http.Request) {
	v, err := s.svc.Store.GetVisit(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

type completeVisitRequest struct {
	ObservedAt string                `json:"observed_at"`
	Result     model.DetectionResult `json:"result"`
}

func (s *Server) handleCompleteVisit(w http.ResponseWriter, r *http.Request) {
	var req completeVisitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	v, err := s.svc.Visits.CompleteVisit(r.Context(), r.PathValue("id"), req.ObservedAt, req.Result)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

type unavailableRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) handleMarkUnavailable(w http.ResponseWriter, r *http.Request) {
	var req unavailableRequest
	_ = decodeJSON(r, &req)
	v, err := s.svc.Visits.MarkUnavailable(r.Context(), r.PathValue("id"), req.Reason)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
