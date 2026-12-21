package paper

import (
    "testing"
    "math"
)

func TestUpdateFromExecutionReplay(t *testing.T) {
    // Arrange
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    updates := []ExecutionUpdate{
        {ExecutionID:"e1", Instrument:"EURUSD", Side:SideBuy, CumulativeQty:5, Price:1.0},
        {ExecutionID:"e2", Instrument:"EURUSD", Side:SideBuy, IncrementalQty:3, Price:1.0},
        {ExecutionID:"e1", Instrument:"EURUSD", Side:SideBuy, IncrementalQty:3, Price:1.0}, // reaches cum 8
    }

    // Act
    if err := a.UpdateFromExecution(updates); err != nil { t.Fatalf("unexpected error: %v", err)}

    pos := a.Positions["EURUSD"]
    if math.Abs(pos.Quantity-11) > 1e-6 { t.Fatalf("expected quantity 11 got %v", pos.Quantity)}
    expectedCash := 100000 - 5*1.0 - 3*1.0 - 3*1.0
    if math.Abs(a.Cash-expectedCash) > 1e-6 { t.Fatalf("cash mismatch: %v expected %v", a.Cash, expectedCash)}

    // Simulate crash: new account replay same updates
    a2 := NewAccount(100000)
    a2.AddInstrument("EURUSD")
    if err := a2.UpdateFromExecution(updates); err != nil { t.Fatalf("replay error: %v", err)}
    pos2 := a2.Positions["EURUSD"]
    if math.Abs(pos2.Quantity-11) > 1e-6 || math.Abs(a2.Cash-expectedCash) > 1e-6 {
        t.Fatalf("replay state mismatch: qty %v cash %v", pos2.Quantity, a2.Cash)
    }
}

func TestDuplicateExecutionIgnored(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    updates := []ExecutionUpdate{
        {ExecutionID:"dup", Instrument:"EURUSD", Side:SideBuy, IncrementalQty:5, Price:1.0},
        {ExecutionID:"dup", Instrument:"EURUSD", Side:SideBuy, IncrementalQty:5, Price:1.0}, // duplicate
    }
    if err := a.UpdateFromExecution(updates); err != nil { t.Fatalf("error: %v", err)}
    if a.Positions["EURUSD"].Quantity != 5 { t.Fatalf("expected 5, got %v", a.Positions["EURUSD"].Quantity)}
}

func TestStaleCumulativeError(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    updates := []ExecutionUpdate{
        {ExecutionID:"sts", Instrument:"EURUSD", Side:SideBuy, CumulativeQty:5, Price:1.0},
        {ExecutionID:"sts", Instrument:"EURUSD", Side:SideBuy, CumulativeQty:3, Price:1.0}, // stale
    }
    if err := a.UpdateFromExecution(updates); err == nil {
        t.Fatalf("expected stale cumulative error")
    }
}

func TestConflictingIDAllowsDelta(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    updates := []ExecutionUpdate{
        {ExecutionID:"conf", Instrument:"EURUSD", Side:SideBuy, IncrementalQty:2, Price:1.0},
        {ExecutionID:"conf", Instrument:"EURUSD", Side:SideBuy, CumulativeQty:10, Price:1.0}, // delta 8
    }
    if err := a.UpdateFromExecution(updates); err != nil { t.Fatalf("err: %v", err)}
    if a.Positions["EURUSD"].Quantity != 10 { t.Fatalf("expected 10 qty, got %v", a.Positions["EURUSD"].Quantity)}
}

func TestPartialEntryThenCancelIgnored(t *testing.T) {
    a := NewAccount(100000)
    a.AddInstrument("EURUSD")
    updates := []ExecutionUpdate{
        {ExecutionID:"part", Instrument:"EURUSD", Side:SideBuy, IncrementalQty:4, Price:1.0},
        {ExecutionID:"part", Instrument:"EURUSD", Side:SideSell, IncrementalQty:4, Price:1.0}, // cancel (sell same qty), should net zero
    }
    if err := a.UpdateFromExecution(updates); err != nil { t.Fatalf("err: %v", err)}
    if a.Positions["EURUSD"].Quantity != 0 { t.Fatalf("expected 0 quantity, got %v", a.Positions["EURUSD"].Quantity)}
}
