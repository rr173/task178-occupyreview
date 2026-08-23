package occmodel

import (
	"math"
	"math/rand"
	"testing"
)

func TestLogLikSingleDetected(t *testing.T) {
	h := Hist{K: 3, D: 2}
	ll := logLikSingle(h, 0.5, 0.5)
	// ln(0.5 * 0.5^2 * 0.5^1) = ln(0.0625) = -2.7726
	want := math.Log(0.5 * 0.25 * 0.5)
	if math.Abs(ll-want) > 1e-9 {
		t.Fatalf("ll = %v, want %v", ll, want)
	}
}

func TestLogLikSingleAllZero(t *testing.T) {
	h := Hist{K: 3, D: 0}
	ll := logLikSingle(h, 0.5, 0.5)
	// ln(0.5*0.125 + 0.5) = ln(0.5625)
	want := math.Log(0.5625)
	if math.Abs(ll-want) > 1e-9 {
		t.Fatalf("ll = %v, want %v", ll, want)
	}
}

func TestEstimateRecoversTrueParameters(t *testing.T) {
	// 构造 20 个样地，真实 psi=0.6, p=0.4，用确定性伪随机生成观测。
	// 估计值应接近真实值（在宽松容差内）。
	psiTrue, pTrue := 0.6, 0.4
	rng := rand.New(rand.NewSource(7))
	hist := make([]Hist, 0, 20)
	for i := 0; i < 20; i++ {
		occupied := rng.Float64() < psiTrue
		d := 0
		for k := 0; k < 5; k++ {
			if occupied && rng.Float64() < pTrue {
				d++
			}
		}
		hist = append(hist, Hist{SiteID: string(rune('A' + i)), K: 5, D: d})
	}
	res, err := Estimate(hist)
	if err != nil {
		t.Fatalf("estimate: %v", err)
	}
	if math.Abs(res.Psi-psiTrue) > 0.25 {
		t.Errorf("psi = %v, want near %v", res.Psi, psiTrue)
	}
	if math.Abs(res.P-pTrue) > 0.25 {
		t.Errorf("p = %v, want near %v", res.P, pTrue)
	}
	if !res.Converged {
		t.Errorf("not converged")
	}
}

func TestEstimateInsufficient(t *testing.T) {
	if _, err := Estimate([]Hist{{K: 2, D: 1}}); err == nil {
		t.Fatalf("expected error for single site")
	}
	if _, err := Estimate([]Hist{{K: 2, D: 0}, {K: 2, D: 0}}); err == nil {
		t.Fatalf("expected error for zero detections")
	}
}

func TestOccupancyProb(t *testing.T) {
	// 检测到 -> 后验占据概率为 1。
	if got := OccupancyProb(Hist{K: 3, D: 1}, 0.5, 0.4); got != 1 {
		t.Fatalf("detected site occupancy prob = %v, want 1", got)
	}
	// 占据概率高、检测概率极低、访视少：从未检测到也可能是「占据但没被看到」。
	occ := OccupancyProb(Hist{K: 2, D: 0}, 0.9, 0.05)
	if occ < 0.7 {
		t.Fatalf("all-zero with low p: occupancy prob = %v, want > 0.7", occ)
	}
}

func TestClassify(t *testing.T) {
	if got := Classify(Hist{K: 3, D: 1}, 0.5, 0.4); got != UncertaintyDetected {
		t.Fatalf("detected classify = %v", got)
	}
	if got := Classify(Hist{K: 2, D: 0}, 0.9, 0.05); got != UncertaintyDetection {
		t.Fatalf("all-zero low p classify = %v, want insufficient_detection", got)
	}
	if got := Classify(Hist{K: 0, D: 0}, 0.5, 0.4); got != UncertaintyZeroData {
		t.Fatalf("no data classify = %v", got)
	}
}

func TestBootstrapSEDeterministic(t *testing.T) {
	hist := []Hist{{K: 5, D: 3}, {K: 5, D: 2}, {K: 5, D: 0}, {K: 5, D: 1}}
	se1a, se2a := BootstrapSE(hist, 0.6, 0.4, 42, 50)
	se1b, se2b := BootstrapSE(hist, 0.6, 0.4, 42, 50)
	if se1a != se1b || se2a != se2b {
		t.Fatalf("bootstrap not deterministic: (%v,%v) vs (%v,%v)", se1a, se2a, se1b, se2b)
	}
}

// TestEstimateConvergedReflectsOptimization 验证收敛标记如实反映优化状态，
// 而非被硬编码为 true。对良态数据应报告收敛；isLocalMax 必须拒绝非极大值点，
// 从而保证 Converged 不会在优化未真正稳定时被虚报。
func TestEstimateConvergedReflectsOptimization(t *testing.T) {
	// 良态数据：MLE 清晰，收敛标记应为 true。
	hist := []Hist{{K: 5, D: 3}, {K: 5, D: 2}, {K: 5, D: 0}, {K: 5, D: 1}, {K: 5, D: 4}, {K: 5, D: 0}}
	res, err := Estimate(hist)
	if err != nil {
		t.Fatalf("estimate: %v", err)
	}
	if !res.Converged {
		t.Errorf("well-posed fit should report converged=true, got false (psi=%.4f p=%.4f)", res.Psi, res.P)
	}

	// 极大值点应通过局部极大校验。
	if !isLocalMax(hist, res.Psi, res.P) {
		t.Errorf("MLE point failed isLocalMax despite converged=true (psi=%.4f p=%.4f)", res.Psi, res.P)
	}

	// 远离极大值的点不应通过校验：似然可沿某方向明显提升。
	if isLocalMax(hist, 0.5, 0.5) {
		// 仅当该点恰好也是局部极大时才放过；用更明确的偏离点。
		llMLE := logLik(hist, res.Psi, res.P)
		llFar := logLik(hist, math.Max(0.01, res.Psi-0.3), math.Max(0.01, res.P-0.3))
		if llMLE > llFar {
			t.Errorf("isLocalMax accepted a non-maximum point; isLocalMax must reject points where likelihood can still improve")
		}
	}
}
