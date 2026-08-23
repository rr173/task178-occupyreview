package occmodel

import (
	"math"
	"math/rand"
)

// BootstrapSE 用参数自助（resample sites with replacement）估计 psi/p 的标准误。
// seed 保证可复现：发布运行绑定种子后，bootstrap 结果确定。
// nRuns 为自助次数（默认 200）。
//
// 部分重采样会退化为不可识别样本（例如无任何检测），其 MLE 落到边界
// (psi,p ∈ {0,1})。这类样本不提供有效标准误信息，应跳过而非丢弃全部自助结果：
// 只要仍保留足够多的有效重复样本，就基于它们计算样本标准误；仅当有效样本
// 数低于下限时（结果不稳定）才回退为零，交由调用方使用数值 Hessian 标准误。
func BootstrapSE(hist []Hist, psi, p float64, seed int64, nRuns int) (psiSE, pSE float64) {
	if nRuns <= 0 {
		nRuns = 200
	}
	rng := rand.New(rand.NewSource(seed))
	n := len(hist)
	// 有效下限：自助标准误至少需要若干个非平凡重复样本才稳定。
	const minValid = 2

	var psiSum, pSum float64
	psiVals := make([]float64, 0, nRuns)
	pVals := make([]float64, 0, nRuns)
	for i := 0; i < nRuns; i++ {
		sample := make([]Hist, 0, n)
		detected := 0
		for j := 0; j < n; j++ {
			h := hist[rng.Intn(n)]
			if h.D > 0 {
				detected++
			}
			sample = append(sample, h)
		}
		// 跳过不可识别样本：无任何样地被检测到时 psi 不可识别，
		// 其 MLE 会被推到边界且不携带有效标准误信息。
		if detected == 0 {
			continue
		}
		psiB, pB := gridInit(sample)
		psiB, pB, _ = coordinateAscent(sample, psiB, pB, 100)
		psiB, pB = polish(sample, psiB, pB)
		// 跳过退化为边界的样本：它们不携带可识别的参数信息。
		if psiB <= 0 || psiB >= 1 || pB <= 0 || pB >= 1 {
			continue
		}
		psiVals = append(psiVals, psiB)
		pVals = append(pVals, pB)
		psiSum += psiB
		pSum += pB
	}
	count := len(psiVals)
	if count < minValid {
		return 0, 0
	}

	// 样本标准误：用 N-1（无偏样本方差）对有效自助重复样本求标准差。
	psiMean := psiSum / float64(count)
	pMean := pSum / float64(count)
	var psiSS, pSS float64
	for i, psiB := range psiVals {
		psiSS += (psiB - psiMean) * (psiB - psiMean)
		pSS += (pVals[i] - pMean) * (pVals[i] - pMean)
	}
	psiVar := psiSS / float64(count-1)
	pVar := pSS / float64(count-1)
	if psiVar < 0 {
		psiVar = 0
	}
	if pVar < 0 {
		pVar = 0
	}
	return math.Sqrt(psiVar), math.Sqrt(pVar)
}
