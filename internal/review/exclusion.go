// Package review 处理负责人的排除裁决与运行发布：异常观测的排除、
// 输入集冻结、发布快照的不可变保存。
package review

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

// Store 定义复核模块所需的持久化能力。
type Store interface {
	GetRun(id string) (*model.ModelRun, error)
	GetVisit(id string) (*model.Visit, error)
	GetAssumption(id string) (*model.Assumption, error)
	GetSite(id string) (*model.Site, error)
	ListExclusions(runID string) ([]*model.ExclusionDecision, error)
	CreateExclusion(e *model.ExclusionDecision) error
	GetExclusion(id string) (*model.ExclusionDecision, error)
	DeleteExclusion(id string) error
	MarkExclusionApplied(id string) error
	ReplaceInputSet(runID, inputSetID string, visitIDs []string) error
	GetRunInputVisitIDs(runID string) ([]string, error)
	SavePublishSnapshot(snap *model.PublishSnapshot) error
	GetPublishSnapshot(runID string) (*model.PublishSnapshot, error)
	ListPublishedSnapshots() ([]*model.PublishSnapshot, error)
	UpdateRun(r *model.ModelRun) error
	CountAppliedExclusions(runID string) (int, error)
}

// Service 提供排除与发布操作。
type Service struct {
	store Store
	now   func() time.Time
}

// NewService 构造复核服务。
func NewService(st Store) *Service {
	return &Service{store: st, now: time.Now}
}

// ExclusionReasons 支持的排除理由。
var ExclusionReasons = map[string]bool{
	"observer_bias":  true, // 异常观察者（系统性偏差）
	"effort_gap":     true, // 努力量缺失
	"outside_window": true, // 季节窗口外
	"duplicate":      true, // 重复记录
	"other":          true,
}

// CreateExclusion 为运行创建排除裁决（必须针对该运行输入集内的访视）。
func (s *Service) CreateExclusion(ctx context.Context, runID, visitID, reason, note string) (*model.ExclusionDecision, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return nil, err
	}
	if run.State == model.RunPublished {
		return nil, model.ErrPublishedImmutable(model.KindRun, runID)
	}
	if !ExclusionReasons[reason] {
		return nil, fmt.Errorf("%w: reason %q not allowed", model.ErrInvalidField, reason)
	}
	if _, err := s.store.GetVisit(visitID); err != nil {
		return nil, err
	}
	// 访视必须在输入集内。
	inputIDs, err := s.store.GetRunInputVisitIDs(runID)
	if err != nil {
		return nil, err
	}
	if len(inputIDs) > 0 && !contains(inputIDs, visitID) {
		return nil, fmt.Errorf("%w: visit %s not in run %s input set", model.ErrForbidden, visitID, runID)
	}
	// 防止重复排除同一访视。
	existing, err := s.store.ListExclusions(runID)
	if err != nil {
		return nil, err
	}
	for _, e := range existing {
		if e.VisitID == visitID && !e.Applied {
			return nil, fmt.Errorf("%w: visit %s already has pending exclusion %s", model.ErrConflict, visitID, e.ID)
		}
	}
	e := &model.ExclusionDecision{
		ID:        newID("exc"),
		RunID:     runID,
		VisitID:   visitID,
		Reason:    reason,
		Note:      note,
		Applied:   false,
		CreatedAt: s.now().UTC(),
	}
	if err := s.store.CreateExclusion(e); err != nil {
		return nil, err
	}
	return e, nil
}

// DeleteExclusion 撤销未应用的排除裁决。
func (s *Service) DeleteExclusion(ctx context.Context, id string) error {
	e, err := s.store.GetExclusion(id)
	if err != nil {
		return err
	}
	run, err := s.store.GetRun(e.RunID)
	if err != nil {
		return err
	}
	if run.State == model.RunPublished {
		return model.ErrPublishedImmutable(model.KindRun, run.ID)
	}
	return s.store.DeleteExclusion(id)
}

// ApplyExclusions 应用运行下全部未应用排除：重建输入集（去除被排除访视），
// 并把运行重置回 queued 等待重新拟合。
func (s *Service) ApplyExclusions(ctx context.Context, runID string) (*model.ModelRun, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return nil, err
	}
	if run.State == model.RunPublished {
		return nil, model.ErrPublishedImmutable(model.KindRun, runID)
	}
	exclusions, err := s.store.ListExclusions(runID)
	if err != nil {
		return nil, err
	}
	excluded := map[string]bool{}
	pending := 0
	for _, e := range exclusions {
		excluded[e.VisitID] = true
		if !e.Applied {
			pending++
		}
	}
	if pending == 0 {
		return nil, fmt.Errorf("%w: run %s has no pending exclusions to apply", model.ErrConflict, runID)
	}
	inputIDs, err := s.store.GetRunInputVisitIDs(runID)
	if err != nil {
		return nil, err
	}
	kept := make([]string, 0, len(inputIDs))
	for _, id := range inputIDs {
		if !excluded[id] {
			kept = append(kept, id)
		}
	}
	newSetID := fmt.Sprintf("set_%s_%d", runID, s.now().UTC().Unix())
	if err := s.store.ReplaceInputSet(runID, newSetID, kept); err != nil {
		return nil, err
	}
	now := s.now().UTC()
	for _, e := range exclusions {
		if !e.Applied {
			if err := s.store.MarkExclusionApplied(e.ID); err != nil {
				return nil, err
			}
		}
	}
	run.InputSetID = newSetID
	run.State = model.RunQueued
	run.FitSummary = ""
	run.FittedAt = nil
	run.PublishedAt = nil
	run.RejectReason = ""
	if err := s.store.UpdateRun(run); err != nil {
		return nil, err
	}
	_ = now
	return run, nil
}

func contains(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func newID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return prefix + "_" + hex.EncodeToString(b)
}
