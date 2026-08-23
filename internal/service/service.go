// Package service 编排样地、访视、假设、模型与复核各业务包，
// 并提供运行拟合流水线与端到端自检场景。
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"task178-occupyreview/internal/assumption"
	"task178-occupyreview/internal/model"
	"task178-occupyreview/internal/occmodel"
	"task178-occupyreview/internal/review"
	"task178-occupyreview/internal/site"
	"task178-occupyreview/internal/store"
	"task178-occupyreview/internal/visit"
)

// Service 聚合全部业务能力。
type Service struct {
	Store      *store.Store
	Sites      *site.Service
	Visits     *visit.Service
	Assumptions *assumption.Service
	Review     *review.Service
}

// New 构造服务聚合。
func New(st *store.Store) *Service {
	return &Service{
		Store:       st,
		Sites:       site.NewService(st),
		Visits:      visit.NewService(st),
		Assumptions: assumption.NewService(st),
		Review:      review.NewService(st),
	}
}

// FitPipeline 执行一次运行拟合：
//   - queued -> fitting（原子守卫，同一运行仅一个拟合任务）
//   - 读取输入集访视，汇总为样地 Hist
//   - occmodel.Estimate 拟合 + BootstrapSE 标准误
//   - fitting -> reviewable（或 rejected）
//
// 返回拟合摘要 JSON。
func (s *Service) FitPipeline(ctx context.Context, runID string) (string, error) {
	run, err := s.Store.GetRun(runID)
	if err != nil {
		return "", err
	}
	if run.State != model.RunQueued {
		return "", fmt.Errorf("%w: run %s is %s, need queued", model.ErrBadState, runID, run.State)
	}
	if err := s.Store.SetRunFitting(runID); err != nil {
		return "", err
	}
	defer func() {
		// 失败回退 queued，避免占死运行。
		r, e := s.Store.GetRun(runID)
		if e == nil && r.State == model.RunFitting {
			_ = s.Store.UpdateRunState(runID, model.RunQueued)
		}
	}()

	inputIDs, err := s.Store.GetRunInputVisitIDs(runID)
	if err != nil {
		return "", err
	}
	hist, err := s.buildHists(ctx, inputIDs)
	if err != nil {
		return "", err
	}
	if len(hist) < 2 {
		return "", fmt.Errorf("%w: run %s needs >= 2 sites with completed visits", model.ErrInsufficientData, runID)
	}
	res, err := occmodel.Estimate(hist)
	if err != nil {
		// 非法直方图（detections > visits 等）属不一致输入数据，
		// 包装为领域错误以便 HTTP 层映射为 4xx 而非 500。
		return "", fmt.Errorf("%w: %v", model.ErrInsufficientData, err)
	}
	psiSE, pSE := occmodel.BootstrapSE(hist, res.Psi, res.P, run.Seed, 200)
	res.PsiSE = psiSE
	res.PSE = pSE

	summary := model.FitSummary{
		Psi:        res.Psi,
		PsiSE:      res.PsiSE,
		P:          res.P,
		PSE:        res.PSE,
		LogLik:     res.LogLik,
		Converged:  res.Converged,
		Iterations: res.Iterations,
		NSites:     res.NSites,
		NVisits:    res.NVisits,
		NDetected:  res.NDetected,
		NAllZero:   res.NAllZero,
	}
	raw, err := json.Marshal(&summary)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	run.FitSummary = string(raw)
	run.State = model.RunReviewable
	run.FittedAt = &now
	if err := s.Store.UpdateRun(run); err != nil {
		return "", err
	}
	return string(raw), nil
}

// buildHists 从输入访视构建样地观测直方图。
func (s *Service) buildHists(ctx context.Context, visitIDs []string) ([]occmodel.Hist, error) {
	type agg struct {
		k int
		d int
	}
	bySite := map[string]*agg{}
	order := []string{}
	for _, vid := range visitIDs {
		v, err := s.Store.GetVisit(vid)
		if err != nil {
			return nil, err
		}
		if !v.Completed() {
			continue
		}
		a, ok := bySite[v.SiteID]
		if !ok {
			a = &agg{}
			bySite[v.SiteID] = a
			order = append(order, v.SiteID)
		}
		a.k++
		if v.IsDetected() {
			a.d++
		}
	}
	hists := make([]occmodel.Hist, 0, len(order))
	for i, sid := range order {
		a := bySite[sid]
		hists = append(hists, occmodel.Hist{SiteID: sid, K: a.k, D: a.d, SiteIdx: i})
	}
	return hists, nil
}

// DiagnosticsForRun 为运行生成样地诊断。
func (s *Service) DiagnosticsForRun(ctx context.Context, runID string) (*occmodel.Diagnostics, error) {
	run, err := s.Store.GetRun(runID)
	if err != nil {
		return nil, err
	}
	var fs model.FitSummary
	if err := json.Unmarshal([]byte(run.FitSummary), &fs); err != nil {
		return nil, fmt.Errorf("%w: run %s has no fit summary", model.ErrBadState, runID)
	}
	inputIDs, err := s.Store.GetRunInputVisitIDs(runID)
	if err != nil {
		return nil, err
	}
	hist, err := s.buildHists(ctx, inputIDs)
	if err != nil {
		return nil, err
	}
	res := &occmodel.Result{
		Psi: fs.Psi, P: fs.P, LogLik: fs.LogLik,
		NSites: fs.NSites, NVisits: fs.NVisits, NDetected: fs.NDetected, NAllZero: fs.NAllZero,
	}
	return occmodel.BuildDiagnostics(hist, res)
}

// RejectRun 拒绝运行并记录原因。
func (s *Service) RejectRun(ctx context.Context, runID, reason string) (*model.ModelRun, error) {
	run, err := s.Store.GetRun(runID)
	if err != nil {
		return nil, err
	}
	if !run.CanTransitionTo(model.RunRejected) {
		return nil, model.ErrStateTransition(run.State, model.RunRejected)
	}
	run.State = model.RunRejected
	run.RejectReason = reason
	if err := s.Store.UpdateRun(run); err != nil {
		return nil, err
	}
	return run, nil
}

// CompareRuns 比较两次运行的参数差异与输入重合。
func (s *Service) CompareRuns(ctx context.Context, baseID, otherID string) (map[string]any, error) {
	base, err := s.Store.GetRun(baseID)
	if err != nil {
		return nil, err
	}
	other, err := s.Store.GetRun(otherID)
	if err != nil {
		return nil, err
	}
	parse := func(r *model.ModelRun) (*occmodel.Result, error) {
		var fs model.FitSummary
		if err := json.Unmarshal([]byte(r.FitSummary), &fs); err != nil {
			return nil, fmt.Errorf("%w: run %s has no fit summary", model.ErrBadState, r.ID)
		}
		return &occmodel.Result{Psi: fs.Psi, P: fs.P, LogLik: fs.LogLik}, nil
	}
	baseRes, err := parse(base)
	if err != nil {
		return nil, err
	}
	otherRes, err := parse(other)
	if err != nil {
		return nil, err
	}
	baseInputs, err := s.Store.GetRunInputVisitIDs(baseID)
	if err != nil {
		return nil, err
	}
	otherInputs, err := s.Store.GetRunInputVisitIDs(otherID)
	if err != nil {
		return nil, err
	}
	shared := intersect(baseInputs, otherInputs)
	excluded, err := s.Store.CountAppliedExclusions(otherID)
	if err != nil {
		return nil, err
	}
	return occmodel.Compare(baseRes, otherRes, baseID, otherID, len(shared), excluded), nil
}

func intersect(a, b []string) []string {
	set := map[string]bool{}
	for _, x := range a {
		set[x] = true
	}
	out := []string{}
	for _, x := range b {
		if set[x] {
			out = append(out, x)
		}
	}
	return out
}

// Health 返回服务健康信息。
func (s *Service) Health(ctx context.Context) map[string]any {
	counts := map[string]int{}
	for _, table := range []string{"sites", "visits", "assumptions", "model_runs", "publish_snapshots"} {
		if n, err := s.Store.CountTable(table); err == nil {
			counts[table] = n
		}
	}
	return map[string]any{
		"status":  "ok",
		"service": "task178-occupyreview",
		"tables":  counts,
	}
}
