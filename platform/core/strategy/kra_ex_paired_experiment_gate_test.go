package strategy

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// KRAEX07 focused tests for the paired experiment fairness gate. Fixtures are
// synthetic, frozen and caller-supplied; no clock, network or filesystem access.

func KRAEX07kraex07TestLimits() KRAEX07Limits {
	return KRAEX07Limits{
		MaxArms:      8,
		MaxSeeds:     16,
		MaxFixtures:  16,
		MaxReceipts:  64,
		MaxCells:     256,
		MaxStringLen: 256,
	}
}

func KRAEX07kraex07TestWindowStart() time.Time {
	return time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
}

func KRAEX07kraex07TestWindowEnd() time.Time {
	return time.Date(2026, 4, 1, 1, 0, 0, 0, time.UTC)
}

func KRAEX07kraex07TestManifest() KRAEX07Manifest {
	return KRAEX07Manifest{
		ExperimentID:           "experiment-1",
		CompletenessEvidenceID: "H57-SEED-VARIANT-COMPLETENESS-001",
		WorldID:                "world-1",
		WorldManifestSHA256:    "world-manifest-sha256-1",
		DataSnapshotID:         "snapshot-1",
		WindowStartUTC:         KRAEX07kraex07TestWindowStart(),
		WindowEndUTC:           KRAEX07kraex07TestWindowEnd(),
		CostModelID:            "cost-v1",
		EvaluationSchemaID:     "eval-schema-v1",
		Arms: []KRAEX07ArmSpec{
			{ArmID: "baseline-1", Role: KRAEX07RoleBaseline},
			{ArmID: "candidate-1", Role: KRAEX07RoleCandidate},
		},
		Seeds:          []uint64{11, 22},
		FixtureIDs:     []string{"fixture-A"},
		Attempt:        1,
		Source:         "synthetic-kraex07-manifest",
		AvailableAtUTC: time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC),
	}
}

func KRAEX07kraex07TestCompleteReceipt(manifest KRAEX07Manifest, armID string, seed uint64, fixtureID string) KRAEX07ArmReceipt {
	return KRAEX07ArmReceipt{
		ReceiptID:           fmt.Sprintf("receipt-%s-%d-%s", armID, seed, fixtureID),
		ArmID:               armID,
		WorldID:             manifest.WorldID,
		WorldManifestSHA256: manifest.WorldManifestSHA256,
		Seed:                seed,
		FixtureID:           fixtureID,
		DataSnapshotID:      manifest.DataSnapshotID,
		WindowStartUTC:      manifest.WindowStartUTC,
		WindowEndUTC:        manifest.WindowEndUTC,
		CostModelID:         manifest.CostModelID,
		EvaluationSchemaID:  manifest.EvaluationSchemaID,
		Attempt:             manifest.Attempt,
		Status:              KRAEX07OutcomeComplete,
		OutcomeDigest:       fmt.Sprintf("outcome-%s-%d-%s", armID, seed, fixtureID),
		ObservedThroughUTC:  manifest.WindowEndUTC,
		Source:              "synthetic-kraex07-receipt",
		AvailableAtUTC:      manifest.AvailableAtUTC,
	}
}

func KRAEX07kraex07TestCompleteSet(manifest KRAEX07Manifest) []KRAEX07ArmReceipt {
	var receipts []KRAEX07ArmReceipt
	for _, seed := range manifest.Seeds {
		for _, fixture := range manifest.FixtureIDs {
			for _, arm := range manifest.Arms {
				receipts = append(receipts, KRAEX07kraex07TestCompleteReceipt(manifest, arm.ArmID, seed, fixture))
			}
		}
	}
	return receipts
}

func KRAEX07kraex07HasReason(result KRAEX07Result, code string) bool {
	return strings.Contains(result.Reason, code)
}

func KRAEX07kraex07FindCell(t *testing.T, result KRAEX07Result, armID string, seed uint64, fixtureID string) KRAEX07Cell {
	t.Helper()
	for _, cell := range result.Cells {
		if cell.ArmID == armID && cell.Seed == seed && cell.FixtureID == fixtureID {
			return cell
		}
	}
	t.Fatalf("cell %s/%d/%s not preserved in result", armID, seed, fixtureID)
	return KRAEX07Cell{}
}

func KRAEX07kraex07FindPair(t *testing.T, result KRAEX07Result, seed uint64, fixtureID string) KRAEX07Pair {
	t.Helper()
	for _, pair := range result.Pairs {
		if pair.Seed == seed && pair.FixtureID == fixtureID {
			return pair
		}
	}
	t.Fatalf("pair %d/%s not preserved in result", seed, fixtureID)
	return KRAEX07Pair{}
}

func TestKRAEX07ComparableHappyPath(t *testing.T) {
	manifest := KRAEX07kraex07TestManifest()
	receipts := KRAEX07kraex07TestCompleteSet(manifest)
	result := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusComparable {
		t.Fatalf("status = %s, reason = %q, want COMPARABLE", result.Status, result.Reason)
	}
	if !KRAEX07kraex07HasReason(result, KRAEX07ReasonAllComplete) {
		t.Fatalf("comparable reason = %q, want %s", result.Reason, KRAEX07ReasonAllComplete)
	}
	if len(result.Cells) != 4 {
		t.Fatalf("cells = %d, want 4", len(result.Cells))
	}
	if len(result.Pairs) != 2 {
		t.Fatalf("pairs = %d, want 2", len(result.Pairs))
	}
	if len(result.Missing) != 0 {
		t.Fatalf("missing = %d, want 0", len(result.Missing))
	}
	for _, pair := range result.Pairs {
		if !pair.Complete {
			t.Fatalf("pair %d/%s must be complete", pair.Seed, pair.FixtureID)
		}
		if len(pair.Receipts) != 2 {
			t.Fatalf("pair must contain one paired receipt per arm, got %d", len(pair.Receipts))
		}
		if pair.Receipts[0].ArmID != "baseline-1" || pair.Receipts[1].ArmID != "candidate-1" {
			t.Fatalf("paired receipt order unexpected: %+v", pair.Receipts)
		}
		if pair.Receipts[0].ReceiptID == "" || pair.Receipts[1].ReceiptID == "" {
			t.Fatalf("paired receipt IDs must be retained: %+v", pair.Receipts)
		}
	}
	// Deterministic cell order: seed ascending, fixture, arm ID ascending.
	wantOrder := []string{
		"baseline-1/11/fixture-A", "candidate-1/11/fixture-A",
		"baseline-1/22/fixture-A", "candidate-1/22/fixture-A",
	}
	for i, want := range wantOrder {
		got := fmt.Sprintf("%s/%d/%s", result.Cells[i].ArmID, result.Cells[i].Seed, result.Cells[i].FixtureID)
		if got != want {
			t.Fatalf("cell[%d] = %s, want %s", i, got, want)
		}
	}
}

func TestKRAEX07WrongWorldRejected(t *testing.T) {
	manifest := KRAEX07kraex07TestManifest()
	receipts := KRAEX07kraex07TestCompleteSet(manifest)
	receipts[0].WorldID = "other-world"
	result := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonWrongWorld) {
		t.Fatalf("wrong world ID: status=%s reason=%q", result.Status, result.Reason)
	}

	receipts = KRAEX07kraex07TestCompleteSet(manifest)
	receipts[1].WorldManifestSHA256 = "different-world-manifest"
	result = KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonWrongWorld) {
		t.Fatalf("wrong world manifest SHA: status=%s reason=%q", result.Status, result.Reason)
	}
}

func TestKRAEX07MismatchedBindingRejected(t *testing.T) {
	cases := []struct {
		name   string
		want   string
		mutate func(*KRAEX07ArmReceipt, *KRAEX07Manifest)
	}{
		{
			name: "mismatched cost",
			want: KRAEX07ReasonMismatchedCost,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.CostModelID = "cost-v2"
			},
		},
		{
			name: "mismatched data",
			want: KRAEX07ReasonMismatchedData,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.DataSnapshotID = "snapshot-2"
			},
		},
		{
			name: "mismatched window start",
			want: KRAEX07ReasonMismatchedWindow,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.WindowStartUTC = r.WindowStartUTC.Add(time.Minute)
			},
		},
		{
			name: "mismatched window end",
			want: KRAEX07ReasonMismatchedWindow,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.WindowEndUTC = r.WindowEndUTC.Add(time.Minute)
			},
		},
		{
			name: "mismatched evaluation schema",
			want: KRAEX07ReasonMismatchedSchema,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.EvaluationSchemaID = "eval-schema-v2"
			},
		},
		{
			name: "result from another attempt",
			want: KRAEX07ReasonAnotherAttempt,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.Attempt = 2
			},
		},
		{
			name: "cherry-picked seed",
			want: KRAEX07ReasonSeedNotPreregistered,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.Seed = 999
			},
		},
		{
			name: "fixture not preregistered",
			want: KRAEX07ReasonFixtureNotPreregistered,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.FixtureID = "fixture-B"
			},
		},
		{
			name: "arm not preregistered",
			want: KRAEX07ReasonArmNotPreregistered,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.ArmID = "arm-extra"
			},
		},
		{
			name: "early stop flag",
			want: KRAEX07ReasonEarlyStopEvidence,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.EarlyStopEvidence = true
			},
		},
		{
			name: "early stop status",
			want: KRAEX07ReasonEarlyStopEvidence,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.Status = KRAEX07OutcomeEarlyStopped
			},
		},
		{
			name: "observed through before window end",
			want: KRAEX07ReasonEarlyStopEvidence,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.ObservedThroughUTC = r.ObservedThroughUTC.Add(-time.Minute)
			},
		},
		{
			name: "observed through after window end",
			want: KRAEX07ReasonObservedWindowMismatch,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.ObservedThroughUTC = r.ObservedThroughUTC.Add(time.Minute)
			},
		},
		{
			name: "non-UTC availability",
			want: KRAEX07ReasonMalformedReceipt,
			mutate: func(r *KRAEX07ArmReceipt, _ *KRAEX07Manifest) {
				r.AvailableAtUTC = r.AvailableAtUTC.In(time.FixedZone("X", 3600))
			},
		},
	}
	for _, tc := range cases {
		manifest := KRAEX07kraex07TestManifest()
		receipts := KRAEX07kraex07TestCompleteSet(manifest)
		tc.mutate(&receipts[0], &manifest)
		result := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
		if result.Status != KRAEX07StatusInvalid {
			t.Fatalf("%s: status = %s, want INVALID (reason %q)", tc.name, result.Status, result.Reason)
		}
		if !KRAEX07kraex07HasReason(result, tc.want) {
			t.Fatalf("%s: reason = %q, want code %s", tc.name, result.Reason, tc.want)
		}
	}
}

func TestKRAEX07EarlyStopEvidenceRejected(t *testing.T) {
	manifest := KRAEX07kraex07TestManifest()
	receipts := KRAEX07kraex07TestCompleteSet(manifest)
	receipts[2].ObservedThroughUTC = manifest.WindowEndUTC.Add(-30 * time.Minute)
	result := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonEarlyStopEvidence) {
		t.Fatalf("early-stop partial observation: status=%s reason=%q", result.Status, result.Reason)
	}
}

func TestKRAEX07FailedArmKept(t *testing.T) {
	manifest := KRAEX07kraex07TestManifest()
	receipts := KRAEX07kraex07TestCompleteSet(manifest)
	// Seed 11 candidate failed; it must stay in cells and paired receipts.
	for i := range receipts {
		if receipts[i].ArmID == "candidate-1" && receipts[i].Seed == 11 {
			receipts[i].Status = KRAEX07OutcomeFailed
			receipts[i].OutcomeDigest = "negative-outcome-digest"
			receipts[i].ObservedThroughUTC = time.Time{}
		}
	}
	result := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusHold {
		t.Fatalf("status = %s, reason = %q, want HOLD", result.Status, result.Reason)
	}
	if !KRAEX07kraex07HasReason(result, KRAEX07ReasonFailedArmRetained) {
		t.Fatalf("reason = %q, want FAILED_ARM_RETAINED", result.Reason)
	}
	cell := KRAEX07kraex07FindCell(t, result, "candidate-1", 11, "fixture-A")
	if cell.Status != KRAEX07CellFailed {
		t.Fatalf("failed cell status = %s, want FAILED", cell.Status)
	}
	if cell.ReceiptID == "" {
		t.Fatalf("failed arm receipt ID must be retained")
	}
	pair11 := KRAEX07kraex07FindPair(t, result, 11, "fixture-A")
	if pair11.Complete {
		t.Fatalf("pair containing a failed arm must not be complete")
	}
	foundFailed := false
	for _, paired := range pair11.Receipts {
		if paired.ArmID == "candidate-1" {
			if paired.Status != KRAEX07CellFailed || paired.ReceiptID == "" {
				t.Fatalf("failed arm must be kept in pair: %+v", paired)
			}
			foundFailed = true
		}
	}
	if !foundFailed {
		t.Fatalf("failed arm missing from paired receipts")
	}
	pair22 := KRAEX07kraex07FindPair(t, result, 22, "fixture-A")
	if !pair22.Complete {
		t.Fatalf("untouched pair must remain complete")
	}
}

func TestKRAEX07MissingSeedHold(t *testing.T) {
	manifest := KRAEX07kraex07TestManifest()
	all := KRAEX07kraex07TestCompleteSet(manifest)
	var onlySeed11 []KRAEX07ArmReceipt
	for _, receipt := range all {
		if receipt.Seed == 11 {
			onlySeed11 = append(onlySeed11, receipt)
		}
	}
	result := KRAEX07EvaluateGate(manifest, onlySeed11, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusHold {
		t.Fatalf("status = %s, reason = %q, want HOLD", result.Status, result.Reason)
	}
	if !KRAEX07kraex07HasReason(result, KRAEX07ReasonMissingReceipt) {
		t.Fatalf("reason = %q, want MISSING_RECEIPT", result.Reason)
	}
	if len(result.Missing) != 2 {
		t.Fatalf("missing cells = %d, want 2 (one seed x two arms)", len(result.Missing))
	}
	for _, key := range result.Missing {
		if key.Seed != 22 {
			t.Fatalf("missing key has unexpected seed: %+v", key)
		}
	}
	cell := KRAEX07kraex07FindCell(t, result, "baseline-1", 22, "fixture-A")
	if cell.Status != KRAEX07CellAbsent || cell.ReceiptID != "" {
		t.Fatalf("missing seed cell = %+v, want ABSENT with no receipt", cell)
	}
	pair22 := KRAEX07kraex07FindPair(t, result, 22, "fixture-A")
	if pair22.Complete {
		t.Fatalf("pair for missing seed must not be complete")
	}
	if len(pair22.Receipts) != 2 {
		t.Fatalf("pair must retain every arm slot, got %d", len(pair22.Receipts))
	}
	for _, paired := range pair22.Receipts {
		if paired.Status != KRAEX07CellAbsent {
			t.Fatalf("missing seed paired receipt = %+v, want ABSENT", paired)
		}
	}

	// Explicit MISSING receipt is distinguished from absent and holds.
	explicit := KRAEX07kraex07TestCompleteSet(manifest)
	for i := range explicit {
		if explicit[i].ArmID == "baseline-1" && explicit[i].Seed == 22 {
			explicit[i].Status = KRAEX07OutcomeMissing
			explicit[i].OutcomeDigest = ""
			explicit[i].ObservedThroughUTC = time.Time{}
		}
	}
	result = KRAEX07EvaluateGate(manifest, explicit, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusHold || !KRAEX07kraex07HasReason(result, KRAEX07ReasonExplicitMissing) {
		t.Fatalf("explicit missing: status=%s reason=%q", result.Status, result.Reason)
	}
	missingCell := KRAEX07kraex07FindCell(t, result, "baseline-1", 22, "fixture-A")
	if missingCell.Status != KRAEX07CellMissing || missingCell.ReceiptID == "" {
		t.Fatalf("explicit missing cell must retain receipt ID and MISSING status: %+v", missingCell)
	}
	found := false
	for _, key := range result.Missing {
		if key.ArmID == "baseline-1" && key.Seed == 22 && key.FixtureID == "fixture-A" {
			found = true
		}
	}
	if !found {
		t.Fatalf("explicit missing cell not listed in Missing")
	}
}

func TestKRAEX07DuplicatesAndBoundsRejected(t *testing.T) {
	manifest := KRAEX07kraex07TestManifest()

	// Duplicate receipt for one cell.
	receipts := KRAEX07kraex07TestCompleteSet(manifest)
	dup := receipts[0]
	dup.ReceiptID = "receipt-duplicate-cell"
	receipts = append(receipts, dup)
	result := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonDuplicateReceipt) {
		t.Fatalf("duplicate cell: status=%s reason=%q", result.Status, result.Reason)
	}

	// Duplicate receipt ID across cells.
	receipts = KRAEX07kraex07TestCompleteSet(manifest)
	receipts[1].ReceiptID = receipts[0].ReceiptID
	result = KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonDuplicateReceiptID) {
		t.Fatalf("duplicate receipt ID: status=%s reason=%q", result.Status, result.Reason)
	}

	// Explicit caps.
	receipts = KRAEX07kraex07TestCompleteSet(manifest)
	limits := KRAEX07kraex07TestLimits()
	limits.MaxReceipts = 2
	result = KRAEX07EvaluateGate(manifest, receipts, limits)
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonLimits) {
		t.Fatalf("receipt cap: status=%s reason=%q", result.Status, result.Reason)
	}
	limits = KRAEX07kraex07TestLimits()
	limits.MaxCells = 3
	result = KRAEX07EvaluateGate(manifest, receipts, limits)
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonLimits) {
		t.Fatalf("cell cap: status=%s reason=%q", result.Status, result.Reason)
	}
	result = KRAEX07EvaluateGate(manifest, receipts, KRAEX07Limits{})
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonLimits) {
		t.Fatalf("zero limits: status=%s reason=%q", result.Status, result.Reason)
	}

	// Manifest requires both baseline and candidate.
	badManifest := manifest
	badManifest.Arms = []KRAEX07ArmSpec{{ArmID: "baseline-1", Role: KRAEX07RoleBaseline}}
	result = KRAEX07EvaluateGate(badManifest, nil, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonMalformedManifest) {
		t.Fatalf("missing candidate arm: status=%s reason=%q", result.Status, result.Reason)
	}
	badManifest = manifest
	badManifest.Seeds = []uint64{11, 11}
	result = KRAEX07EvaluateGate(badManifest, nil, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonMalformedManifest) {
		t.Fatalf("duplicate manifest seed: status=%s reason=%q", result.Status, result.Reason)
	}
	badManifest = manifest
	badManifest.CompletenessEvidenceID = ""
	result = KRAEX07EvaluateGate(badManifest, nil, KRAEX07kraex07TestLimits())
	if result.Status != KRAEX07StatusInvalid || !KRAEX07kraex07HasReason(result, KRAEX07ReasonMalformedManifest) {
		t.Fatalf("missing completeness evidence ID: status=%s reason=%q", result.Status, result.Reason)
	}
	if count, err := KRAEX07kraex07ExpectedCellCount(manifest); err != nil || count != 4 {
		t.Fatalf("expected cell count = %d (err %v), want 4", count, err)
	}
}

func TestKRAEX07ExactReplayAndImmutability(t *testing.T) {
	manifest := KRAEX07kraex07TestManifest()
	receipts := KRAEX07kraex07TestCompleteSet(manifest)

	manifestBefore := manifest
	manifestBefore.Arms = append([]KRAEX07ArmSpec(nil), manifest.Arms...)
	manifestBefore.Seeds = append([]uint64(nil), manifest.Seeds...)
	manifestBefore.FixtureIDs = append([]string(nil), manifest.FixtureIDs...)
	receiptsBefore := append([]KRAEX07ArmReceipt(nil), receipts...)

	first := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	second := KRAEX07EvaluateGate(manifest, receipts, KRAEX07kraex07TestLimits())
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("exact replay mismatch")
	}

	// Shuffled receipt order must produce the same deterministic result.
	shuffled := append([]KRAEX07ArmReceipt(nil), receipts...)
	for i := 0; i < len(shuffled)/2; i++ {
		j := len(shuffled) - 1 - i
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}
	third := KRAEX07EvaluateGate(manifest, shuffled, KRAEX07kraex07TestLimits())
	if !reflect.DeepEqual(third, first) {
		t.Fatalf("receipt order changed the deterministic gate result")
	}

	if !reflect.DeepEqual(manifest, manifestBefore) {
		t.Fatalf("gate mutated the manifest")
	}
	if !reflect.DeepEqual(receipts, receiptsBefore) {
		t.Fatalf("gate mutated caller-supplied receipts")
	}
}
