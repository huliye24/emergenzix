package strategy

import (
	"math"
	"testing"
)

func TestKILMT07BasicAccumulator(t *testing.T) {
	acc, err := NewKILMT07TopKAccumulator(3, 0.5)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err = acc.Add("1", 10, true); err != nil {
		t.Fatalf("add err: %v", err)
	}
	acc.Add("2", 20, true)
	acc.Add("3", 30, true)

	if acc.Support() != 3 {
		t.Fatalf("support %d", acc.Support())
	}
	if !acc.IsComplete() {
		t.Fatal("expected complete")
	}
	if acc.Max() != 30 {
		t.Fatalf("max %v", acc.Max())
	}
	if acc.Mean() != 20 {
		t.Fatalf("mean %v", acc.Mean())
	}
	if acc.Blended() != 25 {
		t.Fatalf("blended %v", acc.Blended())
	}
}

func TestKILMT07UnknownAndDuplicates(t *testing.T) {
	acc, _ := NewKILMT07TopKAccumulator(2, 0.5)
	acc.Add("a", 5, true)
	acc.Add("b", 6, false) // unknown
	acc.Add("a", 5, true)  // duplicate

	if acc.Support() != 1 {
		t.Fatalf("support %d", acc.Support())
	}
	if acc.UnknownCount() != 1 {
		t.Fatalf("unknown %d", acc.UnknownCount())
	}
}

func TestKILMT07NegativeAndZero(t *testing.T) {
	acc, _ := NewKILMT07TopKAccumulator(2, 0.5)
	acc.Add("x", -5, true)
	acc.Add("y", 0, true)

	if acc.NegativeCount() != 1 || acc.ZeroCount() != 1 {
		t.Fatalf("n/0 counts %d/%d", acc.NegativeCount(), acc.ZeroCount())
	}
	if !acc.IsComplete() {
		t.Fatal("expected complete")
	}
	if acc.Max() != 0 {
		t.Fatalf("max %v", acc.Max())
	}
}

func TestKILMT07BetaEndpoints(t *testing.T) {
	acc, _ := NewKILMT07TopKAccumulator(2, 0)
	acc.Add("1", 10, true)
	acc.Add("2", 20, true)

	if math.Abs(acc.Max()-acc.Blended()) > 1e-12 {
		t.Fatalf("beta0 blended should equal max: %v", acc.Blended())
	}

	acc2, _ := NewKILMT07TopKAccumulator(2, 1)
	acc2.Add("1", 10, true)
	acc2.Add("2", 20, true)
	if math.Abs(acc2.Mean()-acc2.Blended()) > 1e-12 {
		t.Fatalf("beta1 blended should equal mean: %v", acc2.Blended())
	}
}

func TestKILMT07KGreaterThanCount(t *testing.T) {
	acc, _ := NewKILMT07TopKAccumulator(5, 0.5)
	acc.Add("1", 10, true)
	acc.Add("2", 20, true)
	acc.Add("3", 30, true)

	if acc.Max() != 30 {
		t.Fatalf("max %v", acc.Max())
	}
	if math.Abs(acc.Mean()-20) > 1e-12 {
		t.Fatalf("mean %v", acc.Mean())
	}
}
