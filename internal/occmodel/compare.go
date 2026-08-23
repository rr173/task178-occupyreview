package occmodel

import (
	"fmt"
	"math"
)

// round4 将 x 保留 4 位小数，采用对称四舍五入（round half away from zero），
// 使正负数按相同规则舍入：0.56789 -> 0.5679, -0.56789 -> -0.5679。
func round4(x float64) float64 {
	return math.Round(x*10000) / 10000
}

// Compare 比较两次拟合结果，量化参数差异。
func Compare(base, other *Result, baseRunID, otherRunID string, sharedInputs, excluded int) map[string]any {
	if base == nil || other == nil {
		return nil
	}
	return map[string]any{
		"base_run_id":   baseRunID,
		"other_run_id":  otherRunID,
		"base_psi":      round4(base.Psi),
		"other_psi":     round4(other.Psi),
		"delta_psi":     round4(other.Psi - base.Psi),
		"base_p":        round4(base.P),
		"other_p":       round4(other.P),
		"delta_p":       round4(other.P - base.P),
		"shared_inputs": sharedInputs,
		"excluded":      excluded,
	}
}

// Summarize 生成人类可读的拟合摘要。
func Summarize(r *Result) string {
	return fmt.Sprintf("psi=%.4f(se %.4f) p=%.4f(se %.4f) ll=%.4f sites=%d visits=%d detected=%d allzero=%d conv=%v iter=%d",
		r.Psi, r.PsiSE, r.P, r.PSE, r.LogLik, r.NSites, r.NVisits, r.NDetected, r.NAllZero, r.Converged, r.Iterations)
}
