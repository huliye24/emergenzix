package strategy

import (
	"math"
	"testing"
)

// helper to compute kilsr06Softmax probabilities for a logits slice
func kilsr06Softmax(l []float64) []float64 {
	max := l[0]
	for _, v := range l[1:] {
		if v > max {
			max = v
		}
	}
	sums := 0.0
	p := make([]float64, len(l))
	for i, v := range l {
		p[i] = math.Exp(v - max)
		sums += p[i]
	}
	for i := range p {
		p[i] /= sums
	}
	return p
}

// compute expected loss and grad given logits, targets, mask
func kilsr06ExpectedLossGrad(logits [][]float64, targets []int, mask [][]bool) (float64, [][]float64) {
	batch := len(logits)
	grad := make([][]float64, batch)
	var loss float64
	var valid int
	for i := 0; i < batch; i++ {
		p := kilsr06Softmax(logits[i])
		target := targets[i]
		grad[i] = make([]float64, len(logits[i]))
		for j, ok := range mask[i] {
			if !ok {
				grad[i][j] = 0
				continue
			}
			valid++
			if j == target {
				loss += -math.Log(p[j])
			}
			tmp := p[j]
			if j == target {
				tmp -= 1
			}
			grad[i][j] = tmp
		}
	}
	loss /= float64(valid)
	return loss, grad
}

func TestKILSR06Uniform(t *testing.T) {
	logits := [][]float64{{0, 0, 0}, {0, 0, 0}}
	targets := []int{0, 1}
	mask := [][]bool{{true, true, true}, {true, true, true}}
	loss, grad, err := KILSR06Loss(logits, targets, mask)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	exLoss, exGrad := kilsr06ExpectedLossGrad(logits, targets, mask)
	if math.Abs(loss-exLoss) > 1e-12 {
		t.Fatalf("loss %v expected %v", loss, exLoss)
	}
	for i := range grad {
		for j := range grad[i] {
			if math.Abs(grad[i][j]-exGrad[i][j]) > 1e-12 {
				t.Fatalf("grad[%d][%d] %v expected %v", i, j, grad[i][j], exGrad[i][j])
			}
		}
	}
}

func TestKILSR06Masking(t *testing.T) {
	logits := [][]float64{{0.1, 0.2, 0.3}, {1.0, -1.0, 0.0}}
	targets := []int{2, 0}
	mask := [][]bool{{true, false, true}, {true, true, false}}
	loss, grad, err := KILSR06Loss(logits, targets, mask)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	exLoss, exGrad := kilsr06ExpectedLossGrad(logits, targets, mask)
	if math.Abs(loss-exLoss) > 1e-12 {
		t.Fatalf("loss %v expected %v", loss, exLoss)
	}
	for i := range grad {
		for j := range grad[i] {
			if math.Abs(grad[i][j]-exGrad[i][j]) > 1e-12 {
				t.Fatalf("grad[%d][%d] %v expected %v", i, j, grad[i][j], exGrad[i][j])
			}
		}
	}
}

func TestKILSR06InvalidTarget(t *testing.T) {
	logits := [][]float64{{0, 1}}
	targets := []int{2}
	mask := [][]bool{{true, true}}
	_, _, err := KILSR06Loss(logits, targets, mask)
	if err == nil {
		t.Fatalf("expected error for invalid target")
	}
}

func TestKILSR06MismatchedMask(t *testing.T) {
	logits := [][]float64{{0, 1}}
	targets := []int{1}
	mask := [][]bool{{true}}
	_, _, err := KILSR06Loss(logits, targets, mask)
	if err == nil {
		t.Fatalf("expected error for mismatched mask length")
	}
}

func TestKILSR06NonfiniteLogit(t *testing.T) {
	logits := [][]float64{{0, math.NaN()}}
	targets := []int{1}
	mask := [][]bool{{true, true}}
	_, _, err := KILSR06Loss(logits, targets, mask)
	if err == nil {
		t.Fatalf("expected error for nonfinite logits")
	}
}

func TestKILSR06ExtremeLogits(t *testing.T) {
	logits := [][]float64{{100, 0, 0}}
	targets := []int{0}
	mask := [][]bool{{true, true, true}}
	loss, grad, err := KILSR06Loss(logits, targets, mask)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	// Loss should be close to 0 because target is highly probable
	if loss > 1e-3 {
		t.Fatalf("loss too high for extreme logits: %v", loss)
	}
	// Gradient for target should be near 0, others near 0
	for _, g := range grad[0] {
		if math.Abs(g) > 1e-3 {
			t.Fatalf("gradient not near zero: %v", g)
		}
	}
}
