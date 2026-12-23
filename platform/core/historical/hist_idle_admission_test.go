package historical

import (
	"testing"
	"time"
)

func TestHistIdleAdmission(t *testing.T) {
	th := Thresholds{
		CPUIdlePct:          80.0,
		MemFreeMB:           1024,
		DiskFreeMB:          512,
		IOwaitPct:           10.0,
		LatencyMs:           200,
		ExpireAfter:         5 * time.Second,
		RequiredConsecutive: 3,
		FrontBusyRequired:   false,
	}

	adm := NewHistIdleAdmission(th)
	now := time.Now()

	// 1. Unsatisfied metrics -> HOLD
	d1 := adm.Admit(now, now, StatsFromFlat(70.0, 2048, 1024, 5, 150))
	if d1.Kind != IdleHold {
		t.Fatalf("expected HOLD, got %s", d1.Kind)
	}

	// 2. Unsatisfied again -> HOLD
	d2 := adm.Admit(now, now, StatsFromFlat(70.0, 2048, 1024, 5, 150))
	if d2.Kind != IdleHold {
		t.Fatalf("expected HOLD on second call, got %s", d2.Kind)
	}

	// 3. Satisfied -> DEFER (1st consecutive)
	d3 := adm.Admit(now, now, StatsFromFlat(85.0, 2048, 1024, 5, 150))
	if d3.Kind != IdleDefer {
		t.Fatalf("expected DEFER on third call, got %s", d3.Kind)
	}

	// 4. Satisfied -> DEFER (2nd consecutive)
	d4 := adm.Admit(now, now, StatsFromFlat(85.0, 2048, 1024, 5, 150))
	if d4.Kind != IdleDefer {
		t.Fatalf("expected DEFER on fourth call, got %s", d4.Kind)
	}

	// 5. Satisfied -> RUN (3rd consecutive)
	d5 := adm.Admit(now, now, StatsFromFlat(85.0, 2048, 1024, 5, 150))
	if d5.Kind != IdleRun {
		t.Fatalf("expected RUN on fifth call, got %s", d5.Kind)
	}

	// 6. After RUN, unsatisfied metrics -> HOLD, counter should reset
	d6 := adm.Admit(now, now, StatsFromFlat(70.0, 2048, 1024, 5, 150))
	if d6.Kind != IdleHold {
		t.Fatalf("expected HOLD after RUN with unsatisfied metrics, got %s", d6.Kind)
	}

	// 7. Expired sample -> HOLD
	oldSample := now.Add(-10 * time.Second)
	d7 := adm.Admit(now, oldSample, StatsFromFlat(85.0, 2048, 1024, 5, 150))
	if d7.Kind != IdleHold {
		t.Fatalf("expected HOLD for expired sample, got %s", d7.Kind)
	}

	// 8. Front‑end busy required but stats front not busy -> HOLD
	thBusy := Thresholds{CPUIdlePct: 0, MemFreeMB: 0, DiskFreeMB: 0, IOwaitPct: 10, LatencyMs: 20, ExpireAfter: 5 * time.Second, RequiredConsecutive: 1, FrontBusyRequired: true}
	admBusy := NewHistIdleAdmission(thBusy)
	d8 := admBusy.Admit(now, now, StatsFromFlatNoBusy(100.0, 1000, 500, 1, 10))
	if d8.Kind != IdleHold {
		t.Fatalf("expected HOLD when front‑end busy required but not busy, got %s", d8.Kind)
	}

	// 9. Front‑end busy required and stats front busy -> RUN immediately
	d9 := admBusy.Admit(now, now, StatsFromFlat(100.0, 1000, 500, 1, 10))
	if d9.Kind != IdleRun {
		t.Fatalf("expected RUN when front‑end busy required and busy, got %s", d9.Kind)
	}
}
