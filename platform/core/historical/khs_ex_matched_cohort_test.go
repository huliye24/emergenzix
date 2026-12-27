package historical

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// KHSEX08 focused tests for the shared matched-cohort builder. Fixtures are
// synthetic, frozen and caller-supplied; no clock, network or filesystem access.

func KHSEX08khse08TestT0() time.Time {
	return time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
}

func KHSEX08khse08TestT1() time.Time {
	return time.Date(2026, 2, 1, 0, 5, 0, 0, time.UTC)
}

func KHSEX08khse08TestCutoff() time.Time {
	return time.Date(2026, 2, 1, 1, 0, 0, 0, time.UTC)
}

func KHSEX08khse08TestAvailable() time.Time {
	return time.Date(2026, 2, 1, 0, 10, 0, 0, time.UTC)
}

func KHSEX08khse08TestSchema() KHSEX08Schema {
	return KHSEX08Schema{
		SchemaVersion:         "v1",
		FeatureSetID:          "features-v1",
		LabelHorizon:          "h5",
		CostModelID:           "cost-v1",
		Universe:              []string{"BTC", "ETH"},
		GridTimestampsUTC:     []time.Time{KHSEX08khse08TestT0(), KHSEX08khse08TestT1()},
		WindowStartUTC:        KHSEX08khse08TestT0(),
		WindowEndUTC:          KHSEX08khse08TestT1(),
		AvailabilityCutoffUTC: KHSEX08khse08TestCutoff(),
	}
}

func KHSEX08khse08TestObs(asset string, ts time.Time, feature, label, cost bool) KHSEX08Observation {
	return KHSEX08Observation{
		Asset:            asset,
		TimestampUTC:     ts,
		FeatureAvailable: feature,
		LabelAvailable:   label,
		CostAvailable:    cost,
		Source:           "synthetic-khsex08",
		AvailableAtUTC:   KHSEX08khse08TestAvailable(),
	}
}

func KHSEX08khse08TestArm(id string, schema KHSEX08Schema, obs []KHSEX08Observation) KHSEX08ArmReceipt {
	return KHSEX08ArmReceipt{
		ArmID:          id,
		Schema:         schema,
		Observations:   obs,
		Source:         "synthetic-khsex08",
		AvailableAtUTC: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC),
	}
}

func KHSEX08khse08TestAllEligible() []KHSEX08Observation {
	return []KHSEX08Observation{
		KHSEX08khse08TestObs("BTC", KHSEX08khse08TestT0(), true, true, true),
		KHSEX08khse08TestObs("BTC", KHSEX08khse08TestT1(), true, true, true),
		KHSEX08khse08TestObs("ETH", KHSEX08khse08TestT0(), true, true, true),
		KHSEX08khse08TestObs("ETH", KHSEX08khse08TestT1(), true, true, true),
	}
}

func KHSEX08khse08CopyArm(a KHSEX08ArmReceipt) KHSEX08ArmReceipt {
	out := a
	out.Schema.Universe = append([]string(nil), a.Schema.Universe...)
	out.Schema.GridTimestampsUTC = append([]time.Time(nil), a.Schema.GridTimestampsUTC...)
	out.Observations = append([]KHSEX08Observation(nil), a.Observations...)
	return out
}

func TestKHSEX08MissingAssetTimeInOneArm(t *testing.T) {
	schema := KHSEX08khse08TestSchema()
	armA := KHSEX08khse08TestArm("arm-a", schema, KHSEX08khse08TestAllEligible())

	// arm-b omits ETH at t1; all supplied keys are eligible.
	obsB := KHSEX08khse08TestAllEligible()[:3]
	armB := KHSEX08khse08TestArm("arm-b", schema, obsB)

	result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armB}, KHSEX08DefaultLimits())
	if result.Status != KHSEX08StatusOK {
		t.Fatalf("status = %s, reason = %q, want OK", result.Status, result.Reason)
	}
	if result.CohortSize != 3 {
		t.Fatalf("cohort size = %d, want 3", result.CohortSize)
	}
	if len(result.Cohort) != 3 {
		t.Fatalf("cohort length = %d, want 3", len(result.Cohort))
	}
	if len(result.Arms) != 2 {
		t.Fatalf("arms length = %d, want 2", len(result.Arms))
	}

	byID := map[string]KHSEX08ArmCounts{}
	for _, c := range result.Arms {
		byID[c.ArmID] = c
	}
	a := byID["arm-a"]
	b := byID["arm-b"]
	if a.Expected != 4 || a.Supplied != 4 || a.Eligible != 4 || a.Missing != 0 || a.Unknown != 0 {
		t.Fatalf("arm-a counts unexpected: %+v", a)
	}
	if a.InCohort != 3 || a.DroppedFromCohort != 1 {
		t.Fatalf("arm-a cohort counts unexpected: %+v", a)
	}
	if b.Expected != 4 || b.Supplied != 3 || b.Eligible != 3 || b.Missing != 1 || b.Unknown != 1 {
		t.Fatalf("arm-b counts unexpected: %+v", b)
	}
	if b.InCohort != 3 || b.DroppedFromCohort != 0 {
		t.Fatalf("arm-b cohort counts unexpected: %+v", b)
	}
	if result.CohortSHA256 == "" {
		t.Fatalf("canonical cohort SHA must be non-empty")
	}
	// Missing key must be ETH at t1.
	for _, key := range result.Cohort {
		if key.Asset == "ETH" && key.TimestampUnixNano == KHSEX08khse08TestT1().UnixNano() {
			t.Fatalf("key missing from arm-b leaked into cohort: %+v", key)
		}
	}
}

func TestKHSEX08EmptyIntersection(t *testing.T) {
	schema := KHSEX08khse08TestSchema()
	armA := KHSEX08khse08TestArm("arm-a", schema, []KHSEX08Observation{
		KHSEX08khse08TestObs("BTC", KHSEX08khse08TestT0(), true, true, true),
	})
	armB := KHSEX08khse08TestArm("arm-b", schema, []KHSEX08Observation{
		KHSEX08khse08TestObs("ETH", KHSEX08khse08TestT1(), true, true, true),
	})
	result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armB}, KHSEX08DefaultLimits())
	if result.Status != KHSEX08StatusEmpty {
		t.Fatalf("status = %s, reason = %q, want EMPTY", result.Status, result.Reason)
	}
	if result.CohortSize != 0 || len(result.Cohort) != 0 {
		t.Fatalf("empty intersection must produce empty cohort, got size=%d", result.CohortSize)
	}
	if result.CohortSHA256 == "" {
		t.Fatalf("empty cohort must still have a canonical SHA")
	}
	for _, c := range result.Arms {
		if c.Expected != 4 || c.Missing != 3 || c.Unknown != 3 || c.Eligible != 1 || c.InCohort != 0 || c.DroppedFromCohort != 1 {
			t.Fatalf("arm %s counts unexpected: %+v", c.ArmID, c)
		}
	}
}

func TestKHSEX08ZeroEligibleSeparateFromUnknown(t *testing.T) {
	schema := KHSEX08khse08TestSchema()
	armA := KHSEX08khse08TestArm("arm-a", schema, KHSEX08khse08TestAllEligible())
	// arm-b supplies every key but all are excluded with distinct reasons.
	armB := KHSEX08khse08TestArm("arm-b", schema, []KHSEX08Observation{
		KHSEX08khse08TestObs("BTC", KHSEX08khse08TestT0(), false, true, true),
		KHSEX08khse08TestObs("BTC", KHSEX08khse08TestT1(), true, false, true),
		KHSEX08khse08TestObs("ETH", KHSEX08khse08TestT0(), true, true, false),
		KHSEX08khse08TestObs("ETH", KHSEX08khse08TestT1(), true, true, true),
	})
	// Make the last observation available only after the cutoff.
	armB.Observations[3].AvailableAtUTC = KHSEX08khse08TestCutoff().Add(time.Second)

	result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armB}, KHSEX08DefaultLimits())
	if result.Status != KHSEX08StatusEmpty {
		t.Fatalf("status = %s, reason = %q, want EMPTY", result.Status, result.Reason)
	}
	byID := map[string]KHSEX08ArmCounts{}
	for _, c := range result.Arms {
		byID[c.ArmID] = c
	}
	b := byID["arm-b"]
	if b.Supplied != 4 || b.Eligible != 0 || b.Excluded != 4 || b.Missing != 0 || b.Unknown != 0 {
		t.Fatalf("arm-b counts unexpected: %+v", b)
	}
	reasonCounts := map[KHSEX08ReasonCode]int{}
	for _, rc := range b.ExcludedReasons {
		reasonCounts[rc.Reason] = rc.Count
	}
	wantReasons := []KHSEX08ReasonCode{
		KHSEX08ReasonFeatureUnavailable,
		KHSEX08ReasonLabelUnavailable,
		KHSEX08ReasonCostUnavailable,
		KHSEX08ReasonAvailabilityAfterCutoff,
	}
	for _, r := range wantReasons {
		if reasonCounts[r] != 1 {
			t.Fatalf("reason %s count = %d, want 1 (all=%v)", r, reasonCounts[r], b.ExcludedReasons)
		}
	}
	// UNKNOWN is still reported explicitly with count zero.
	if _, ok := reasonCounts[KHSEX08ReasonUnknown]; !ok {
		t.Fatalf("UNKNOWN reason must be reported even when count is zero")
	}
	if reasonCounts[KHSEX08ReasonUnknown] != 0 {
		t.Fatalf("UNKNOWN count = %d, want 0", reasonCounts[KHSEX08ReasonUnknown])
	}
}

func TestKHSEX08SchemaMismatchRejected(t *testing.T) {
	schema := KHSEX08khse08TestSchema()
	armA := KHSEX08khse08TestArm("arm-a", schema, KHSEX08khse08TestAllEligible())

	cases := []struct {
		name   string
		mutate func(*KHSEX08Schema)
		want   string
	}{
		{"cost model", func(s *KHSEX08Schema) { s.CostModelID = "cost-v2" }, "schema mismatch"},
		{"feature set", func(s *KHSEX08Schema) { s.FeatureSetID = "features-v2" }, "schema mismatch"},
		{"label horizon", func(s *KHSEX08Schema) { s.LabelHorizon = "h10" }, "schema mismatch"},
		{"window", func(s *KHSEX08Schema) { s.WindowEndUTC = KHSEX08khse08TestT1().Add(time.Minute) }, "schema mismatch"},
		{"cutoff", func(s *KHSEX08Schema) { s.AvailabilityCutoffUTC = KHSEX08khse08TestCutoff().Add(time.Minute) }, "schema mismatch"},
		{"schema version", func(s *KHSEX08Schema) { s.SchemaVersion = "v2" }, "schema mismatch"},
		{"universe", func(s *KHSEX08Schema) {
			s.Universe = []string{"BTC", "SOL"}
			s.GridTimestampsUTC = []time.Time{KHSEX08khse08TestT0(), KHSEX08khse08TestT1()}
		}, "schema mismatch"},
	}
	for _, tc := range cases {
		schemaB := KHSEX08khse08TestSchema()
		tc.mutate(&schemaB)
		armB := KHSEX08khse08TestArm("arm-b", schemaB, KHSEX08khse08TestAllEligible())
		result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armB}, KHSEX08DefaultLimits())
		if result.Status != KHSEX08StatusInvalid {
			t.Fatalf("%s: status = %s, want INVALID", tc.name, result.Status)
		}
		if !strings.Contains(result.Reason, tc.want) {
			t.Fatalf("%s: reason = %q, want %q", tc.name, result.Reason, tc.want)
		}
	}
}

func TestKHSEX08DuplicateAndConflictRejected(t *testing.T) {
	schema := KHSEX08khse08TestSchema()
	armA := KHSEX08khse08TestArm("arm-a", schema, KHSEX08khse08TestAllEligible())

	dupObs := KHSEX08khse08TestAllEligible()
	dupObs = append(dupObs, KHSEX08khse08TestObs("BTC", KHSEX08khse08TestT0(), true, true, true))
	armDupObs := KHSEX08khse08TestArm("arm-b", schema, dupObs)
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armDupObs}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "duplicate observation") {
		t.Fatalf("duplicate observation: status=%s reason=%q", result.Status, result.Reason)
	}

	armDupID := KHSEX08khse08TestArm("arm-a", schema, KHSEX08khse08TestAllEligible())
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armDupID}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "duplicate arm ID") {
		t.Fatalf("duplicate arm ID: status=%s reason=%q", result.Status, result.Reason)
	}

	schemaDupUniverse := KHSEX08khse08TestSchema()
	schemaDupUniverse.Universe = []string{"BTC", "BTC"}
	armDupUniverse := KHSEX08khse08TestArm("arm-b", schemaDupUniverse, nil)
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armDupUniverse}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "duplicate universe asset") {
		t.Fatalf("duplicate universe: status=%s reason=%q", result.Status, result.Reason)
	}

	schemaDupGrid := KHSEX08khse08TestSchema()
	schemaDupGrid.GridTimestampsUTC = []time.Time{KHSEX08khse08TestT0(), KHSEX08khse08TestT0(), KHSEX08khse08TestT1()}
	armDupGrid := KHSEX08khse08TestArm("arm-b", schemaDupGrid, nil)
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armDupGrid}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "duplicate grid timestamp") {
		t.Fatalf("duplicate grid: status=%s reason=%q", result.Status, result.Reason)
	}

	// Observation outside the preregistered universe/grid is a conflict.
	outsideUniverse := KHSEX08khse08TestAllEligible()
	outsideUniverse[0].Asset = "SOL"
	armOutsideUniverse := KHSEX08khse08TestArm("arm-b", schema, outsideUniverse)
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armOutsideUniverse}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "outside preregistered universe") {
		t.Fatalf("outside universe: status=%s reason=%q", result.Status, result.Reason)
	}
	outsideGrid := KHSEX08khse08TestAllEligible()
	outsideGrid[0].TimestampUTC = KHSEX08khse08TestT1().Add(time.Minute)
	armOutsideGrid := KHSEX08khse08TestArm("arm-b", schema, outsideGrid)
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armOutsideGrid}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "outside preregistered grid") {
		t.Fatalf("outside grid: status=%s reason=%q", result.Status, result.Reason)
	}

	// Non-UTC observation timestamp or availability is rejected.
	nonUTC := KHSEX08khse08TestAllEligible()
	nonUTC[0].TimestampUTC = nonUTC[0].TimestampUTC.In(time.FixedZone("X", 3600))
	armNonUTC := KHSEX08khse08TestArm("arm-b", schema, nonUTC)
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armNonUTC}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid {
		t.Fatalf("non-UTC observation timestamp must be INVALID: %s", result.Status)
	}
	nonUTCAvail := KHSEX08khse08TestAllEligible()
	nonUTCAvail[0].AvailableAtUTC = nonUTCAvail[0].AvailableAtUTC.In(time.FixedZone("X", 3600))
	armNonUTCAvail := KHSEX08khse08TestArm("arm-b", schema, nonUTCAvail)
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armNonUTCAvail}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid {
		t.Fatalf("non-UTC availability must be INVALID: %s", result.Status)
	}
	nonUTCArm := KHSEX08khse08TestArm("arm-b", schema, KHSEX08khse08TestAllEligible())
	nonUTCArm.AvailableAtUTC = nonUTCArm.AvailableAtUTC.In(time.FixedZone("X", 3600))
	if result := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, nonUTCArm}, KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid {
		t.Fatalf("non-UTC arm availability must be INVALID: %s", result.Status)
	}
}

func TestKHSEX08BoundsRejected(t *testing.T) {
	schema := KHSEX08khse08TestSchema()
	arms := []KHSEX08ArmReceipt{
		KHSEX08khse08TestArm("arm-a", schema, KHSEX08khse08TestAllEligible()),
		KHSEX08khse08TestArm("arm-b", schema, KHSEX08khse08TestAllEligible()),
	}
	if result := KHSEX08BuildCohort(arms[:1], KHSEX08DefaultLimits()); result.Status != KHSEX08StatusInvalid {
		t.Fatalf("single arm must be INVALID, got %s", result.Status)
	}
	if result := KHSEX08BuildCohort(arms, KHSEX08Limits{}); result.Status != KHSEX08StatusInvalid {
		t.Fatalf("zero limits must be INVALID, got %s", result.Status)
	}
	limits := KHSEX08DefaultLimits()
	limits.MaxArms = 1
	if result := KHSEX08BuildCohort(arms, limits); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "arm cap") {
		t.Fatalf("arm cap: status=%s reason=%q", result.Status, result.Reason)
	}
	limits = KHSEX08DefaultLimits()
	limits.MaxWork = 5
	if result := KHSEX08BuildCohort(arms, limits); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "work cap") {
		t.Fatalf("work cap: status=%s reason=%q", result.Status, result.Reason)
	}
	limits = KHSEX08DefaultLimits()
	limits.MaxObservationsPerArm = 2
	if result := KHSEX08BuildCohort(arms, limits); result.Status != KHSEX08StatusInvalid || !strings.Contains(result.Reason, "observation cap") {
		t.Fatalf("observation cap: status=%s reason=%q", result.Status, result.Reason)
	}
	limits = KHSEX08DefaultLimits()
	limits.MaxUniverse = 1
	if result := KHSEX08BuildCohort(arms, limits); result.Status != KHSEX08StatusInvalid {
		t.Fatalf("universe cap must be INVALID, got %s", result.Status)
	}
	limits = KHSEX08DefaultLimits()
	limits.MaxGridTimestamps = 1
	if result := KHSEX08BuildCohort(arms, limits); result.Status != KHSEX08StatusInvalid {
		t.Fatalf("grid cap must be INVALID, got %s", result.Status)
	}
}

func TestKHSEX08ShuffledDeterministicOutput(t *testing.T) {
	schemaA := KHSEX08khse08TestSchema()
	obsA := KHSEX08khse08TestAllEligible()
	armA := KHSEX08khse08TestArm("arm-a", schemaA, obsA)

	// arm-b omits ETH@t1 like the earlier fixture.
	armB := KHSEX08khse08TestArm("arm-b", KHSEX08khse08TestSchema(), KHSEX08khse08TestAllEligible()[:3])
	original := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armB}, KHSEX08DefaultLimits())
	if original.Status != KHSEX08StatusOK {
		t.Fatalf("original failed: %s %s", original.Status, original.Reason)
	}

	// Shuffle observations, universe, grid, and arm order.
	schemaB := KHSEX08khse08TestSchema()
	schemaB.Universe = []string{"ETH", "BTC"}
	schemaB.GridTimestampsUTC = []time.Time{KHSEX08khse08TestT1(), KHSEX08khse08TestT0()}
	allA := KHSEX08khse08TestAllEligible()
	allA[0], allA[3] = allA[3], allA[0]
	allA[1], allA[2] = allA[2], allA[1]
	shuffledA := KHSEX08khse08TestArm("arm-a", schemaB, allA)
	schemaC := KHSEX08khse08TestSchema()
	schemaC.Universe = []string{"ETH", "BTC"}
	schemaC.GridTimestampsUTC = []time.Time{KHSEX08khse08TestT1(), KHSEX08khse08TestT0()}
	shuffledObs := KHSEX08khse08TestAllEligible()[:3]
	shuffledObs[0], shuffledObs[2] = shuffledObs[2], shuffledObs[0]
	shuffledB := KHSEX08khse08TestArm("arm-b", schemaC, shuffledObs)

	beforeA := KHSEX08khse08CopyArm(armA)
	beforeB := KHSEX08khse08CopyArm(armB)
	replay := KHSEX08BuildCohort([]KHSEX08ArmReceipt{shuffledB, shuffledA}, KHSEX08DefaultLimits())
	if replay.Status != original.Status || replay.Reason != original.Reason {
		t.Fatalf("shuffle changed status/reason: %+v vs %+v", replay, original)
	}
	if replay.SchemaSHA256 != original.SchemaSHA256 {
		t.Fatalf("shuffle changed schema SHA")
	}
	if replay.CohortSHA256 != original.CohortSHA256 {
		t.Fatalf("shuffle changed cohort SHA")
	}
	if !reflect.DeepEqual(replay.Cohort, original.Cohort) {
		t.Fatalf("shuffle changed cohort order/content: %+v vs %+v", replay.Cohort, original.Cohort)
	}
	if !reflect.DeepEqual(replay.Arms, original.Arms) {
		t.Fatalf("shuffle changed arm counts: %+v vs %+v", replay.Arms, original.Arms)
	}
	if !reflect.DeepEqual(replay, original) {
		t.Fatalf("exact replay mismatch after shuffle")
	}
	if !reflect.DeepEqual(armA, beforeA) || !reflect.DeepEqual(armB, beforeB) {
		t.Fatalf("cohort builder mutated caller-supplied receipts")
	}

	// Exact replay with identical input.
	again := KHSEX08BuildCohort([]KHSEX08ArmReceipt{armA, armB}, KHSEX08DefaultLimits())
	if !reflect.DeepEqual(again, original) {
		t.Fatalf("exact replay mismatch")
	}
}
