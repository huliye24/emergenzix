package strategy

import (
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestT900x333KRAClassicC018MetadataAndEmptyBar(t *testing.T) {
	k := T900x333NewKRAClassicC018()
	if k.ID() != "kra_classic_c018" || k.Version() != 1 {
		t.Fatalf("metadata wrong: %s %d", k.ID(), k.Version())
	}
	wait := k.OnBar(Context{Instrument: "BTC"}, domain.Bar{})
	if len(wait) != 1 || wait[0].Kind != domain.DecisionWait || wait[0].Instrument != "BTC" {
		t.Fatalf("empty bar wait wrong: %+v", wait)
	}
}

func TestT900x333KRAClassicC018PairedQuotesAndDeterminism(t *testing.T) {
	k := T900x333NewKRAClassicC018()
	ctx := Context{Instrument: "BTC", EquityUSDT: 100000}
	bar := domain.Bar{Instrument: "BTC", Open: 103, High: 110, Low: 100, Close: 105}
	before := bar
	got := k.OnBar(ctx, bar)
	if len(got) != 2 {
		t.Fatalf("expected paired quotes, got %+v", got)
	}
	long, short := got[0], got[1]
	if long.Side != domain.Long || short.Side != domain.Short || long.Kind != domain.DecisionEnter || short.Kind != domain.DecisionEnter {
		t.Fatalf("paired sides wrong: %+v", got)
	}
	if long.Instrument != "BTC" || short.Instrument != "BTC" || long.RiskUSDT != 1000 || short.RiskUSDT != 1000 {
		t.Fatalf("quote metadata wrong: %+v", got)
	}
	mid := (bar.High + bar.Low) / 2
	if long.Stop >= mid || short.Stop <= mid || long.Stop != mid-0.01 || short.Stop != mid+0.01 {
		t.Fatalf("stops not symmetric around mid: %+v", got)
	}
	again := k.OnBar(ctx, bar)
	if len(again) != len(got) || !reflect.DeepEqual(again, got) {
		t.Fatal("decision not deterministic")
	}
	if bar != before {
		t.Fatal("input mutated")
	}
}
