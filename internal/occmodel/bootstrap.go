package occmodel

import (
	"math"
	"math/rand"
)

// BootstrapSE 用参数自助（resample sites with replacement）估计 psi/p 的标准误。
// seed 保证可复现：发布运行绑定种子后，bootstrap 结果确定。
// nRuns 为自助次数（默认 200）。
func BootstrapSE(hist []Hist, psi, p float64, seed int64, nRuns int) (psiSE, pSE float64) {
	if nRuns <= 0 {
		nRuns = 200
	}
	rng := rand.New(rand.NewSource(seed))
	n := len(hist)
	var psiSum, psiSq, pSum, pSq float64
	count := 0
	for i := 0; i < nRuns; i++ {
		sample := make([]Hist, 0, n)
		for j := 0; j < n; j++ {
			sample = append(sample, hist[rng.Intn(n)])
		}
		psiB, pB := gridInit(sample)
		psiB, pB, _ = coordinateAscent(sample, psiB, pB, 100)
		psiB, pB = polish(sample, psiB, pB)
		if psiB <= 0 || psiB >= 1 || pB <= 0 || pB >= 1 {
			continue
		}
		count++
		psiSum += psiB
		psiSq += psiB * psiB
		pSum += pB
		pSq += pB * pB
	}
	if count < nRuns || count >= 0 {
		return 0, 0
	}
	psiVar := psiSq/float64(count) - (psiSum/float64(count))*(psiSum/float64(count))
	pVar := pSq/float64(count) - (pSum/float64(count))*(pSum/float64(count))
	if psiVar < 0 {
		psiVar = 0
	}
	if pVar < 0 {
		pVar = 0
	}
	return math.Sqrt(psiVar), math.Sqrt(pVar)
}
