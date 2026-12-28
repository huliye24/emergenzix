package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"reflect"
	"testing"
)

func TestT900x355ClassicC041_IDandVersion(t *testing.T) {
	s := T900x355NewClassicC041Strategy()
	if got := s.ID(); got != "kra_classic_c041" {
		t.Fatalf("unexpected ID: %s", got)
	}
	if s.Version() != 1 {
		t.Fatalf("unexpected version: %d", s.Version())
	}
}

func TestT900x355ClassicC041_OnBar_OfflineWait(t *testing.T) {
	s := T900x355NewClassicC041Strategy()
	for _, close := range []float64{100, 100.6, 99} {
		d := s.OnBar(Context{}, domain.Bar{Instrument: "ABC", Close: close})
		if len(d) != 1 || d[0].Kind != domain.DecisionWait {
			t.Fatal(d)
		}
	}
}

func TestT900x355ClassicC041_OnBar_WaitForSmallChange(t *testing.T) {
	s := T900x355NewClassicC041Strategy()

	// Establish two bars with small 0.4% rise.
	bar1 := domain.Bar{Instrument: "XYZ", Close: 200}
	s.OnBar(Context{}, bar1)
	bar2 := domain.Bar{Instrument: "XYZ", Close: 200.8} // +0.4%
	dec2 := s.OnBar(Context{}, bar2)
	if len(dec2) != 1 || dec2[0].Kind != domain.DecisionWait {
		t.Fatalf("expected wait decision for 0.4%% rise, got %v", dec2)
	}

	// Then a 0.4% drop should also wait.
	bar3 := domain.Bar{Instrument: "XYZ", Close: 200.4} // -0.2% from previous
	dec3 := s.OnBar(Context{}, bar3)
	if len(dec3) != 1 || dec3[0].Kind != domain.DecisionWait {
		t.Fatalf("expected wait decision for small decrease, got %v", dec3)
	}
}

func TestC041LegacyNoProposal(t *testing.T) {
	s := T900x355NewClassicC041Strategy()
	for _, b := range []domain.Bar{{Instrument: "A", Close: 0}, {Instrument: "B", Close: 100}, {Instrument: "A", Close: 0}, {Instrument: "A", Close: 101}} {
		d := s.OnBar(Context{}, b)
		if len(d) != 1 || d[0].Kind != domain.DecisionWait || d[0].Side != domain.Flat || d[0].RiskUSDT != 0 {
			t.Fatalf("offline research produced entry proposal: %+v", d)
		}
	}
}

func c041Fixture() (C041Plan, []C041Shock) {
	id := C041Identity{"SYNTHETIC_OFFLINE", "v1", "asset", "frozen_shock", "LOG_PRICE_DEVIATION_BP"}
	p := C041Plan{Identity: id, FrozenAt: 10, Cutoff: 40, Slots: []int64{20, 30}, InitialDeviation: 10, InitialReturn: 2, InitialExpectation: 5, Fundamental: 0, Momentum: 1, Contrarian: .5, FundamentalWeight: .25, Impact: 1}
	return p, []C041Shock{{Identity: id, At: 20, AvailableAt: 20, Known: true, ShockBP: 1}, {Identity: id, At: 30, AvailableAt: 30, Known: true, ShockBP: -1}}
}
func TestC041ThreeClassAndExistingC03Reference(t *testing.T) {
	p, x := c041Fixture()
	before := append([]C041Shock(nil), x...)
	r, e := C041FeedbackExperiment(p, x)
	if e != nil || r.ActualVerified || r.Expected != 2 || r.Observed != 2 || r.NetMomentumCoefficient != .5 || len(r.Feedback.Points) != 2 || r.Feedback.FinalDeviation != 5.875 || r.Feedback.GapReduction != 4.125 || r.Feedback.Volatility != 1.5625 || r.NoDemand.FinalDeviation != 10 || r.NoDemand.Volatility != 1 || math.Abs(r.C03.FinalDeviation-11.0575) > 1e-12 || !reflect.DeepEqual(before, x) {
		t.Fatal(r, e)
	}
	z := r.Feedback.Points[0]
	if z.MomentumDemand != 2 || z.ContrarianDemand != -1 || z.FundamentalDemand != -2.5 || z.Change != -.5 {
		t.Fatal(z)
	}
}
func TestC041MirrorAndControl(t *testing.T) {
	for k := 0; k < 128; k++ {
		p, x := c041Fixture()
		p.Momentum = float64(k%5) / 4
		p.Contrarian = float64(k%3) / 4
		r, e := C041FeedbackExperiment(p, x)
		if e != nil {
			t.Fatal(e)
		}
		price, prev := p.InitialDeviation, p.InitialReturn
		for i, z := range x {
			prev = z.ShockBP + p.Impact*(p.Momentum*prev-p.Contrarian*prev+p.FundamentalWeight*(p.Fundamental-price))
			price += prev
			if math.Abs(r.Feedback.Points[i].Deviation-price) > 1e-12 {
				t.Fatal(r, price)
			}
		}
		p.InitialDeviation = -p.InitialDeviation
		p.InitialReturn = -p.InitialReturn
		p.InitialExpectation = -p.InitialExpectation
		for i := range x {
			x[i].ShockBP = -x[i].ShockBP
		}
		m, e := C041FeedbackExperiment(p, x)
		if e != nil || m.Feedback.FinalDeviation != -r.Feedback.FinalDeviation || m.C03.FinalDeviation != -r.C03.FinalDeviation || m.Feedback.Volatility != r.Feedback.Volatility {
			t.Fatal(r, m, e)
		}
	}
}
func TestC041UnknownAndDivergence(t *testing.T) {
	p, x := c041Fixture()
	r, e := C041FeedbackExperiment(p, x[:1])
	if e != nil || r.Missing != 1 || r.Feedback.MetricsKnown || r.Status != "UNKNOWN" {
		t.Fatal(r, e)
	}
	x[1].AvailableAt++
	r, e = C041FeedbackExperiment(p, x)
	if e != nil || r.Late != 1 || r.Feedback.MetricsKnown {
		t.Fatal(r, e)
	}
	p, x = c041Fixture()
	p.InitialReturn = 1e6
	p.Momentum = 4
	p.Impact = 4
	p.Contrarian = 0
	p.FundamentalWeight = 0
	p.Slots = []int64{20, 30, 35}
	x = append(x, C041Shock{Identity: p.Identity, At: 35, AvailableAt: 35, Known: true})
	r, e = C041FeedbackExperiment(p, x)
	if e != nil || r.Feedback.Status != "DIVERGED_BOUND" || r.Feedback.MetricsKnown || !r.NoDemand.MetricsKnown || !r.C03.MetricsKnown {
		t.Fatal(r, e)
	}
}
func TestC041InvalidInputs(t *testing.T) {
	for _, f := range []func(*C041Plan, []C041Shock){
		func(p *C041Plan, x []C041Shock) { p.Momentum = math.NaN() },
		func(p *C041Plan, x []C041Shock) { p.Slots[1] = p.Slots[0] },
		func(p *C041Plan, x []C041Shock) { x[1].Identity.Unit = "PERCENT" },
		func(p *C041Plan, x []C041Shock) { x[1].AvailableAt = p.Cutoff + 1 },
		func(p *C041Plan, x []C041Shock) { x[1].Known = false },
		func(p *C041Plan, x []C041Shock) { x[0].ShockBP = math.Inf(1) },
		func(p *C041Plan, x []C041Shock) { x[0], x[1] = x[1], x[0] },
	} {
		p, x := c041Fixture()
		f(&p, x)
		r, e := C041FeedbackExperiment(p, x)
		if e == nil || r.Expected != 0 {
			t.Fatal(r, e)
		}
	}
}
