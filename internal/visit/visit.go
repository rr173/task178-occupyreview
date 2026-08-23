// Package visit 规范野外重复访视记录：检测结果、努力量与协变量。
package visit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"

	"task178-occupyreview/internal/model"
)

// Store 定义访视模块所需的持久化能力。
type Store interface {
	CreateVisit(v *model.Visit) error
	GetVisit(id string) (*model.Visit, error)
	GetVisitByFingerprint(fp string) (*model.Visit, error)
	ListVisits(siteID string, round int) ([]*model.Visit, error)
	UpdateVisit(v *model.Visit) error
	UpdateVisitState(id string, state model.VisitState) error
	SaveEffort(e *model.Effort) error
	GetEffort(visitID string) (*model.Effort, error)
	ListEffortsBySite(siteID string) ([]*model.Effort, error)
	SaveCovariate(c *model.Covariate) error
	ListCovariatesByVisit(visitID string) ([]*model.Covariate, error)
	ListCovariatesBySite(siteID string) ([]*model.Covariate, error)
	GetSite(id string) (*model.Site, error)
	CreateImportEvent(ev *model.ImportEvent) error
}

// Service 提供访视领域操作。
type Service struct {
	store Store
	now   func() time.Time
}

// NewService 构造访视服务。
func NewService(st Store) *Service {
	return &Service{store: st, now: time.Now}
}

// Fingerprint 计算访视幂等指纹：样地+轮次+观测日期（或计划日期）+观察者+检测结果。
// 日期取实际观测日期，未观测时退回计划日期，避免修正观测日期后的记录被
// 错误地与原始计划记录判定为重复而幂等跳过。
func Fingerprint(siteID string, round int, observedAt, plannedDate, observerID string, result model.DetectionResult) string {
	key := (&model.Visit{SiteID: siteID, Round: round, PlannedDate: plannedDate, ObservedAt: observedAt, ObserverID: observerID, Result: result}).FingerprintKey()
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func FingerprintForVisit(v *model.Visit) string {
	return Fingerprint(v.SiteID, v.Round, v.ObservedAt, v.PlannedDate, v.ObserverID, v.Result)
}

// Create 创建一条访视；样地必须存在且未封存；同一轮次禁止自相矛盾的检测。
func (s *Service) Create(ctx context.Context, v *model.Visit, effort *model.Effort, covs []*model.Covariate) (*model.Visit, error) {
	site, err := s.store.GetSite(v.SiteID)
	if err != nil {
		return nil, err
	}
	if site.State == model.SiteSealed {
		return nil, model.ErrPublishedImmutable(model.KindSite, site.ID)
	}
	if v.Validate() != nil {
		return nil, v.Validate()
	}
	// 同一轮次矛盾检测检查：同一 site+round 已存在相反结果的 completed 访视。
	if err := s.checkContradiction(ctx, v); err != nil {
		return nil, err
	}
	v.ID = newID("visit")
	if v.State == "" {
		v.State = v.EffectiveState()
	}
	if v.Fingerprint == "" {
		v.Fingerprint = Fingerprint(v.SiteID, v.Round, v.ObservedAt, v.PlannedDate, v.ObserverID, v.Result)
	}
	v.CreatedAt = s.now().UTC()
	if err := s.store.CreateVisit(v); err != nil {
		return nil, err
	}
	if effort != nil {
		effort.VisitID = v.ID
		if err := effort.Validate(); err != nil {
			return nil, err
		}
		if err := s.store.SaveEffort(effort); err != nil {
			return nil, err
		}
	}
	for _, c := range covs {
		c.VisitID = v.ID
		if err := s.store.SaveCovariate(c); err != nil {
			return nil, err
		}
	}
	return v, nil
}

// checkContradiction 检查同一轮次内是否存在自相矛盾的检测结果。
func (s *Service) checkContradiction(ctx context.Context, v *model.Visit) error {
	if v.Result == model.ResultDetected {
		return nil // 检测到不矛盾
	}
	visits, err := s.store.ListVisits(v.SiteID, v.Round)
	if err != nil {
		return err
	}
	for _, other := range visits {
		if other.ID == v.ID {
			continue
		}
		if other.Completed() && other.IsDetected() {
			return fmt.Errorf("%w: round %d of site %s already detected, cannot add undetected visit",
				model.ErrConflict, v.Round, v.SiteID)
		}
	}
	return nil
}

// Import 批量导入访视；按指纹幂等去重，逐条记录新增/跳过/拒绝。
func (s *Service) Import(ctx context.Context, source string, items []ImportItem) (*model.ImportEvent, error) {
	ev := &model.ImportEvent{
		ID:     newID("imp"),
		Source: source,
		Total:  len(items),
	}
	for _, it := range items {
		v := it.Visit
		if err := v.Validate(); err != nil {
			ev.Rejected++
			continue
		}
		v.Fingerprint = Fingerprint(v.SiteID, v.Round, v.ObservedAt, v.PlannedDate, v.ObserverID, v.Result)
		if _, err := s.store.GetVisitByFingerprint(v.Fingerprint); err == nil {
			ev.Skipped++
			continue
		}
		if _, err := s.Create(ctx, v, it.Effort, it.Covariates); err != nil {
			ev.Rejected++
			continue
		}
		ev.Imported++
	}
	ev.CreatedAt = s.now().UTC()
	if err := s.store.CreateImportEvent(ev); err != nil {
		return nil, err
	}
	return ev, nil
}

// ImportItem 是批量导入的一条访视（含可选努力量与协变量）。
type ImportItem struct {
	Visit      *model.Visit
	Effort     *model.Effort
	Covariates []*model.Covariate
}

// MarkUnavailable 把访视标记为不可用（如努力量缺失导致无法解释未检测）。
func (s *Service) MarkUnavailable(ctx context.Context, id string, reason string) (*model.Visit, error) {
	v, err := s.store.GetVisit(id)
	if err != nil {
		return nil, err
	}
	if v.State == model.VisitUnavailable {
		return v, nil
	}
	if err := s.store.UpdateVisitState(id, model.VisitUnavailable); err != nil {
		return nil, err
	}
	v.State = model.VisitUnavailable
	v.UpdatedAt = s.now().UTC()
	return v, nil
}

// CompleteVisit 完成一条计划访视：写入观测日期、结果并迁移到终态。
func (s *Service) CompleteVisit(ctx context.Context, id, observedAt string, result model.DetectionResult) (*model.Visit, error) {
	v, err := s.store.GetVisit(id)
	if err != nil {
		return nil, err
	}
	if v.State != model.VisitPlanned {
		return nil, model.ErrStateTransition(v.State, "completed")
	}
	if observedAt != "" {
		if _, err := time.Parse("2006-01-02", observedAt); err != nil {
			return nil, fmt.Errorf("%w: observed_at must be YYYY-MM-DD", model.ErrInvalidField)
		}
		v.ObservedAt = observedAt
	}
	v.Result = result
	v.State = v.EffectiveState()
	v.Fingerprint = Fingerprint(v.SiteID, v.Round, v.ObservedAt, v.PlannedDate, v.ObserverID, v.Result)
	if err := s.store.UpdateVisit(v); err != nil {
		return nil, err
	}
	return v, nil
}

// Matrix 返回样地的访视矩阵：轮次 x 状态，用于审查页展示。
type Matrix struct {
	SiteID   string         `json:"site_id"`
	Rounds   []int          `json:"rounds"`
	Visits   []*model.Visit `json:"visits"`
	Detected []int          `json:"detected_by_round"`
	Total    []int          `json:"total_by_round"`
}

// BuildMatrix 构建样地访视矩阵。
func (s *Service) BuildMatrix(ctx context.Context, siteID string) (*Matrix, error) {
	visits, err := s.store.ListVisits(siteID, 0)
	if err != nil {
		return nil, err
	}
	roundSet := map[int]bool{}
	for _, v := range visits {
		roundSet[v.Round] = true
	}
	rounds := make([]int, 0, len(roundSet))
	for r := range roundSet {
		rounds = append(rounds, r)
	}
	sort.Ints(rounds)
	detected := make([]int, len(rounds))
	total := make([]int, len(rounds))
	byRound := map[int]int{}
	for i, r := range rounds {
		byRound[r] = i
	}
	for _, v := range visits {
		if idx, ok := byRound[v.Round]; ok {
			total[idx]++
			if v.Completed() && v.IsDetected() {
				detected[idx]++
			}
		}
	}
	return &Matrix{SiteID: siteID, Rounds: rounds, Visits: visits, Detected: detected, Total: total}, nil
}

// Summary 返回样地访视统计。
type Summary struct {
	SiteID        string                   `json:"site_id"`
	Total         int                      `json:"total"`
	Completed     int                      `json:"completed"`
	Detected      int                      `json:"detected"`
	Undetected    int                      `json:"undetected"`
	Unavailable   int                      `json:"unavailable"`
	ByState       map[model.VisitState]int `json:"by_state"`
	EffortMissing int                      `json:"effort_missing"` // 已完成但无努力量的访视数
}

// Summarize 汇总样地访视。
func (s *Service) Summarize(ctx context.Context, siteID string) (*Summary, error) {
	visits, err := s.store.ListVisits(siteID, 0)
	if err != nil {
		return nil, err
	}
	sum := &Summary{SiteID: siteID, ByState: map[model.VisitState]int{}}
	efforts, err := s.store.ListEffortsBySite(siteID)
	if err != nil {
		return nil, err
	}
	effortSet := map[string]bool{}
	for _, e := range efforts {
		effortSet[e.VisitID] = true
	}
	for _, v := range visits {
		sum.Total++
		st := v.EffectiveState()
		sum.ByState[st]++
		switch st {
		case model.VisitCompleted, model.VisitUndetected, model.VisitDetected:
			sum.Completed++
			if v.IsDetected() {
				sum.Detected++
			} else {
				sum.Undetected++
			}
			if !effortSet[v.ID] {
				sum.EffortMissing++
			}
		case model.VisitUnavailable:
			sum.Unavailable++
		}
	}
	return sum, nil
}
