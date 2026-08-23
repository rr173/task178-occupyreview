package occmodel

import (
	"fmt"
	"math"
)

// Result 是一次拟合的完整结果。
type Result struct {
	Psi        float64 // 占据概率 MLE
	PsiSE      float64 // 占据概率标准误
	P          float64 // 检测概率 MLE
	PSE        float64 // 检测概率标准误
	LogLik     float64 // 最大对数似然
	Converged  bool
	Iterations int
	NSites     int
	NVisits    int
	NDetected  int // 至少检测到一次的样地数
	NAllZero   int // 从未检测到的样地数
}

// Estimate 拟合占据-检测模型：
// 1. 网格搜索初始化；2. 坐标上升；3. 局部细化；
// 4. 数值 Hessian 求标准误。
// 输入至少需要 2 个样地且 1 个样地有检测，否则返回 ErrInsufficientData。
func Estimate(hist []Hist) (*Result, error) {
	if len(hist) < 2 {
		return nil, fmt.Errorf("%w: at least 2 sites required, got %d", ErrInsufficient, len(hist))
	}
	detected := 0
	visits := 0
	for _, h := range hist {
		visits += h.K
		if h.D > 0 {
			detected++
		}
	}
	if detected == 0 {
		return nil, fmt.Errorf("%w: no site ever detected, psi is not identifiable", ErrInsufficient)
	}
	if detected == len(hist) {
		// 全部样地都检测到：psi 的上界估计趋向 1，仍可估计但需提示。
	}

	psi0, p0 := gridInit(hist)
	psi, p, iters, caConv := coordinateAscent(hist, psi0, p0, 200)
	psi, p, ll := polish(hist, psi, p)
	// 收敛标记如实反映优化状态：最终估计点须通过对数似然的局部极大值
	// 校验（邻域内无可提升超过容差的点）。仅凭坐标上升提前停步不足为据，
	// 细化后再做独立的 isLocalMax 校验，确保 Converged 不被虚报。
	converged := caConv && isLocalMax(hist, psi, p)

	psiSE := numericalSE(hist, psi, p, true)
	pSE := numericalSE(hist, psi, p, false)

	return &Result{
		Psi:        psi,
		PsiSE:      psiSE,
		P:          p,
		PSE:        pSE,
		LogLik:     ll,
		Converged:  converged,
		Iterations: iters,
		NSites:     len(hist),
		NVisits:    visits,
		NDetected:  detected,
		NAllZero:   len(hist) - detected,
	}, nil
}

// numericalSE 用一维剖面似然的数值二阶导估计标准误。
// forPsi=true 时对 psi 求二阶导，否则对 p。
func numericalSE(hist []Hist, psi, p float64, forPsi bool) float64 {
	h := 0.01
	var f func(x float64) float64
	if forPsi {
		f = func(x float64) float64 { return logLik(hist, x, p) }
	} else {
		f = func(x float64) float64 { return logLik(hist, psi, x) }
	}
	center := psi
	if !forPsi {
		center = p
	}
	lo := maxf(0.01, center-h)
	hi := minf(0.99, center+h)
	// 二阶差分
	second := (f(hi) - 2*f(center) + f(lo)) / ((hi - lo) / 2 * (hi - lo) / 2)
	if second >= 0 {
		return 0.5 // 曲率异常，给出保守上界
	}
	se := math.Sqrt(-1.0 / second)
	if math.IsNaN(se) || se > 1 {
		return 0.5
	}
	return se
}

// ErrInsufficient 数据不足以拟合模型。
var ErrInsufficient = fmt.Errorf("insufficient data for occupancy model")
