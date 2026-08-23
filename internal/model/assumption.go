package model

import (
	"fmt"
	"strings"
	"time"
)

// AssumptionState 描述模型假设的生命周期。
type AssumptionState string

const (
	AssumptionDraft      AssumptionState = "draft"      // 草案：未检查
	AssumptionFittable   AssumptionState = "fittable"   // 可拟合：全部检查通过
	AssumptionViolated   AssumptionState = "violated"   // 违反：存在未解决违例
	AssumptionApproved   AssumptionState = "approved"   // 已批准：负责人批准使用
	AssumptionDeprecated AssumptionState = "deprecated" // 已弃用
)

// Assumption 是一次模型假设版本：声明占据/检测模型的结构化假设。
type Assumption struct {
	ID             string          `json:"id"`
	Version        int             `json:"version"`
	SiteID         string          `json:"site_id"`
	Name           string          `json:"name"`
	Desc           string          `json:"desc"`
	ConstDetect    bool            `json:"const_detect"`     // 检测概率恒定（不依赖轮次/协变量）
	IndepVisits    bool            `json:"indep_visits"`     // 访视相互独立
	SeasonWindow   bool            `json:"season_window"`    // 访视落在季节窗口内
	ObserverCover  bool            `json:"observer_cover"`   // 观察者覆盖充分
	NoCovariateGap bool            `json:"no_covariate_gap"` // 协变量无缺失
	State          AssumptionState `json:"state"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// Validate 校验假设字段。
func (a *Assumption) Validate() error {
	if strings.TrimSpace(a.SiteID) == "" {
		return ErrFieldRequired("site_id")
	}
	if strings.TrimSpace(a.Name) == "" {
		return ErrFieldRequired("name")
	}
	return nil
}

// AssumptionStateTransitions 定义假设状态机。
var AssumptionStateTransitions = map[AssumptionState][]AssumptionState{
	AssumptionDraft:      {AssumptionFittable, AssumptionViolated, AssumptionDeprecated},
	AssumptionFittable:   {AssumptionApproved, AssumptionViolated, AssumptionDeprecated},
	AssumptionViolated:   {AssumptionFittable, AssumptionDeprecated},
	AssumptionApproved:   {AssumptionDeprecated},
	AssumptionDeprecated: {},
}

// CanTransitionTo 判断假设状态迁移是否合法。
// 相同状态视为合法迁移（幂等），与 Site/Run 状态机保持一致，
// 使重复调用 Approve/Deprecate 不会被错误拒绝。
func (a *Assumption) CanTransitionTo(next AssumptionState) bool {
	if a.State == next {
		return true
	}
	for _, allowed := range AssumptionStateTransitions[a.State] {
		if allowed == next {
			return true
		}
	}
	return false
}

// CheckLevel 假设检查的严重级别。
type CheckLevel string

const (
	CheckPass      CheckLevel = "pass"
	CheckWarning   CheckLevel = "warning"
	CheckViolation CheckLevel = "violation"
)

// AssumptionCheck 是一次假设检查的结果记录。
type AssumptionCheck struct {
	ID           string     `json:"id"`
	AssumptionID string     `json:"assumption_id"`
	CheckName    string     `json:"check_name"` // constancy/seasonality/coverage/covariate
	Level        CheckLevel `json:"level"`
	Detail       string     `json:"detail"`
	Evidence     string     `json:"evidence"` // 机器可读证据摘要
	CreatedAt    time.Time  `json:"created_at"`
}

// CheckResult 是整套假设检查的汇总。
type CheckResult struct {
	AssumptionID string            `json:"assumption_id"`
	Level        CheckLevel        `json:"level"`
	Checks       []AssumptionCheck `json:"checks"`
}

// SeverityRank 用于比较检查级别。
func SeverityRank(l CheckLevel) int {
	switch l {
	case CheckViolation:
		return 2
	case CheckWarning:
		return 1
	default:
		return 0
	}
}

// Fail 判断一个假设是否不可拟合（存在违反级违例）。
func (r *CheckResult) Fail() bool {
	return SeverityRank(r.Level) >= SeverityRank(CheckViolation)
}

// WrapCheckError 构造携带假设 ID 的错误。
func WrapCheckError(id string, err error) error {
	return fmt.Errorf("assumption %s: %w", id, err)
}
