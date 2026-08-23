// Package httpapi 提供 REST 审查界面：全部路由以 /api 开头。
package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/service"
)

// Server 是 HTTP API 服务。
type Server struct {
	svc *service.Service
	mux *http.ServeMux
}

// New 构造 HTTP API 服务并注册全部路由。
func New(svc *service.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler 返回 HTTP 处理器。
func (s *Server) Handler() http.Handler {
	return logMiddleware(s.mux)
}

// routes 注册全部路由。
func (s *Server) routes() {
	// 样地
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("POST /api/sites", s.handleCreateSite)
	s.mux.HandleFunc("GET /api/sites", s.handleListSites)
	s.mux.HandleFunc("GET /api/sites/{id}", s.handleGetSite)
	s.mux.HandleFunc("PATCH /api/sites/{id}", s.handleUpdateSite)
	s.mux.HandleFunc("POST /api/sites/{id}/seal", s.handleSealSite)
	s.mux.HandleFunc("POST /api/sites/{id}/reopen", s.handleReopenSite)
	s.mux.HandleFunc("GET /api/sites/{id}/visits", s.handleSiteMatrix)
	s.mux.HandleFunc("GET /api/sites/{id}/summary", s.handleSiteSummary)

	// 访视
	s.mux.HandleFunc("POST /api/visits", s.handleCreateVisit)
	s.mux.HandleFunc("POST /api/visits/import", s.handleImportVisits)
	s.mux.HandleFunc("GET /api/visits", s.handleListVisits)
	s.mux.HandleFunc("GET /api/visits/{id}", s.handleGetVisit)
	s.mux.HandleFunc("POST /api/visits/{id}/complete", s.handleCompleteVisit)
	s.mux.HandleFunc("POST /api/visits/{id}/unavailable", s.handleMarkUnavailable)

	// 假设
	s.mux.HandleFunc("POST /api/assumptions", s.handleCreateAssumption)
	s.mux.HandleFunc("GET /api/assumptions", s.handleListAssumptions)
	s.mux.HandleFunc("GET /api/assumptions/{id}", s.handleGetAssumption)
	s.mux.HandleFunc("POST /api/assumptions/{id}/check", s.handleRunChecks)
	s.mux.HandleFunc("GET /api/assumptions/{id}/checks", s.handleListChecks)
	s.mux.HandleFunc("POST /api/assumptions/{id}/approve", s.handleApproveAssumption)
	s.mux.HandleFunc("POST /api/assumptions/{id}/deprecate", s.handleDeprecateAssumption)

	// 运行与模型
	s.mux.HandleFunc("POST /api/runs", s.handleCreateRun)
	s.mux.HandleFunc("GET /api/runs", s.handleListRuns)
	s.mux.HandleFunc("GET /api/runs/{id}", s.handleGetRun)
	s.mux.HandleFunc("POST /api/runs/{id}/fit", s.handleFitRun)
	s.mux.HandleFunc("GET /api/runs/{id}/diagnostics", s.handleRunDiagnostics)
	s.mux.HandleFunc("POST /api/runs/{id}/reject", s.handleRejectRun)
	s.mux.HandleFunc("POST /api/runs/{id}/publish", s.handlePublishRun)
	s.mux.HandleFunc("GET /api/runs/published", s.handleListPublished)
	s.mux.HandleFunc("GET /api/runs/{id}/compare/{other}", s.handleCompareRuns)

	// 排除裁决
	s.mux.HandleFunc("POST /api/exclusions", s.handleCreateExclusion)
	s.mux.HandleFunc("GET /api/exclusions", s.handleListExclusions)
	s.mux.HandleFunc("DELETE /api/exclusions/{id}", s.handleDeleteExclusion)
	s.mux.HandleFunc("POST /api/exclusions/apply/{runID}", s.handleApplyExclusions)

	// 统计
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
}

// writeJSON 写 JSON 响应。
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// writeErr 根据领域错误映射 HTTP 状态码。
func writeErr(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, model.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, model.ErrConflict), errors.Is(err, model.ErrDuplicate):
		code = http.StatusConflict
	case errors.Is(err, model.ErrInvalidField):
		code = http.StatusBadRequest
	case errors.Is(err, model.ErrBadState), errors.Is(err, model.ErrForbidden):
		code = http.StatusUnprocessableEntity
	case errors.Is(err, model.ErrInsufficientData):
		code = http.StatusUnprocessableEntity
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

// logMiddleware 记录请求日志。
func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// decodeJSON 解析请求体。
func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
}
