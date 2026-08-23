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
	// 可识别数据应产生非零标准误：旧实现因弃样本逻辑错误恒返回 0。
	if se1a <= 0 || se2a <= 0 {
		t.Fatalf("expected nonzero SE for identifiable data, got psiSE=%v pSE=%v", se1a, se2a)
	}
	// 标准误应在合理量级内（< 1，参数空间宽度）。
	if se1a >= 1 || se2a >= 1 {
		t.Fatalf("SE out of range: psiSE=%v pSE=%v", se1a, se2a)
	}
}

func TestBootstrapSEUnidentifiable(t *testing.T) {
	// 全零检测：psi 不可识别，bootstrap 无有效重复样本 -> 回退为 0。
	degen := []Hist{{K: 5, D: 0}, {K: 5, D: 0}}
	psiSE, pSE := BootstrapSE(degen, 0.5, 0.5, 1, 20)
	if psiSE != 0 || pSE != 0 {
		t.Fatalf("unidentifiable bootstrap should fall back to 0, got (%v,%v)", psiSE, pSE)
	}
}
