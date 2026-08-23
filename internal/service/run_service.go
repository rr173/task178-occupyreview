package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

// CreateRun 创建排队中的模型运行（绑定假设与随机种子）。
func (s *Service) CreateRun(ctx context.Context, assumptionID, siteID, label string, seed int64) (*model.ModelRun, error) {
	asm, err := s.Store.GetAssumption(assumptionID)
	if err != nil {
		return nil, err
	}
	if asm.State != model.AssumptionApproved {
		return nil, fmt.Errorf("%w: assumption %s must be approved before creating run (state=%s)",
			model.ErrBadState, assumptionID, asm.State)
	}
	run := &model.ModelRun{
		ID:           newRunID(),
		AssumptionID: assumptionID,
		SiteID:       siteID,
		Label:        label,
		Seed:         seed,
		State:        model.RunQueued,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.Store.CreateRun(run); err != nil {
		return nil, err
	}
	return run, nil
}

// buildRunInputFromVisits 把全部样地的有效（非不可用）访视写入运行输入集。
// 占据/检测模型是跨样地联合估计：一个运行覆盖调查区域内所有样地，
// 后续新增访视不影响已冻结的输入集（「后续记录形成新运行」语义）。
func (s *Service) buildRunInputFromVisits(ctx context.Context, runID string) error {
	sites, err := s.Store.ListSites()
	if err != nil {
		return err
	}
	ids := make([]string, 0)
	for _, site := range sites {
		visits, err := s.Store.ListVisits(site.ID, 0)
		if err != nil {
			return err
		}
		for _, v := range visits {
			if v.State == model.VisitUnavailable {
				continue
			}
			ids = append(ids, v.ID)
		}
	}
	if len(ids) == 0 {
		return fmt.Errorf("%w: no valid visits to build input set for run %s", model.ErrInsufficientData, runID)
	}
	return s.Review.BuildInputSet(ctx, runID, ids)
}

// newRunID 生成运行 ID。
func newRunID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return "run_" + hex.EncodeToString(b)
}
