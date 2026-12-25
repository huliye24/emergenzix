package paper

import (
    "math"
    "testing"
)

// helper to create receipts
func receipt(id, exec, instr string, side Side, cum, price float64, seq uint64) CumulativeReceipt {
    return CumulativeReceipt{EventID: id, ExecutionID: exec, Instrument: instr, Side: side, Cumulative: cum, Price: price, Sequence: seq}
}

func TestValidateBatch_SingleExecution(t *testing.T) {
    var cp Checkpoint
    // first receipt cumulative 2
    r1 := receipt("e1", "ex1", "BTCUSD", SideBuy, 2, 50000, 1)
    deltas, cp, err := ValidateBatch([]CumulativeReceipt{r1}, cp)
    if err != nil || len(deltas)!=1 || math.Abs(deltas[0].Delta-2) > 1e-9 {
        t.Fatalf("first delta incorrect: %v %v", deltas, err)
    }
    // second receipt cumulative 5
    r2 := receipt("e2", "ex1", "BTCUSD", SideBuy, 5, 50500, 2)
    deltas, cp, err = ValidateBatch([]CumulativeReceipt{r2}, cp)
    if err != nil || len(deltas)!=1 || math.Abs(deltas[0].Delta-3) > 1e-9 {
        t.Fatalf("second delta incorrect: %v %v", deltas, err)
    }
    // duplicate exact event should be idempotent
    rdup := receipt("e2", "ex1", "BTCUSD", SideBuy, 5, 50500, 2)
    deltas, cp, err = ValidateBatch([]CumulativeReceipt{rdup}, cp)
    if err != nil || len(deltas)!=0 {
        t.Fatalf("duplicate event should produce no delta: %v %v", deltas, err)
    }
}

func TestValidateBatch_MultipleExecutions(t *testing.T) {
    var cp Checkpoint
    r1 := receipt("e1", "ex1", "BTCUSD", SideBuy, 1, 50000, 1)
    r2 := receipt("e2", "ex2", "ETHUSD", SideSell, 2, 3000, 1)
    deltas, cp, err := ValidateBatch([]CumulativeReceipt{r1, r2}, cp)
    if err != nil || len(deltas)!=2 {
        t.Fatalf("expected two deltas: %v %v", deltas, err)
    }
    // confirm checkpoint state
    if v, ok := cp["ex1"]; !ok || v.Cum != 1 {
        t.Fatalf("ex1 cumulative wrong: %v", v)
    }
    if v, ok := cp["ex2"]; !ok || v.Cum != 2 {
        t.Fatalf("ex2 cumulative wrong: %v", v)
    }
}

func TestValidateBatch_InvalidPrice(t *testing.T) {
    var cp Checkpoint
    r := receipt("e1", "ex1", "BTCUSD", SideBuy, 1, math.NaN(), 1)
    _, _, err := ValidateBatch([]CumulativeReceipt{r}, cp)
    if err == nil {
        t.Fatalf("expected error for NaN price")
    }
}

func TestValidateBatch_StaleSequence(t *testing.T) {
    cp := Checkpoint{"ex1": {Seq: 2, Cum: 5}}
    r := receipt("e2", "ex1", "BTCUSD", SideBuy, 5, 50000, 1)
    _, _, err := ValidateBatch([]CumulativeReceipt{r}, cp)
    if err == nil {
        t.Fatalf("expected error for stale sequence")
    }
}

func TestValidateBatch_ConflictEventID(t *testing.T) {
    cp := Checkpoint{"ex1": {Seq: 2, Cum: 5, EventID: "e1"}}
    r := receipt("e2", "ex1", "BTCUSD", SideBuy, 5, 50000, 2)
    _, _, err := ValidateBatch([]CumulativeReceipt{r}, cp)
    if err == nil {
        t.Fatalf("expected conflict error for different EventID on same seq")
    }
}

func TestValidateBatch_ReplayEarlierEventAfterAdvance(t *testing.T) {
    var cp Checkpoint
    r1 := receipt("e1", "ex1", "BTCUSD", SideBuy, 2, 50000, 1)
    r2 := receipt("e2", "ex1", "BTCUSD", SideBuy, 5, 50500, 2)
    _, cp, err := ValidateBatch([]CumulativeReceipt{r1, r2}, cp)
    if err != nil {
        t.Fatal(err)
    }
    deltas, next, err := ValidateBatch([]CumulativeReceipt{r1}, cp)
    if err != nil || len(deltas) != 0 {
        t.Fatalf("earlier exact replay was not idempotent: deltas=%v err=%v", deltas, err)
    }
    if next["ex1"].Seq != 2 || next["ex1"].Cum != 5 {
        t.Fatalf("replay changed checkpoint: %+v", next["ex1"])
    }
}

func TestValidateBatch_RejectsExecutionIdentityChanges(t *testing.T) {
    var cp Checkpoint
    r1 := receipt("e1", "ex1", "BTCUSD", SideBuy, 2, 50000, 1)
    _, cp, err := ValidateBatch([]CumulativeReceipt{r1}, cp)
    if err != nil {
        t.Fatal(err)
    }
    if _, _, err := ValidateBatch([]CumulativeReceipt{receipt("e2", "ex1", "BTCUSD", SideSell, 5, 50500, 2)}, cp); err == nil {
        t.Fatal("side change within one execution was accepted")
    }
    if _, _, err := ValidateBatch([]CumulativeReceipt{receipt("e2", "ex1", "ETHUSD", SideBuy, 5, 50500, 2)}, cp); err == nil {
        t.Fatal("instrument change within one execution was accepted")
    }
}

func TestValidateBatch_RejectsCrossExecutionEventIDReuse(t *testing.T) {
    var cp Checkpoint
    r1 := receipt("e1", "ex1", "BTCUSD", SideBuy, 2, 50000, 1)
    _, cp, err := ValidateBatch([]CumulativeReceipt{r1}, cp)
    if err != nil {
        t.Fatal(err)
    }
    if _, _, err := ValidateBatch([]CumulativeReceipt{receipt("e1", "ex2", "ETHUSD", SideSell, 2, 3000, 1)}, cp); err == nil {
        t.Fatal("reused EventID across executions was accepted")
    }
}

func TestValidateBatch_RejectsReusedEventID(t *testing.T) {
    var cp Checkpoint
    r1 := receipt("e1", "ex1", "BTCUSD", SideBuy, 2, 50000, 1)
    _, cp, err := ValidateBatch([]CumulativeReceipt{r1}, cp)
    if err != nil {
        t.Fatal(err)
    }
    if _, _, err := ValidateBatch([]CumulativeReceipt{receipt("e1", "ex1", "BTCUSD", SideBuy, 5, 50500, 2)}, cp); err == nil {
        t.Fatal("reused EventID for a new sequence was accepted")
    }
}

func TestValidateBatch_Atomicity(t *testing.T) {
    var cp Checkpoint
    r1 := receipt("e1", "ex1", "BTCUSD", SideBuy, 1, 50000, 1)
    r2 := receipt("e2", "ex1", "BTCUSD", SideBuy, 2, math.Inf(1), 2) // invalid price
    _, _, err := ValidateBatch([]CumulativeReceipt{r1, r2}, cp)
    if err == nil {
        t.Fatalf("expected batch rejection because of invalid second receipt")
    }
    // ensure no delta was recorded
    lenAfter := len(cp) // cp should be empty
    if lenAfter != 0 {
        t.Fatalf("checkpoint altered on failure, len=%d", lenAfter)
    }
}
