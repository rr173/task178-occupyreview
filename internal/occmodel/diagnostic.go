package occmodel

import (
	"fmt"
	"math"
	"sort"
)

// OccupancyProb 计算样地「实际占据」的后验概率（给定观测与参数）。
// 贝叶斯规则：
//
//	Pr(occupied | data) = psi * Pr(data | occupied) / Pr(data)
//
// 其中 Pr(data) 即 L_i（样地对数似然的指数）。
func OccupancyProb(h Hist, psi, p float64) float64 {
	if h.D > 0 {
		return 1.0 // 检测到即确定占据
	}
	probData := math.Exp(logLikSingle(h, psi, p))
	if probData <= 0 {
		return 0
	}
	numerator := psi * math.Pow(1-p, float64(h.K))
	return numerator / probData
}

// UncertaintySource 描述样地不确定性的主要来源。
type UncertaintySource string

const (
	UncertaintyDetection UncertaintySource = "insufficient_detection" // 检测不足：占据概率高但检测概率低
	UncertaintyOccupancy UncertaintySource = "low_occupancy"          // 占据不足：估计占据概率本身低
	UncertaintyBalanced  UncertaintySource = "balanced"               // 均衡
	UncertaintyZeroData  UncertaintySource = "no_visits"              // 无有效访视
	UncertaintyDetected  UncertaintySource = "detected"               // 已检测到，无不确定性
)

// Classify 将单个样地归类到不确定性来源。
func Classify(h Hist, psi, p float64) UncertaintySource {
	if h.K == 0 {
		return UncertaintyZeroData
	}
	if h.D > 0 {
		return UncertaintyDetected
	}
	occ := OccupancyProb(h, psi, p)
	// 从未检测到的样地：占据后验概率高 + 检测概率低 => 更可能是「占据但没被看到」。
	if occ >= 0.5 && p < 0.5 {
		return UncertaintyDetection
	}
	if occ < 0.5 {
		return UncertaintyOccupancy
	}
	return UncertaintyBalanced
}

// Contribution 返回样地似然贡献的归一化比例（0-1）。
func Contribution(h Hist, psi, p float64, totalLL float64) float64 {
	ll := logLikSingle(h, psi, p)
	if math.IsInf(totalLL, 0) || math.IsNaN(totalLL) {
		return 0
	}
	// 用 exp(ll - max) 的软max形式避免下溢（此处直接返回相对比例）。
	if ll < totalLL-30 {
		return 0
	}
	return math.Exp(ll - totalLL)
}

// Diagnostics 为全部样地生成诊断。
type Diagnostics struct {
	Psi   float64          `json:"psi"`
	P     float64          `json:"p"`
	Items []DiagnosticItem `json:"items"`
}

// DiagnosticItem 是单样地诊断。
type DiagnosticItem struct {
	SiteID        string            `json:"site_id"`
	K             int               `json:"k"`
	D             int               `json:"d"`
	DetectionRate float64           `json:"detection_rate"`
	OccupancyProb float64           `json:"occupancy_prob"`
	Uncertainty   UncertaintySource `json:"uncertainty"`
	Contribution  float64           `json:"contribution"`
}

// BuildDiagnostics 基于拟合结果生成全样地诊断。
func BuildDiagnostics(hist []Hist, r *Result) (*Diagnostics, error) {
	if r == nil {
		return nil, fmt.Errorf("nil fit result")
	}
	d := &Diagnostics{Psi: r.Psi, P: r.P, Items: make([]DiagnosticItem, 0, len(hist))}
	// 接口与模型输出均按 site_id 稳定升序排列：用 SliceStable 保留等价项的原始相对顺序，
	// 避免非稳定排序导致样地诊断顺序在不同运行/重启间漂移。
	sort.SliceStable(hist, func(i, j int) bool { return hist[i].SiteID < hist[j].SiteID })
	for _, h := range hist {
		rate := 0.0
		if h.K > 0 {
			rate = float64(h.D) / float64(h.K)
		}
		d.Items = append(d.Items, DiagnosticItem{
			SiteID:        h.SiteID,
			K:             h.K,
			D:             h.D,
			DetectionRate: rate,
			OccupancyProb: OccupancyProb(h, r.Psi, r.P),
			Uncertainty:   Classify(h, r.Psi, r.P),
			Contribution:  Contribution(h, r.Psi, r.P, r.LogLik),
		})
	}
	return d, nil
}
