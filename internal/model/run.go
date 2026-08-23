package model

import (
	"time"
)

// RunState 描述一次模型运行（拟合任务）的生命周期。
type RunState string

const (
	RunQueued    RunState = "queued"    // 排队：等待拟合
	RunFitting   RunState = "fitting"   // 拟合中：拟合任务已占用
	RunReviewable RunState = "reviewable" // 可审查：拟合完成等待裁决
	RunRejected  RunState = "rejected"  // 被拒绝：负责人拒绝该运行
	RunPublished RunState = "published" // 已发布：快照不可变
)

// ModelRun 是一次占据/检测模型的运行：绑定输入集与假设版本。
type ModelRun struct {
	ID            string    `json:"id"`
	AssumptionID  string    `json:"assumption_id"`
	SiteID        string    `json:"site_id"`
	Label         string    `json:"label"`
	InputSetID    string    `json:"input_set_id"` // 输入集指纹（排除裁决后冻结）
	Seed          int64     `json:"seed"`         // 随机种子（绑定输出）
	State         RunState  `json:"state"`
	FitSummary    string    `json:"fit_summary"` // 拟合摘要（JSON）
	RejectReason  string    `json:"reject_reason"`
	CreatedAt     time.Time `json:"created_at"`
	FittedAt      *time.Time `json:"fitted_at"`
	PublishedAt   *time.Time `json:"published_at"`
}

// RunStateTransitions 定义运行状态机的合法迁移表。
var RunStateTransitions = map[RunState][]RunState{
	RunQueued:     {RunFitting, RunRejected},
	RunFitting:    {RunReviewable, RunRejected},
	RunReviewable: {RunRejected, RunPublished},
	RunRejected:   {},
	RunPublished:  {},
}

// CanTransitionTo 判断运行状态迁移是否合法。
func (r *ModelRun) CanTransitionTo(next RunState) bool {
	if r.State == next {
		return true
	}
	for _, allowed := range RunStateTransitions[r.State] {
		if allowed == next {
			return true
		}
	}
	return false
}

// FitSummary 是一次拟合的结构化结果摘要。
type FitSummary struct {
	Psi        float64 `json:"psi"`         // 占据概率估计
	PsiSE      float64 `json:"psi_se"`      // 占据概率标准误
	P          float64 `json:"p"`           // 检测概率估计
	PSE        float64 `json:"p_se"`        // 检测概率标准误
	LogLik     float64 `json:"log_lik"`     // 对数似然
	Converged  bool    `json:"converged"`   // 是否收敛
	Iterations int     `json:"iterations"`  // 优化迭代次数
	NSites     int     `json:"n_sites"`     // 参与拟合样地数
	NVisits    int     `json:"n_visits"`    // 参与拟合访视数
	NDetected  int     `json:"n_detected"`  // 检测到物种的样地数
	NAllZero   int     `json:"n_all_zero"`  // 从未检测到的样地数
}

// SiteDiagnostic 是单个样地的模型诊断。
type SiteDiagnostic struct {
	SiteID        string  `json:"site_id"`
	SiteCode      string  `json:"site_code"`
	Visits        int     `json:"visits"`         // 有效访视数
	Detected      int     `json:"detected"`       // 检测到次数
	DetectionRate float64 `json:"detection_rate"` // 观测检测率
	OccupancyProb float64 `json:"occupancy_prob"` // 该样地占据后验概率（含未检测修正）
	Uncertainty   string  `json:"uncertainty"`    // 不确定性来源: insufficient_detection / low_occupancy / balanced
	Contribution  float64 `json:"contribution"`   // 对总体似然的贡献
}

// ExclusionDecision 是负责人做出的排除裁决。
type ExclusionDecision struct {
	ID          string    `json:"id"`
	RunID       string    `json:"run_id"`
	VisitID     string    `json:"visit_id"`
	Reason      string    `json:"reason"` // observer_bias / effort_gap / outside_window / other
	Note        string    `json:"note"`
	Applied     bool      `json:"applied"` // 是否已应用（生成新输入集）
	CreatedAt   time.Time `json:"created_at"`
	AppliedAt   *time.Time `json:"applied_at"`
}

// PublishSnapshot 是一次发布的不可变快照。
type PublishSnapshot struct {
	RunID        string    `json:"run_id"`
	InputSetID   string    `json:"input_set_id"`
	AssumptionID string    `json:"assumption_id"`
	SiteID       string    `json:"site_id"`
	Seed         int64     `json:"seed"`
	FitSummary   string    `json:"fit_summary"`
	ExclusionIDs string    `json:"exclusion_ids"` // 逗号分隔
	VisitIDs     string    `json:"visit_ids"`     // 逗号分隔（输入访视）
	PublishedAt  time.Time `json:"published_at"`
}

// ImportEvent 是一次访视导入的审计记录。
type ImportEvent struct {
	ID        string    `json:"id"`
	Source    string    `json:"source"` // filename or manual
	Total     int       `json:"total"`
	Imported  int       `json:"imported"` // 新增
	Skipped   int       `json:"skipped"`  // 幂等跳过
	Rejected  int       `json:"rejected"` // 校验拒绝
	CreatedAt time.Time `json:"created_at"`
}

// RunComparison 是两次运行发布的差异摘要。
type RunComparison struct {
	BaseRunID  string  `json:"base_run_id"`
	BasePsi    float64 `json:"base_psi"`
	BaseP      float64 `json:"base_p"`
	OtherRunID string  `json:"other_run_id"`
	OtherPsi   float64 `json:"other_psi"`
	OtherP     float64 `json:"other_p"`
	DeltaPsi   float64 `json:"delta_psi"`
	DeltaP     float64 `json:"delta_p"`
	SharedInputs int   `json:"shared_inputs"` // 共享访视数
	Excluded   int     `json:"excluded"`      // 被排除访视数
}
