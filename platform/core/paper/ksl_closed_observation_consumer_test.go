package paper

import (
	"crypto/sha256"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func ksl144Obs(symbol string, state int, t1, t4 string, side domain.Side, source string) domain.KSLClosedObservation {
	return domain.KSLClosedObservation{Instrument: symbol, AsOfMs: 200, CloseMs: 100, State: state, Label: fmt.Sprintf("%06b", state), Side: side, Trend1D: t1, Trend4H: t4, Source: source, DataHash: fmt.Sprintf("%x", sha256.Sum256([]byte("synthetic"))), ContractVersion: domain.ContractVersionKslClosedObservation}
}
func TestKSL144ExplicitDirection(t *testing.T) {
	for _, v := range []struct {
		state  int
		t1, t4 string
		side   domain.Side
		want   string
	}{{63, "up", "up", domain.Long, "long"}, {48, "up", "up", domain.Long, "long"}, {0, "down", "down", domain.Short, "short"}, {2, "down", "down", domain.Short, "short"}, {0, "range", "range", domain.Flat, "hold"}, {1, "range", "unknown", domain.Flat, "hold"}, {32, "up", "range", domain.Flat, "hold"}} {
		for _, src := range []string{"synthetic", "historical", "paper"} {
			o := ksl144Obs("BTCUSDT", v.state, v.t1, v.t4, v.side, src)
			r := ProcessKSLClosedObservation(o)
			if r != (Decision{Instrument: "BTCUSDT", Timestamp: 100, Type: "DECISION", Info: v.want}) {
				t.Fatal(o, r)
			}
		}
	}
}
func TestKSL144Invalid(t *testing.T) {
	for _, mut := range []func(*domain.KSLClosedObservation){func(o *domain.KSLClosedObservation) { o.DataHash = "bad" }, func(o *domain.KSLClosedObservation) { o.AsOfMs = 99 }, func(o *domain.KSLClosedObservation) { o.Source = "live" }, func(o *domain.KSLClosedObservation) { o.Side = domain.Side(99) }, func(o *domain.KSLClosedObservation) { o.Label = "000000" }, func(o *domain.KSLClosedObservation) { o.Trend4H = "range" }, func(o *domain.KSLClosedObservation) { o.ContractVersion = "v0" }, func(o *domain.KSLClosedObservation) { o.Instrument = "" }} {
		o := ksl144Obs("BTCUSDT", 63, "up", "up", domain.Long, "synthetic")
		mut(&o)
		r := ProcessKSLClosedObservation(o)
		if r != (Decision{Type: "FAILURE", Info: "invalid closed observation"}) {
			t.Fatal(o, r)
		}
	}
}
func TestKSL144CallerLedger(t *testing.T) {
	ledger := NewDecisionLedger()
	a := ProcessKSLClosedObservation(ksl144Obs("BTCUSDT", 0, "down", "down", domain.Short, "synthetic"))
	b := ProcessKSLClosedObservation(ksl144Obs("ETHUSDT", 0, "range", "range", domain.Flat, "historical"))
	if len(ledger.Entries()) != 0 {
		t.Fatal("adapter mutated ledger")
	}
	ledger.Append(a)
	ledger.Append(a)
	ledger.Append(b)
	got := ledger.Entries()
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatal(got)
	}
	got[0].Info = "mutated"
	if ledger.Entries()[0] != a {
		t.Fatal("ledger alias")
	}
	if legacy := ProcessClose(CloseState{State: 0, Last4HCloseMs: 100}); legacy.Type != "FAILURE" {
		t.Fatal("legacy changed", legacy)
	}
}
