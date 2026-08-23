// Package assumption 管理占据/检测模型的假设版本与可拟合性审查。
package assumption

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"task178-occupyreview/internal/model"
)

// Store 定义假设模块所需的持久化能力。
type Store interface {
	GetSite(id string) (*model.Site, error)
	ListVisits(siteID string, round int) ([]*model.Visit, error)
	ListEffortsBySite(siteID string) ([]*model.Effort, error)
	ListCovariatesBySite(siteID string) ([]*model.Covariate, error)
	CreateAssumption(a *model.Assumption) error
	GetAssumption(id string) (*model.Assumption, error)
	ListAssumptions(siteID string) ([]*model.Assumption, error)
	NextAssumptionVersion(siteID string) (int, error)
	UpdateAssumption(a *model.Assumption) error
	UpdateAssumptionState(id string, state model.AssumptionState) error
	SaveCheck(c *model.AssumptionCheck) error
	ListChecks(assumptionID string) ([]*model.AssumptionCheck, error)
	DeleteChecks(assumptionID string) error
}

// Service 提供假设领域操作。
type Service struct {
	store Store
	now   func() time.Time
}

// NewService 构造假设服务。
func NewService(st Store) *Service {
	return &Service{store: st, now: time.Now}
}

// Create 创建假设草案。
func (s *Service) Create(ctx context.Context, a *model.Assumption) (*model.Assumption, error) {
	if err := a.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSite(a.SiteID); err != nil {
		return nil, err
	}
	ver, err := s.store.NextAssumptionVersion(a.SiteID)
	if err != nil {
		return nil, err
	}
	a.ID = newID("asm")
	a.Version = ver
	a.State = model.AssumptionDraft
	a.CreatedAt = s.now().UTC()
	a.UpdatedAt = a.CreatedAt
	if err := s.store.CreateAssumption(a); err != nil {
		return nil, err
	}
	return a, nil
}

// Get 查询假设。
func (s *Service) Get(ctx context.Context, id string) (*model.Assumption, error) {
	return s.store.GetAssumption(id)
}

// List 列出样地下假设。
func (s *Service) List(ctx context.Context, siteID string) ([]*model.Assumption, error) {
	return s.store.ListAssumptions(siteID)
}

// Approve 批准假设（仅 fittable 或再次批准）。
func (s *Service) Approve(ctx context.Context, id string) (*model.Assumption, error) {
	return s.transition(ctx, id, model.AssumptionApproved)
}

// Deprecate 弃用假设。
func (s *Service) Deprecate(ctx context.Context, id string) (*model.Assumption, error) {
	return s.transition(ctx, id, model.AssumptionDeprecated)
}

// transition 执行一次合法状态迁移。
// 相同状态视为幂等 no-op：直接返回当前假设，不写库、不刷新 UpdatedAt，
// 因此重复 Approve/Deprecate 不会产生副作用。
func (s *Service) transition(ctx context.Context, id string, next model.AssumptionState) (*model.Assumption, error) {
	a, err := s.store.GetAssumption(id)
	if err != nil {
		return nil, err
	}
	if a.State == next {
		return a, nil
	}
	if !a.CanTransitionTo(next) {
		return nil, model.ErrStateTransition(a.State, next)
	}
	if err := s.store.UpdateAssumptionState(id, next); err != nil {
		return nil, err
	}
	a.State = next
	a.UpdatedAt = s.now().UTC()
	return a, nil
}

// RunChecks 对假设执行全套可拟合性检查，并据结果迁移状态：
//   - 全部通过 → fittable
//   - 存在违反 → violated
//
// 检查结果持久化，旧结果先清空。
func (s *Service) RunChecks(ctx context.Context, id string) (*model.CheckResult, error) {
	a, err := s.store.GetAssumption(id)
	if err != nil {
		return nil, err
	}
	if a.State == model.AssumptionDeprecated {
		return nil, fmt.Errorf("%w: assumption %s is deprecated", model.ErrBadState, id)
	}
	checks, err := s.execute(ctx, a)
	if err != nil {
		return nil, err
	}
	if err := s.store.DeleteChecks(id); err != nil {
		return nil, err
	}
	result := &model.CheckResult{AssumptionID: id, Level: model.CheckPass, Checks: checks}
	for _, c := range checks {
		if model.SeverityRank(c.Level) > model.SeverityRank(result.Level) {
			result.Level = c.Level
		}
		if err := s.store.SaveCheck(&c); err != nil {
			return nil, err
		}
	}
	next := model.AssumptionFittable
	if result.Fail() {
		next = model.AssumptionViolated
	}
	if err := s.store.UpdateAssumptionState(id, next); err != nil {
		return nil, err
	}
	a.State = next
	a.UpdatedAt = s.now().UTC()
	return result, nil
}

// Checks 返回假设的历史检查结果。
func (s *Service) Checks(ctx context.Context, id string) ([]*model.AssumptionCheck, error) {
	return s.store.ListChecks(id)
}

// execute 依次执行各项检查（按假设开关裁剪）。
func (s *Service) execute(ctx context.Context, a *model.Assumption) ([]model.AssumptionCheck, error) {
	var checks []model.AssumptionCheck
	if a.ConstDetect {
		c, err := s.checkConstancy(ctx, a)
		if err != nil {
			return nil, err
		}
		checks = append(checks, c...)
	}
	if a.SeasonWindow {
		c, err := s.checkSeasonality(ctx, a)
		if err != nil {
			return nil, err
		}
		checks = append(checks, c...)
	}
	if a.ObserverCover {
		c, err := s.checkCoverage(ctx, a)
		if err != nil {
			return nil, err
		}
		checks = append(checks, c...)
	}
	if a.NoCovariateGap {
		c, err := s.checkCovariate(ctx, a)
		if err != nil {
			return nil, err
		}
		checks = append(checks, c...)
	}
	if a.IndepVisits {
		c := checkIndependence(a)
		checks = append(checks, c)
	}
	return checks, nil
}

func newID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return prefix + "_" + hex.EncodeToString(b)
}

func checkID() string { return newID("chk") }

// 检查描述常量。
const (
	CheckConstancy    = "constancy"
	CheckSeasonality  = "seasonality"
	CheckCoverage     = "coverage"
	CheckCovariate    = "covariate"
	CheckIndependence = "independence"
)
