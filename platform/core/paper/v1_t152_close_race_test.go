package paper

import (
	"sync"
	"testing"
	"time"
)

// TestV1T152_4_CloseRace verifies concurrent append behaviour and that LedgerEntries returns a copy.
func TestV1T152_4_CloseRace(t *testing.T) {
	const (
		coins   = 2
		entries = 12
		repeat  = 3
	)

	ledger := NewDecisionLedger()

	// Prepare distinct timestamps for each entry.
	base := time.Now().UnixNano()
	timestamps := make([]int64, entries)
	for i := 0; i < entries; i++ {
		timestamps[i] = base + int64(i)
	}

	// Channels for barrier.
	start := make(chan struct{})
	var readyWG sync.WaitGroup
	totalGoroutines := coins * entries * repeat
	readyWG.Add(totalGoroutines)
	var wg sync.WaitGroup
	wg.Add(totalGoroutines)

	// Spawn goroutines for each duplicate append.
	instruments := []string{"BTC", "ETH"}
	for _, inst := range instruments {
		for _, ts := range timestamps {
			for i := 0; i < repeat; i++ { // repeat per entry
				go func(inst string, ts int64) {
					defer wg.Done()
					// signal readiness
					readyWG.Done()
					// wait for start signal
					<-start
					// Append Decision
					d := Decision{Instrument: inst, Timestamp: ts, Type: "DECISION", Info: inst}
					ledger.Append(d)
				}(inst, ts)
			}
		}
	}

	// Wait for all goroutines to be ready, then release them simultaneously.
	readyWG.Wait()
	close(start)
	// Wait for all to finish.
	wg.Wait()

	entriesOut := ledger.Entries()
	if len(entriesOut) != entries*coins { // should be 24 unique
		t.Fatalf("expected %d unique entries, got %d", entries*coins, len(entriesOut))
	}

	// Verify entries are unique by instrument + timestamp.
	type tsKey struct {
		inst string
		ts   int64
	}
	tsMap := make(map[tsKey]struct{})
	for _, e := range entriesOut {
		k := tsKey{inst: e.Instrument, ts: e.Timestamp}
		if _, ok := tsMap[k]; ok {
			t.Fatalf("duplicate instrument/timestamp %v found in ledger", k)
		}
		tsMap[k] = struct{}{}
	}

	// Verify that Entries returns a copy; modifying the returned slice should not affect ledger.
	entriesCopy := ledger.Entries()
	if len(entriesCopy) == 0 {
		t.Fatalf("ledger entries slice empty, cannot test copy")
	}
	entriesCopy[0].Info = "modified"
	// Re-fetch from ledger and check original is unchanged.
	if got := ledger.Entries()[0].Info; got == "modified" {
		t.Fatalf("ledger entry shown modified; entries does not return a copy")
	}
}
