package review

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"task178-occupyreview/internal/model"
)

// Publish 发布运行：校验状态为 reviewable 且假设已批准，
// 生成不可变快照（绑定输入集、随机种子、拟合摘要、排除裁决与访视清单）。
func (s *Service) Publish(ctx context.Context, runID string) (*model.PublishSnapshot, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return nil, err
	}
	if run.State != model.RunReviewable {
		return nil, fmt.Errorf("%w: run %s is %s, need reviewable", model.ErrBadState, runID, run.State)
	}
	assumption, err := s.store.GetAssumption(run.AssumptionID)
	if err != nil {
		return nil, err
	}
	if assumption.State != model.AssumptionApproved {
		return nil, fmt.Errorf("%w: assumption %s is %s, need approved before publish",
			model.ErrForbidden, assumption.ID, assumption.State)
	}
	inputIDs, err := s.store.GetRunInputVisitIDs(runID)
	if err != nil {
		return nil, err
	}
	exclusions, err := s.store.ListExclusions(runID)
	if err != nil {
		return nil, err
	}
	appliedExcl := make([]string, 0)
	excludedVisit := map[string]bool{}
	for _, e := range exclusions {
		if e.Applied {
			appliedExcl = append(appliedExcl, e.ID)
			excludedVisit[e.VisitID] = true
		}
	}
	sort.Strings(appliedExcl)
	snap := &model.PublishSnapshot{
		RunID:        run.ID,
		InputSetID:   run.InputSetID,
		AssumptionID: assumption.ID,
		SiteID:       run.SiteID,
		Seed:         run.Seed,
		FitSummary:   run.FitSummary,
		ExclusionIDs: strings.Join(appliedExcl, ","),
		VisitIDs:     strings.Join(inputIDs, ","),
		PublishedAt:  s.now().UTC(),
	}
	if err := s.store.SavePublishSnapshot(snap); err != nil {
		return nil, err
	}
	run.State = model.RunPublished
	run.PublishedAt = &snap.PublishedAt
	if err := s.store.UpdateRun(run); err != nil {
		return nil, err
	}
	return snap, nil
}

// Snapshot 查询已发布快照。
func (s *Service) Snapshot(ctx context.Context, runID string) (*model.PublishSnapshot, error) {
	return s.store.GetPublishSnapshot(runID)
}

// ListPublished 列出全部已发布快照。
func (s *Service) ListPublished(ctx context.Context) ([]*model.PublishSnapshot, error) {
	return s.store.ListPublishedSnapshots()
}

// BuildInputSet 为运行构建初始输入集：全部有效（非不可用）访视。
// 幂等：重复调用重建同一集合。
func (s *Service) BuildInputSet(ctx context.Context, runID string, visitIDs []string) error {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return err
	}
	if run.State != model.RunQueued {
		return fmt.Errorf("%w: run %s is %s, only queued can accept input set",
			model.ErrBadState, runID, run.State)
	}
	sorted := make([]string, len(visitIDs))
	copy(sorted, visitIDs)
	sort.Strings(sorted)
	return s.store.ReplaceInputSet(runID, fmt.Sprintf("set_%s_%d", runID, s.now().UTC().Unix()), sorted)
}

// SetSeed 绑定运行随机种子（发布前可调整）。
func (s *Service) SetSeed(ctx context.Context, runID string, seed int64) (*model.ModelRun, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return nil, err
	}
	if run.State == model.RunPublished || run.State == model.RunFitting {
		return nil, model.ErrPublishedImmutable(model.KindRun, runID)
	}
	run.Seed = seed
	if err := s.store.UpdateRun(run); err != nil {
		return nil, err
	}
	return run, nil
}
