package strategy

import (
	"math"
	"testing"
)

func killc03Input() KILLC03Input {
	return KILLC03Input{C: [][]float64{{1, 0}, {0, 3}}, R: []float64{2, 4}, Q: 0, Lambda: 1,
		W: []float64{0, 0}, Lo: []float64{-5, -5}, Hi: []float64{5, 5}, Iterations: 50}
}

func TestKILLC03UnconstrainedHandReference(t *testing.T) {
	in := killc03Input()
	res, err := KILLC03CoordinateUpdate(in)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != KILLC03StatusOK || math.Abs(res.W[0]-1) > 1e-12 || math.Abs(res.W[1]-1) > 1e-12 {
		t.Fatalf("wrong optimum: %+v", res)
	}
	if math.Abs(res.Objective-(-6)) > 1e-11 || res.KKTResidual > 1e-10 {
		t.Fatalf("wrong objective/KKT: %+v", res)
	}
	if in.W[0] != 0 || in.W[1] != 0 {
		t.Fatal("input mutated")
	}
}

func TestKILLC03BoundsAndFixedCoordinate(t *testing.T) {
	in := killc03Input()
	in.Lo = []float64{0, 0}
	in.Hi = []float64{0.5, 0.5}
	res, err := KILLC03CoordinateUpdate(in)
	if err != nil || math.Abs(res.W[0]-0.5) > 1e-12 || math.Abs(res.W[1]-0.5) > 1e-12 {
		t.Fatalf("box clamp wrong: %+v err=%v", res, err)
	}
	in.Lo[0], in.Hi[0] = 0.25, 0.25
	in.W[0] = 0.25
	res, err = KILLC03CoordinateUpdate(in)
	if err != nil || res.W[0] != 0.25 {
		t.Fatalf("fixed coordinate wrong: %+v err=%v", res, err)
	}
}

func TestKILLC03KKTSignAtBounds(t *testing.T) {
	in := KILLC03Input{C: [][]float64{{1}}, R: []float64{10}, Lambda: 1, W: []float64{0}, Lo: []float64{0}, Hi: []float64{1}, Iterations: 10}
	res, err := KILLC03CoordinateUpdate(in)
	if err != nil || res.W[0] != 1 || res.KKTResidual != 0 {
		t.Fatalf("upper bound KKT sign wrong: %+v err=%v", res, err)
	}
}

func TestKILLC03InvalidNonfiniteAndOverflow(t *testing.T) {
	in := killc03Input()
	in.C[0][0] = math.NaN()
	if _, err := KILLC03CoordinateUpdate(in); err == nil {
		t.Fatal("NaN matrix must reject")
	}
	in = killc03Input()
	in.Lo[0] = 2
	in.Hi[0] = 1
	if _, err := KILLC03CoordinateUpdate(in); err == nil {
		t.Fatal("lo>hi must reject")
	}
	in = killc03Input()
	in.W[0] = math.MaxFloat64
	in.R[0] = math.MaxFloat64
	in.C[0][0] = math.MaxFloat64
	in.Lambda = 1
	if _, err := KILLC03CoordinateUpdate(in); err == nil {
		t.Fatal("overflow must reject")
	}
	in = killc03Input()
	in.Lambda = 0
	if _, err := KILLC03CoordinateUpdate(in); err == nil {
		t.Fatal("zero lambda must reject")
	}
}
