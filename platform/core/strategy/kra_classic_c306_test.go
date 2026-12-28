package strategy

import (
	"reflect"
	"testing"
)

func c306Fixture() (C306Plan, C306MarkReceipt, C306DepthReceipt) {
	id := C306Identity{"SYNTHETIC_DEFENSIVE", "D", "V", "SYNTH", "SIM", "supply", "mark", "depth", "QUOTE_TICKS_PER_BASE_LOT", "BASE_LOTS", "UTC-ms"}
	p := C306Plan{id, 10, 20, 21, 25, 1000, 100, 8, 9, []C306Scenario{{"base", 0, 0, 0, 0}, {"stress", 5000, 1000, 100, 100}}}
	return p, C306MarkReceipt{id, "mark-r", 20, 20, 10, true}, C306DepthReceipt{id, "depth-r", 20, 21, 60, true}
}
func TestC306ExactBookDepthAndStress(t *testing.T) {
	p, m, d := c306Fixture()
	q, e := C306Audit(p, &m, &d)
	if e != nil || q.MarketCapTicks != "10000" || q.HoldingBookTicks != "1000" || q.DisplayedDepthBookTicks != "600" || q.Cases[0].ModeledCoveredLots != 60 || q.Cases[0].UncoveredLots != 40 || q.Cases[0].ModeledNetTicks != "600" || q.Cases[1].ModeledGrossTicks != "270" || q.Cases[1].ModeledCostTicks != "27/5" || q.Cases[1].ModeledNetTicks != "1323/5" || q.WorstModeledNetTicks != "1323/5" || q.ActualVerified || q.TradingPermitted {
		t.Fatal(q, e)
	}
	d.DisplayedLots = 0
	q, e = C306Audit(p, &m, &d)
	if e != nil || q.Cases[0].ModeledNetTicks != "0" || q.Cases[0].UncoveredLots != 100 {
		t.Fatal(q, e)
	}
}
func TestC306InvisibleAndInvalid(t *testing.T) {
	p, m, d := c306Fixture()
	q, e := C306Audit(p, &m, nil)
	if e != nil || q.Known != 0 || q.Unknown != 2 || q.DepthKnown || q.HoldingBookTicks != "1000" {
		t.Fatal(q, e)
	}
	d.AvailableAt = p.DecisionAt + 1
	d.Identity.DepthSource = "bad"
	d.DisplayedLots = -1
	z, e := C306Audit(p, &m, &d)
	if e != nil || !reflect.DeepEqual(q, z) {
		t.Fatal(q, z, e)
	}
	for _, mut := range []func(*C306Plan, *C306MarkReceipt, *C306DepthReceipt){
		func(p *C306Plan, m *C306MarkReceipt, d *C306DepthReceipt) { d.DisplayedLots = -1 },
		func(p *C306Plan, m *C306MarkReceipt, d *C306DepthReceipt) { m.MarkTicks = -1 },
		func(p *C306Plan, m *C306MarkReceipt, d *C306DepthReceipt) { d.AvailableAt = d.At - 1 },
		func(p *C306Plan, m *C306MarkReceipt, d *C306DepthReceipt) { d.ReceiptID = m.ReceiptID },
		func(p *C306Plan, m *C306MarkReceipt, d *C306DepthReceipt) { p.HoldingLots = p.SupplyLots + 1 },
		func(p *C306Plan, m *C306MarkReceipt, d *C306DepthReceipt) { p.Scenarios[0].PriceShockBP = 10001 },
	} {
		p, m, d := c306Fixture()
		mut(&p, &m, &d)
		if q, e := C306Audit(p, &m, &d); e == nil || q.Cases != nil {
			t.Fatal(q, e)
		}
	}
}
func TestC306IntegerExtreme(t *testing.T) {
	p, m, d := c306Fixture()
	p.SupplyLots = C306MaxLots
	p.HoldingLots = C306MaxLots
	m.MarkTicks = C306MaxTicks
	d.DisplayedLots = C306MaxLots
	q, e := C306Audit(p, &m, &d)
	if e != nil || q.MarketCapTicks != "1000000000000000000" || q.Cases[0].ModeledNetTicks != "1000000000000000000" {
		t.Fatal(q, e)
	}
}
