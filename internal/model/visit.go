package model

import (
	"fmt"
	"strings"
	"time"
)

// VisitState 描述单次访视（重复访视的检测记录）的状态。
type VisitState string

const (
	VisitPlanned     VisitState = "planned"     // 已计划：登记但未发生
	VisitCompleted   VisitState = "completed"   // 已完成：观测已记录
	VisitUndetected  VisitState = "undetected"  // 未检测：目标物种未观测到
	VisitDetected    VisitState = "detected"    // 检测到：目标物种被观测到
	VisitUnavailable VisitState = "unavailable" // 不可用：因故排除（如努力量缺失）
)

// DetectionResult 检测结果编码：1=检测到，0=未检测。
type DetectionResult int

const (
	ResultUndetected DetectionResult = 0
	ResultDetected   DetectionResult = 1
)

// Visit 是一次针对样地的重复访视记录。
type Visit struct {
	ID          string          `json:"id"`
	SiteID      string          `json:"site_id"`
	Round       int             `json:"round"`        // 调查轮次（1-based）
	PlannedDate string          `json:"planned_date"` // 计划日期 YYYY-MM-DD
	ObservedAt  string          `json:"observed_at"`  // 实际观测日期 YYYY-MM-DD（空表示未完成）
	ObserverID  string          `json:"observer_id"`  // 观察者标识
	Result      DetectionResult `json:"result"`       // 检测结果
	State       VisitState      `json:"state"`
	Fingerprint string          `json:"fingerprint"` // 幂等指纹
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// FingerprintKey returns the canonical identity fields for idempotent import.
// The date component is the actual observed date when available, falling back
// to the planned date only for visits not yet observed. This ensures records
// whose observation date was corrected away from the plan are not wrongly
// deduplicated against the original plan.
func (v *Visit) FingerprintKey() string {
	date := v.ObservedAt
	if date == "" {
		date = v.PlannedDate
	}
	return fmt.Sprintf("%s|%d|%s|%s|%d", v.SiteID, v.Round, date, strings.TrimSpace(v.ObserverID), int(v.Result))
}

// IsDetected 判断该访视是否检测到目标物种。
func (v *Visit) IsDetected() bool {
	return v.Result == ResultDetected
}

// Completed 判断该访视是否已完成观测。
func (v *Visit) Completed() bool {
	return v.State == VisitCompleted || v.State == VisitUndetected || v.State == VisitDetected
}

// EffectiveState 根据结果归一化最终状态。
func (v *Visit) EffectiveState() VisitState {
	switch {
	case v.State == VisitUnavailable:
		return VisitUnavailable
	case v.State == VisitPlanned:
		return VisitPlanned
	case v.IsDetected():
		return VisitDetected
	default:
		return VisitUndetected
	}
}

// Validate 校验访视字段。
func (v *Visit) Validate() error {
	if strings.TrimSpace(v.SiteID) == "" {
		return ErrFieldRequired("site_id")
	}
	if v.Round < 1 {
		return fmt.Errorf("%w: round must be >= 1", ErrInvalidField)
	}
	// observer_id 允许为空：匿名记录保留，由「观察者覆盖」假设检查标记问题。
	if v.PlannedDate != "" && !validDate(v.PlannedDate) {
		return fmt.Errorf("%w: planned_date must be YYYY-MM-DD", ErrInvalidField)
	}
	if v.ObservedAt != "" && !validDate(v.ObservedAt) {
		return fmt.Errorf("%w: observed_at must be YYYY-MM-DD", ErrInvalidField)
	}
	if v.Result != ResultUndetected && v.Result != ResultDetected {
		return fmt.Errorf("%w: result must be 0 or 1", ErrInvalidField)
	}
	return nil
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// Effort 是访视的观测努力量（时长、覆盖、采样方式）。
type Effort struct {
	VisitID         string  `json:"visit_id"`
	Minutes         int     `json:"minutes"`          // 观测分钟数
	DistanceKm      float64 `json:"distance_km"`      // 样线/样点覆盖距离
	Observers       int     `json:"observers"`        // 同时参与观测人数
	Method          string  `json:"method"`           // 采样方法
	CoveragePercent float64 `json:"coverage_percent"` // 覆盖百分比 0-100
	Note            string  `json:"note"`
}

// Validate 校验努力量字段。
func (e *Effort) Validate() error {
	if strings.TrimSpace(e.VisitID) == "" {
		return ErrFieldRequired("visit_id")
	}
	if e.Minutes < 0 {
		return fmt.Errorf("%w: minutes must be >= 0", ErrInvalidField)
	}
	if e.DistanceKm < 0 {
		return fmt.Errorf("%w: distance_km must be >= 0", ErrInvalidField)
	}
	if e.Observers < 0 {
		return fmt.Errorf("%w: observers must be >= 0", ErrInvalidField)
	}
	if e.CoveragePercent < 0 || e.CoveragePercent > 100 {
		return fmt.Errorf("%w: coverage_percent must be in [0,100]", ErrInvalidField)
	}
	return nil
}

// Covariate 是访视协变量（可缺失，缺失时显式降级）。
type Covariate struct {
	VisitID     string  `json:"visit_id"`
	Name        string  `json:"name"`       // 协变量名，如 temperature
	Value       float64 `json:"value"`      // 数值
	Unit        string  `json:"unit"`       // 单位
	Source      string  `json:"source"`     // 来源（仪器/估算/日志）
	IsMissing   bool    `json:"is_missing"` // 是否缺失
	Degraded    bool    `json:"degraded"`   // 是否被显式降级处理
	DegradeNote string  `json:"degrade_note"`
}
