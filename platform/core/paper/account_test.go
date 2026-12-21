package paper

import (
    "testing"
    "math"
)

func TestAccountCreation(t *testing.T) {
    a := NewAccount(100000)
    if a.Cash != 100000 || a.Equity != 100000 { t.Fatalf("unexpected balances") }
    if len(a.Positions) != 0 { t.Fatalf("positions not empty") }
    if len(a.Ledger()) != 0 { t.Fatalf("ledger not empty") }
}

func TestFillOrder(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    o := Order{ID:"1", Instrument:"EURUSD", Side:SideBuy, Quantity:10, Price:1.0}
    if err := a.ApplyOrder(o); err != nil { t.Fatalf("apply failed: %v", err) }
    if a.Cash != 99990 { t.Fatalf("cash expected 99990 got %v", a.Cash) }
    pos := a.Positions["EURUSD"]
    if pos.Quantity != 10 || pos.AvgPrice != 1.0 { t.Fatalf("position incorrect: %+v", pos) }
    led := a.Ledger()
    if len(led) != 1 || led[0].Type != "FILL" { t.Fatalf("ledger expected one FILL, got %v", led) }
}

func TestRejectInvalidQuantity(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    o := Order{ID:"2", Instrument:"EURUSD", Side:SideBuy, Quantity:-5, Price:1.0}
    if err := a.ApplyOrder(o); err == nil { t.Fatalf("expected error") }
    led := a.Ledger()
    if led[len(led)-1].Type != "REJECT" { t.Fatalf("expected REJECT ledger") }
}

func TestRejectUnknownInstrument(t *testing.T) {
    a := NewAccount(100000)
    o := Order{ID:"3", Instrument:"GBPUSD", Side:SideBuy, Quantity:10, Price:1.0}
    if err := a.ApplyOrder(o); err == nil { t.Fatalf("expected error") }
}

func TestRejectDuplicateOrder(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    o1 := Order{ID:"4", Instrument:"EURUSD", Side:SideBuy, Quantity:10, Price:1.0}
    o2 := Order{ID:"4", Instrument:"EURUSD", Side:SideSell, Quantity:5, Price:1.1}
    if err := a.ApplyOrder(o1); err != nil { t.Fatalf("apply o1 failed %v", err) }
    if err := a.ApplyOrder(o2); err == nil { t.Fatalf("expected duplicate reject") }
}

func TestHaltAndOrder(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    a.Halt()
    o := Order{ID:"5", Instrument:"EURUSD", Side:SideBuy, Quantity:5, Price:1.0}
    if err := a.ApplyOrder(o); err == nil { t.Fatalf("expected reject due to halt") }
    led := a.Ledger()
    if led[0].Type != "HALT" || led[1].Type != "REJECT" { t.Fatalf("ledger missing HALT or REJECT entries") }
}

func TestPnLRecompute(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    if err := a.ApplyOrder(Order{ID:"6", Instrument:"EURUSD", Side:SideBuy, Quantity:10, Price:1.0}); err != nil { t.Fatalf("buy failed %v", err) }
    if err := a.ApplyOrder(Order{ID:"7", Instrument:"EURUSD", Side:SideSell, Quantity:10, Price:1.2}); err != nil { t.Fatalf("sell failed %v", err) }
    if math.Abs(a.RealizedPnL-2.0) > 1e-6 { t.Fatalf("expected realized PnL 2.0 got %v", a.RealizedPnL) }
    if a.Cash != 100002 { t.Fatalf("expected cash 100002 got %v", a.Cash) }
    if a.Equity != 100002 { t.Fatalf("expected equity 100002 got %v", a.Equity) }
}

