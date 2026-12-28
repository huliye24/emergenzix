package strategy

import (
	"math"
	"testing"
)

func TestKRAC059KRAClassicC059CollarAndBaseline(t *testing.T) {
	res, err := KRAC059KRAClassicC059Collar(100, 90, 120, 5, 2, 4, 130)
	if err != nil {
		t.Fatal(err)
	}
	if res.CollarPayoff != 20 || res.CollarNet != 17 {
		t.Fatalf("capped upside wrong: %+v", res)
	}
	if res.SinglePutNet != 26 {
		t.Fatalf("single put baseline wrong: %+v", res)
	}
	down, err := KRAC059KRAClassicC059Collar(100, 90, 120, 5, 2, 4, 70)
	if err != nil || down.CollarNet != -13 || down.ProtectedFloor != -13 || math.Abs(down.CollarNet-down.ProtectedFloor) > 1e-12 {
		t.Fatalf("protected floor wrong: %+v err=%v", down, err)
	}
}

func TestKRAC059KRAClassicC059MiddleAndInvalid(t *testing.T) {
	mid, err := KRAC059KRAClassicC059Collar(100, 90, 120, 5, 2, 4, 105)
	if err != nil || mid.CollarNet != 2 {
		t.Fatalf("middle payoff wrong: %+v err=%v", mid, err)
	}
	if _, err := KRAC059KRAClassicC059Collar(100, 120, 90, 5, 2, 4, 100); err == nil {
		t.Fatal("lower >= upper must reject")
	}
	if _, err := KRAC059KRAClassicC059Collar(100, 90, 120, -1, 2, 4, 100); err == nil {
		t.Fatal("negative premium must reject")
	}
	if _, err := KRAC059KRAClassicC059Collar(100, 90, 120, math.NaN(), 2, 4, 100); err == nil {
		t.Fatal("NaN premium must reject")
	}
}
