package strategy

import (
	"math"
	"testing"
)

func T900x354c044Event() T900x354C044Event {
	return T900x354C044Event{ID: "CPI", EventMs: 1000, AvailableMs: 1001, Actual: 0.4, Expected: 0.2, Revised: 0.3, Registered: true, HasExpectation: true}
}

func TestT900x354C044MacroSurprisePositiveNegativeAndRevisionIgnored(t *testing.T) {
	e := T900x354c044Event()
	res, err := T900x354C044EvaluateMacroSurprise(e, 2000)
	if err != nil || res.Status != "OK" || math.Abs(res.Surprise-0.2) > 1e-12 || res.Direction != 1 || res.UsedRevision {
		t.Fatalf("positive surprise wrong: %+v err=%v", res, err)
	}
	revised := e
	revised.Revised = 0.9
	res2, _ := T900x354C044EvaluateMacroSurprise(revised, 2000)
	if res2.Surprise != res.Surprise {
		t.Fatal("revision changed surprise")
	}
	neg := e
	neg.Actual = 0.1
	res3, _ := T900x354C044EvaluateMacroSurprise(neg, 2000)
	if res3.Direction != -1 || math.Abs(res3.Surprise+0.1) > 1e-12 {
		t.Fatalf("negative surprise wrong: %+v", res3)
	}
}

func TestT900x354C044MacroSurpriseUnknownAndInvalid(t *testing.T) {
	e := T900x354c044Event()
	e.Registered = false
	res, err := T900x354C044EvaluateMacroSurprise(e, 2000)
	if err != nil || res.Status != "UNKNOWN" {
		t.Fatalf("unregistered event must be UNKNOWN: %+v err=%v", res, err)
	}
	e = T900x354c044Event()
	e.AvailableMs = 3000
	res, err = T900x354C044EvaluateMacroSurprise(e, 2000)
	if err != nil || res.Status != "UNKNOWN" {
		t.Fatalf("future availability must be UNKNOWN: %+v err=%v", res, err)
	}
	e = T900x354c044Event()
	e.HasExpectation = false
	res, _ = T900x354C044EvaluateMacroSurprise(e, 2000)
	if res.Status != "UNKNOWN" {
		t.Fatalf("missing ex-ante expectation must be UNKNOWN: %+v", res)
	}
	e = T900x354c044Event()
	if _, err := T900x354C044EvaluateMacroSurprise(e, 0); err == nil {
		t.Fatal("invalid cutoff must reject")
	}
}
