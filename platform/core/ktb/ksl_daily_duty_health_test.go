package ktb

import (
    "testing"
    "time"
)

func TestDutyCensusUsesExplicitAsOfAndUnverifiedState(t *testing.T) {
	now := time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)
	asOf := now.Add(-3 * time.Hour)
	e := ExpectedSlot{ID: "T1", Start: now.Add(-2 * time.Hour), Deadline: now.Add(time.Hour), AsOf: asOf}
	got := AnalyzeDutyCensus([]ExpectedSlot{e}, nil, now)
	if len(got) != 1 || got[0].State != DutyStateNotDue {
		t.Fatalf("explicit as-of was ignored: %+v", got)
	}

	e2 := ExpectedSlot{ID: "T2", Start: now.Add(-2 * time.Hour), Deadline: now.Add(time.Hour), AsOf: now}
	r := Receipt{Identity: "T2", Completion: now.Add(-time.Hour), Validated: false}
	got = AnalyzeDutyCensus([]ExpectedSlot{e2}, []Receipt{r}, now)
	if len(got) != 1 || got[0].State != DutyStateStaleUnverified {
		t.Fatalf("unverified receipt was not classified stale/unverified: %+v", got)
	}
}

func TestAnalyzeDutyCensus(t *testing.T) {
    // fixed current time for deterministic testing
    now := time.Unix(1700000000, 0) // 2023-11-14T00:13:20Z

    // Helper to create time relative to now
    add := func(sec int) time.Time { return now.Add(time.Duration(sec) * time.Second) }

    e1 := ExpectedSlot{ID: "T1", Start: add(-2000), Deadline: add(-1000), AsOf: now}
    e2 := ExpectedSlot{ID: "T2", Start: add(-2000), Deadline: add(1000), AsOf: now}
    e3 := ExpectedSlot{ID: "T3", Start: add(2000), Deadline: add(3000), AsOf: now}
    e4 := ExpectedSlot{ID: "T4", Start: add(-2000), Deadline: add(2000), AsOf: now}
    e5 := ExpectedSlot{ID: "T5", Start: add(-3000), Deadline: add(-2000), AsOf: now}
    e6 := ExpectedSlot{ID: "T6", Start: add(-2000), Deadline: add(1000), AsOf: now}

    // Receipts
    r1 := Receipt{Identity: "T2", Completion: add(500), Validated: true}          // healthy
    r2dup := Receipt{Identity: "T2", Completion: add(500), Validated: true}        // duplicate
    r3 := Receipt{Identity: "T5", Completion: add(-1500), Validated: true}        // after deadline
    r4 := Receipt{Identity: "T6", Completion: add(1500), Validated: true}          // future completion

    expected := []ExpectedSlot{e1, e2, e3, e4, e5, e6}
    receipts := []Receipt{r1, r2dup, r3, r4}

    results := AnalyzeDutyCensus(expected, receipts, now)

    // expected results per ID
    expectedMap := map[string]DutyState{
        "T1": DutyStateMissed,          // deadline elapsed, no receipt
        "T2": DutyStateVerifiedDegraded, // duplicate receipt
        "T3": DutyStateNotDue,          // future start
        "T4": DutyStateUnknown,         // no receipt, deadline future
        "T5": DutyStateVerifiedDegraded, // receipt after deadline
        "T6": DutyStateVerifiedDegraded, // future completion
    }

    for _, r := range results {
        exp, ok := expectedMap[r.ID]
        if !ok {
            t.Fatalf("unexpected result ID %s", r.ID)
        }
        if r.State != exp {
            t.Errorf("ID %s: expected state %s, got %s", r.ID, exp.String(), r.State.String())
        }
    }
}
