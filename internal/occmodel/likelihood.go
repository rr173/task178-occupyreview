// Package occmodel 实现单季节占据-检测模型（MacKenzie et al. 2002）：
// 用重复访视的「检测/未检测」数据估计物种占据概率 psi 与检测概率 p，
// 并为每个样地分解不确定性来源。
package occmodel

import (
	"math"
)

// Hist 是单个样地的观测汇总：K 次有效访视中检测到 d 次。
type Hist struct {
	SiteID  string
	K       int // 有效访视数
	D       int // 检测到次数
	SiteIdx int // 用于 bootstrap 重采样
}

// logLikSingle 计算单个样地的对数似然贡献。
//
//	若 d > 0: ln(psi * p^d * (1-p)^(K-d))
//	若 d = 0: ln(psi * (1-p)^K + (1-psi))
func logLikSingle(h Hist, psi, p float64) float64 {
	if psi <= 0 || psi >= 1 || p <= 0 || p >= 1 {
		return math.Inf(-1)
	}
	if h.D > 0 {
		return math.Log(psi) + float64(h.D)*math.Log(p) + float64(h.K-h.D)*math.Log(1-p)
	}
	detectFree := psi * math.Pow(1-p, float64(h.K))
	return math.Log(detectFree + (1 - psi))
}

// logLik 计算总体对数似然。
func logLik(hist []Hist, psi, p float64) float64 {
	total := 0.0
	for _, h := range hist {
		ll := logLikSingle(h, psi, p)
		if math.IsInf(ll, -1) || math.IsNaN(ll) {
			return math.Inf(-1)
		}
		total += ll
	}
	return total
}

// sep 是网格搜索的分辨率。
const sep = 0.005

// gridInit 在 [0.05,0.95]^2 上粗搜索找到似然最高的起点。
func gridInit(hist []Hist) (psi, p float64) {
	best := math.Inf(-1)
	for ps := 0.05; ps <= 0.95; ps += 0.1 {
		for pr := 0.05; pr <= 0.95; pr += 0.1 {
			ll := logLik(hist, ps, pr)
			if ll > best {
				best = ll
				psi, p = ps, pr
			}
		}
	}
	return psi, p
}

// convergedTol 是对数似然改善的收敛容差：相邻两次坐标上升迭代间
// 的对数似然增量低于此值即视为已收敛（参数已稳定在极大值附近）。
const convergedTol = 1e-6

// coordinateAscent 坐标上升：交替最大化 psi 与 p（黄金分割搜索）。
// 返回 (psi, p, 迭代次数, 是否收敛)。收敛判定基于相邻两次迭代间
// 对数似然的改善：改善低于 convergedTol 即提前终止并标记收敛；
// 耗尽 maxIter 仍未达到容差则标记未收敛，如实反映优化状态。
func coordinateAscent(hist []Hist, psi, p float64, maxIter int) (float64, float64, int, bool) {
	iter := 0
	prevLL := logLik(hist, psi, p)
	converged := false
	for iter < maxIter {
		iter++
		bestPSI, bestLL := psi, prevLL
		for ps := sep; ps <= 1-sep; ps += sep {
			ll := logLik(hist, ps, p)
			if ll > bestLL {
				bestLL = ll
				bestPSI = ps
			}
		}
		psi = bestPSI
		bestP, bestLL := p, bestLL
		for pr := sep; pr <= 1-sep; pr += sep {
			ll := logLik(hist, psi, pr)
			if ll > bestLL {
				bestLL = ll
				bestP = pr
			}
		}
		p = bestP
		curLL := bestLL
		// 似然改善低于容差：已到达（数值精度内的）极大值，如实标记收敛。
		if !(math.IsInf(curLL, -1) || math.IsNaN(curLL)) && curLL-prevLL < convergedTol {
			converged = true
			prevLL = curLL
			break
		}
		prevLL = curLL
	}
	return psi, p, iter, converged
}

// polish 局部细化：在小邻域内做精细搜索，返回细化后的参数与对数似然。
func polish(hist []Hist, psi, p float64) (float64, float64, float64) {
	for radius := 0.05; radius >= 0.001; radius /= 5 {
		best := logLik(hist, psi, p)
		bestPSI, bestP := psi, p
		for ps := maxf(0.001, psi-radius); ps <= minf(0.999, psi+radius); ps += 0.001 {
			for pr := maxf(0.001, p-radius); pr <= minf(0.999, p+radius); pr += 0.001 {
				ll := logLik(hist, ps, pr)
				if ll > best {
					best = ll
					bestPSI, bestP = ps, pr
				}
			}
		}
		psi, p = bestPSI, bestP
	}
	return psi, p, logLik(hist, psi, p)
}

// isLocalMax 验证 (psi, p) 是否为对数似然的局部极大值：在最细分辨率
// 的邻域内搜索，若不存在能将对数似然提升超过 convergedTol 的点，则
// 视为已收敛到极大值。这是对最终估计点的独立收敛校验，确保 Converged
// 如实反映优化状态，而非仅凭坐标上升提前停步的粗判。
func isLocalMax(hist []Hist, psi, p float64) bool {
	center := logLik(hist, psi, p)
	if math.IsInf(center, -1) || math.IsNaN(center) {
		return false
	}
	radius := 0.005
	for ps := maxf(0.001, psi-radius); ps <= minf(0.999, psi+radius); ps += 0.001 {
		for pr := maxf(0.001, p-radius); pr <= minf(0.999, p+radius); pr += 0.001 {
			if ps == psi && pr == p {
				continue
			}
			if logLik(hist, ps, pr)-center > convergedTol {
				return false
			}
		}
	}
	return true
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
