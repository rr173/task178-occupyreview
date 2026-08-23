package httpapi

import (
	"net/http"

	"task178-occupyreview/internal/model"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.Health(r.Context()))
}

func (s *Server) handleCreateSite(w http.ResponseWriter, r *http.Request) {
	var site model.Site
	if err := decodeJSON(r, &site); err != nil {
		writeErr(w, err)
		return
	}
	created, err := s.svc.Sites.Create(r.Context(), &site)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleListSites(w http.ResponseWriter, r *http.Request) {
	sites, err := s.svc.Sites.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sites)
}

func (s *Server) handleGetSite(w http.ResponseWriter, r *http.Request) {
	site, err := s.svc.Sites.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, site)
}

func (s *Server) handleUpdateSite(w http.ResponseWriter, r *http.Request) {
	var site model.Site
	if err := decodeJSON(r, &site); err != nil {
		writeErr(w, err)
		return
	}
	site.ID = r.PathValue("id")
	if err := s.svc.Sites.Update(r.Context(), &site); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, site)
}

func (s *Server) handleSealSite(w http.ResponseWriter, r *http.Request) {
	site, err := s.svc.Sites.Seal(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, site)
}

func (s *Server) handleReopenSite(w http.ResponseWriter, r *http.Request) {
	site, err := s.svc.Sites.Reopen(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, site)
}

func (s *Server) handleSiteMatrix(w http.ResponseWriter, r *http.Request) {
	matrix, err := s.svc.Visits.BuildMatrix(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, matrix)
}

func (s *Server) handleSiteSummary(w http.ResponseWriter, r *http.Request) {
	sum, err := s.svc.Visits.Summarize(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sum)
}
