package strategy

// KRA-EX07: paired experiment matrix fairness gate.
//
// This primitive validates eligibility of an existing matched evaluation matrix
// for comparison between baseline and candidate arms under one preregistered
// world manifest. It consumes caller-supplied outcome receipts (including an
// external H57 seed-by-variant completeness reference ID) and does not implement
// another seed census, data ingestion, world generation or experiment
// scheduling. It does not rank arms, compute statistical significance or
// promote any strategy.
//
// Outcomes:
//   - COMPARABLE: every preregistered (arm, seed, fixture) cell has an intact
//     COMPLETE receipt with exact shared world/data/window/cost/schema bindings.
//   - HOLD: the matrix is well formed but at least one cell is absent, explicitly
//     MISSING or FAILED. Missing evidence is retained as UNKNOWN, never
//     fabricated, and failed arms stay in the result.
//   - INVALID: evidence violates the preregistered contract (wrong world,
//     mismatched data/window/cost/schema, early-stop evidence, a result from
//     another attempt, cherry-picked seed/fixture/arm, duplicate or malformed
//     receipt).
//
// All identifiers in this file are prefixed with KRAEX07 (or kraex07) to avoid
// collisions with existing package strategy primitives.

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// KRAEX07OutcomeStatus is the declared status of one arm outcome receipt.
type KRAEX07OutcomeStatus string

// KRAEX07 outcome status values.
const (
	KRAEX07OutcomeComplete     KRAEX07OutcomeStatus = "COMPLETE"
	KRAEX07OutcomeFailed       KRAEX07OutcomeStatus = "FAILED"
	KRAEX07OutcomeMissing      KRAEX07OutcomeStatus = "MISSING"
	KRAEX07OutcomeEarlyStopped KRAEX07OutcomeStatus = "EARLY_STOPPED"
)

// KRAEX07ArmRole distinguishes baseline from candidate arms.
type KRAEX07ArmRole string

// KRAEX07 arm role values.
const (
	KRAEX07RoleBaseline  KRAEX07ArmRole = "BASELINE"
	KRAEX07RoleCandidate KRAEX07ArmRole = "CANDIDATE"
)

// KRAEX07Status is the gate outcome: COMPARABLE, HOLD or INVALID.
type KRAEX07Status string

// KRAEX07 gate status values.
const (
	KRAEX07StatusComparable KRAEX07Status = "COMPARABLE"
	KRAEX07StatusHold       KRAEX07Status = "HOLD"
	KRAEX07StatusInvalid    KRAEX07Status = "INVALID"
)

// KRAEX07CellStatus is the status of one matrix cell. ABSENT means no receipt
// was supplied at all; MISSING means an explicit MISSING receipt was supplied.
type KRAEX07CellStatus string

// KRAEX07 cell status values.
const (
	KRAEX07CellComplete KRAEX07CellStatus = "COMPLETE"
	KRAEX07CellFailed   KRAEX07CellStatus = "FAILED"
	KRAEX07CellMissing  KRAEX07CellStatus = "MISSING"
	KRAEX07CellAbsent   KRAEX07CellStatus = "ABSENT"
)

// KRAEX07 reason codes. Reasons are deterministic uppercase codes; INVALID
// results carry one code plus a human-readable detail.
const (
	KRAEX07ReasonLimits                  = "LIMITS"
	KRAEX07ReasonMalformedManifest       = "MALFORMED_MANIFEST"
	KRAEX07ReasonMalformedReceipt        = "MALFORMED_RECEIPT"
	KRAEX07ReasonWrongWorld              = "WRONG_WORLD"
	KRAEX07ReasonMismatchedData          = "MISMATCHED_DATA"
	KRAEX07ReasonMismatchedWindow        = "MISMATCHED_WINDOW"
	KRAEX07ReasonMismatchedCost          = "MISMATCHED_COST"
	KRAEX07ReasonMismatchedSchema        = "MISMATCHED_SCHEMA"
	KRAEX07ReasonAnotherAttempt          = "ANOTHER_ATTEMPT"
	KRAEX07ReasonArmNotPreregistered     = "ARM_NOT_PREREGISTERED"
	KRAEX07ReasonSeedNotPreregistered    = "SEED_NOT_PREREGISTERED"
	KRAEX07ReasonFixtureNotPreregistered = "FIXTURE_NOT_PREREGISTERED"
	KRAEX07ReasonDuplicateReceipt        = "DUPLICATE_RECEIPT"
	KRAEX07ReasonDuplicateReceiptID      = "DUPLICATE_RECEIPT_ID"
	KRAEX07ReasonEarlyStopEvidence       = "EARLY_STOP_EVIDENCE"
	KRAEX07ReasonObservedWindowMismatch  = "OBSERVED_WINDOW_MISMATCH"
	KRAEX07ReasonMissingReceipt          = "MISSING_RECEIPT"
	KRAEX07ReasonExplicitMissing         = "EXPLICIT_MISSING"
	KRAEX07ReasonFailedArmRetained       = "FAILED_ARM_RETAINED"
	KRAEX07ReasonAllComplete             = "ALL_PREREGISTERED_PAIRED_OUTCOMES_COMPLETE"
)

// KRAEX07Limits carries explicit caller-supplied bounds. Every field must be
// finite and strictly positive; zero values are rejected rather than defaulted.
type KRAEX07Limits struct {
	MaxArms      int
	MaxSeeds     int
	MaxFixtures  int
	MaxReceipts  int
	MaxCells     int64
	MaxStringLen int
}

// KRAEX07DefaultLimits returns explicit, bounded defaults.
func KRAEX07DefaultLimits() KRAEX07Limits {
	return KRAEX07Limits{
		MaxArms:      32,
		MaxSeeds:     1024,
		MaxFixtures:  64,
		MaxReceipts:  100000,
		MaxCells:     100000,
		MaxStringLen: 512,
	}
}

func KRAEX07kraex07LimitsOK(limits KRAEX07Limits) bool {
	return limits.MaxArms > 0 &&
		limits.MaxSeeds > 0 &&
		limits.MaxFixtures > 0 &&
		limits.MaxReceipts > 0 &&
		limits.MaxCells > 0 &&
		limits.MaxStringLen > 0
}

// KRAEX07ArmSpec is one preregistered arm with its role.
type KRAEX07ArmSpec struct {
	ArmID string
	Role  KRAEX07ArmRole
}

// KRAEX07Manifest is the preregistered matrix contract: arm IDs/roles, world
// manifest binding, data snapshot, time window, cost model, evaluation schema,
// seed set, fixture IDs and attempt number. CompletenessEvidenceID references
// the external H57 seed-by-variant completeness receipt consumed by this gate.
type KRAEX07Manifest struct {
	ExperimentID           string
	CompletenessEvidenceID string
	WorldID                string
	WorldManifestSHA256    string
	DataSnapshotID         string
	WindowStartUTC         time.Time
	WindowEndUTC           time.Time
	CostModelID            string
	EvaluationSchemaID     string
	Arms                   []KRAEX07ArmSpec
	Seeds                  []uint64
	FixtureIDs             []string
	Attempt                int
	Source                 string
	AvailableAtUTC         time.Time
}

// KRAEX07ArmReceipt is one frozen, caller-supplied outcome receipt. It must
// bind exactly to the manifest; a COMPLETE receipt must cover through the
// window end and must not carry early-stop evidence.
type KRAEX07ArmReceipt struct {
	ReceiptID           string
	ArmID               string
	WorldID             string
	WorldManifestSHA256 string
	Seed                uint64
	FixtureID           string
	DataSnapshotID      string
	WindowStartUTC      time.Time
	WindowEndUTC        time.Time
	CostModelID         string
	EvaluationSchemaID  string
	Attempt             int
	Status              KRAEX07OutcomeStatus
	OutcomeDigest       string
	ObservedThroughUTC  time.Time
	EarlyStopEvidence   bool
	Source              string
	AvailableAtUTC      time.Time
}

// KRAEX07Cell is one retained matrix cell; failed and missing cells are kept.
type KRAEX07Cell struct {
	ArmID         string
	Seed          uint64
	FixtureID     string
	ReceiptID     string
	Status        KRAEX07CellStatus
	OutcomeDigest string
}

// KRAEX07PairedID is an arm's paired receipt reference within one pair.
type KRAEX07PairedID struct {
	ArmID     string
	ReceiptID string
	Status    KRAEX07CellStatus
}

// KRAEX07Pair groups receipt IDs for all arms at one (seed, fixture) key.
type KRAEX07Pair struct {
	Seed      uint64
	FixtureID string
	Complete  bool
	Receipts  []KRAEX07PairedID
}

// KRAEX07CellKey identifies an expected matrix cell without a receipt or for
// missing-evidence reporting.
type KRAEX07CellKey struct {
	ArmID     string
	Seed      uint64
	FixtureID string
}

// KRAEX07Result is the deterministic gate outcome. Cells and Pairs retain all
// receipts (including FAILED ones); Missing lists absent and explicit-missing
// cells in deterministic order.
type KRAEX07Result struct {
	Status  KRAEX07Status
	Reason  string
	Cells   []KRAEX07Cell
	Pairs   []KRAEX07Pair
	Missing []KRAEX07CellKey
}

func KRAEX07kraex07ValidString(s string, maxLen int) bool {
	if s == "" || len(s) > maxLen {
		return false
	}
	if strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func KRAEX07kraex07ValidUTC(ts time.Time) bool {
	return !ts.IsZero() && ts.Location() == time.UTC
}

// kraex07JoinCodes returns a sorted, comma-separated list of unique codes.
func KRAEX07kraex07JoinCodes(codes []string) string {
	if len(codes) == 0 {
		return ""
	}
	seen := make(map[string]struct{}, len(codes))
	unique := make([]string, 0, len(codes))
	for _, code := range codes {
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		unique = append(unique, code)
	}
	sort.Strings(unique)
	return strings.Join(unique, ", ")
}

// KRAEX07EvaluateGate validates a paired evaluation matrix against its
// preregistered manifest. The manifest and receipts are never mutated and the
// result is deterministic for identical inputs.
func KRAEX07EvaluateGate(manifest KRAEX07Manifest, receipts []KRAEX07ArmReceipt, limits KRAEX07Limits) KRAEX07Result {
	invalid := func(code, detail string) KRAEX07Result {
		return KRAEX07Result{
			Status: KRAEX07StatusInvalid,
			Reason: code + ": " + detail,
		}
	}
	if !KRAEX07kraex07LimitsOK(limits) {
		return invalid(KRAEX07ReasonLimits, "limits must be explicit, finite and positive")
	}

	// Validate the preregistered manifest.
	m := manifest
	for _, field := range []string{
		m.ExperimentID, m.CompletenessEvidenceID, m.WorldID, m.WorldManifestSHA256,
		m.DataSnapshotID, m.CostModelID, m.EvaluationSchemaID, m.Source,
	} {
		if !KRAEX07kraex07ValidString(field, limits.MaxStringLen) {
			return invalid(KRAEX07ReasonMalformedManifest, "manifest identifiers must be non-empty, trimmed and bounded")
		}
	}
	if !KRAEX07kraex07ValidUTC(m.WindowStartUTC) || !KRAEX07kraex07ValidUTC(m.WindowEndUTC) {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest window bounds must be explicit UTC")
	}
	if !m.WindowStartUTC.Before(m.WindowEndUTC) {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest window start must precede window end")
	}
	if !KRAEX07kraex07ValidUTC(m.AvailableAtUTC) {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest availability timestamp must be explicit UTC")
	}
	if m.Attempt < 1 {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest attempt must be positive")
	}
	if len(m.Arms) < 2 || len(m.Arms) > limits.MaxArms {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest requires at least baseline and candidate arms within the arm cap")
	}
	armRoles := make(map[string]KRAEX07ArmRole, len(m.Arms))
	hasBaseline, hasCandidate := false, false
	for _, arm := range m.Arms {
		if !KRAEX07kraex07ValidString(arm.ArmID, limits.MaxStringLen) {
			return invalid(KRAEX07ReasonMalformedManifest, "manifest arm ID must be non-empty, trimmed and bounded")
		}
		if _, dup := armRoles[arm.ArmID]; dup {
			return invalid(KRAEX07ReasonMalformedManifest, "duplicate manifest arm ID")
		}
		if arm.Role != KRAEX07RoleBaseline && arm.Role != KRAEX07RoleCandidate {
			return invalid(KRAEX07ReasonMalformedManifest, "manifest arm role must be BASELINE or CANDIDATE")
		}
		if arm.Role == KRAEX07RoleBaseline {
			hasBaseline = true
		}
		if arm.Role == KRAEX07RoleCandidate {
			hasCandidate = true
		}
		armRoles[arm.ArmID] = arm.Role
	}
	if !hasBaseline || !hasCandidate {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest requires at least one baseline and one candidate arm")
	}
	if len(m.Seeds) < 1 || len(m.Seeds) > limits.MaxSeeds {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest seed set must be non-empty and within the seed cap")
	}
	seedSet := make(map[uint64]struct{}, len(m.Seeds))
	for _, seed := range m.Seeds {
		if _, dup := seedSet[seed]; dup {
			return invalid(KRAEX07ReasonMalformedManifest, "duplicate manifest seed")
		}
		seedSet[seed] = struct{}{}
	}
	if len(m.FixtureIDs) < 1 || len(m.FixtureIDs) > limits.MaxFixtures {
		return invalid(KRAEX07ReasonMalformedManifest, "manifest fixture set must be non-empty and within the fixture cap")
	}
	fixtureSet := make(map[string]struct{}, len(m.FixtureIDs))
	for _, fixture := range m.FixtureIDs {
		if !KRAEX07kraex07ValidString(fixture, limits.MaxStringLen) {
			return invalid(KRAEX07ReasonMalformedManifest, "manifest fixture ID must be non-empty, trimmed and bounded")
		}
		if _, dup := fixtureSet[fixture]; dup {
			return invalid(KRAEX07ReasonMalformedManifest, "duplicate manifest fixture ID")
		}
		fixtureSet[fixture] = struct{}{}
	}
	// Expected cell count = arms * seeds * fixtures, guarded against overflow
	// and bounded by MaxCells.
	cells := int64(len(m.Arms))
	if cells > limits.MaxCells/int64(len(m.Seeds)) {
		return invalid(KRAEX07ReasonLimits, "cell cap exceeded for arms*seeds")
	}
	cells *= int64(len(m.Seeds))
	if cells > limits.MaxCells/int64(len(m.FixtureIDs)) {
		return invalid(KRAEX07ReasonLimits, "cell cap exceeded for arms*seeds*fixtures")
	}
	cells *= int64(len(m.FixtureIDs))

	if len(receipts) > limits.MaxReceipts {
		return invalid(KRAEX07ReasonLimits, "receipt cap exceeded")
	}

	// Sort receipts so validation and output are independent of input order.
	sortedReceipts := append([]KRAEX07ArmReceipt(nil), receipts...)
	sort.Slice(sortedReceipts, func(i, j int) bool {
		a, b := sortedReceipts[i], sortedReceipts[j]
		if a.ArmID != b.ArmID {
			return a.ArmID < b.ArmID
		}
		if a.Seed != b.Seed {
			return a.Seed < b.Seed
		}
		if a.FixtureID != b.FixtureID {
			return a.FixtureID < b.FixtureID
		}
		return a.ReceiptID < b.ReceiptID
	})

	receiptByCell := make(map[KRAEX07CellKey]KRAEX07ArmReceipt, len(sortedReceipts))
	seenReceiptIDs := make(map[string]struct{}, len(sortedReceipts))
	for _, r := range sortedReceipts {
		for _, field := range []string{
			r.ReceiptID, r.ArmID, r.FixtureID, r.WorldID, r.WorldManifestSHA256,
			r.DataSnapshotID, r.CostModelID, r.EvaluationSchemaID, r.Source,
		} {
			if !KRAEX07kraex07ValidString(field, limits.MaxStringLen) {
				return invalid(KRAEX07ReasonMalformedReceipt, "receipt fields must be non-empty, trimmed and bounded")
			}
		}
		if r.OutcomeDigest != "" && !KRAEX07kraex07ValidString(r.OutcomeDigest, limits.MaxStringLen) {
			return invalid(KRAEX07ReasonMalformedReceipt, "receipt outcome digest must be trimmed and bounded")
		}
		if !KRAEX07kraex07ValidUTC(r.AvailableAtUTC) {
			return invalid(KRAEX07ReasonMalformedReceipt, "receipt availability timestamp must be explicit UTC")
		}
		if !r.ObservedThroughUTC.IsZero() && !KRAEX07kraex07ValidUTC(r.ObservedThroughUTC) {
			return invalid(KRAEX07ReasonMalformedReceipt, "receipt observed-through timestamp must be explicit UTC when present")
		}

		// Attempt binding: no successful result (indeed no receipt) from
		// another attempt may enter this matrix.
		if r.Attempt != m.Attempt {
			return invalid(KRAEX07ReasonAnotherAttempt, "receipt attempt differs from preregistered manifest attempt")
		}
		if _, ok := armRoles[r.ArmID]; !ok {
			return invalid(KRAEX07ReasonArmNotPreregistered, "receipt arm is not preregistered")
		}
		if _, ok := seedSet[r.Seed]; !ok {
			return invalid(KRAEX07ReasonSeedNotPreregistered, "receipt seed is not preregistered (seed cherry-picking rejected)")
		}
		if _, ok := fixtureSet[r.FixtureID]; !ok {
			return invalid(KRAEX07ReasonFixtureNotPreregistered, "receipt fixture is not preregistered")
		}

		// Exact shared world/data/window/cost/schema bindings.
		if r.WorldID != m.WorldID || r.WorldManifestSHA256 != m.WorldManifestSHA256 {
			return invalid(KRAEX07ReasonWrongWorld, "receipt world binding differs from manifest")
		}
		if r.DataSnapshotID != m.DataSnapshotID {
			return invalid(KRAEX07ReasonMismatchedData, "receipt data snapshot differs from manifest")
		}
		if !r.WindowStartUTC.Equal(m.WindowStartUTC) || !r.WindowEndUTC.Equal(m.WindowEndUTC) {
			return invalid(KRAEX07ReasonMismatchedWindow, "receipt window differs from manifest")
		}
		if r.CostModelID != m.CostModelID {
			return invalid(KRAEX07ReasonMismatchedCost, "receipt cost model differs from manifest")
		}
		if r.EvaluationSchemaID != m.EvaluationSchemaID {
			return invalid(KRAEX07ReasonMismatchedSchema, "receipt evaluation schema differs from manifest")
		}

		// Early-stop evidence of any kind invalidates the cell: early stopping
		// would condition the evaluated window on observed results.
		if r.EarlyStopEvidence {
			return invalid(KRAEX07ReasonEarlyStopEvidence, "receipt carries early-stop evidence")
		}
		switch r.Status {
		case KRAEX07OutcomeComplete:
			if !KRAEX07kraex07ValidString(r.OutcomeDigest, limits.MaxStringLen) {
				return invalid(KRAEX07ReasonMalformedReceipt, "complete receipt requires an outcome digest")
			}
			if !KRAEX07kraex07ValidUTC(r.ObservedThroughUTC) {
				return invalid(KRAEX07ReasonEarlyStopEvidence, "complete receipt has no explicit UTC observed-through timestamp")
			}
			if r.ObservedThroughUTC.Before(m.WindowEndUTC) {
				return invalid(KRAEX07ReasonEarlyStopEvidence, "complete receipt stops before the preregistered window end")
			}
			if r.ObservedThroughUTC.After(m.WindowEndUTC) {
				return invalid(KRAEX07ReasonObservedWindowMismatch, "complete receipt observes beyond the preregistered window end")
			}
		case KRAEX07OutcomeFailed, KRAEX07OutcomeMissing:
			// Failed and explicitly missing receipts are retained as negative
			// evidence; they never produce a COMPARABLE outcome.
			if !r.ObservedThroughUTC.IsZero() && r.ObservedThroughUTC.After(m.WindowEndUTC) {
				return invalid(KRAEX07ReasonObservedWindowMismatch, "receipt observes beyond the preregistered window end")
			}
		default:
			if r.Status == KRAEX07OutcomeEarlyStopped {
				return invalid(KRAEX07ReasonEarlyStopEvidence, "receipt status records early stopping")
			}
			return invalid(KRAEX07ReasonMalformedReceipt, "receipt status is not COMPLETE, FAILED or MISSING")
		}

		if _, dup := seenReceiptIDs[r.ReceiptID]; dup {
			return invalid(KRAEX07ReasonDuplicateReceiptID, "duplicate receipt ID")
		}
		seenReceiptIDs[r.ReceiptID] = struct{}{}
		key := KRAEX07CellKey{ArmID: r.ArmID, Seed: r.Seed, FixtureID: r.FixtureID}
		if _, dup := receiptByCell[key]; dup {
			return invalid(KRAEX07ReasonDuplicateReceipt, "duplicate receipt for one matrix cell")
		}
		receiptByCell[key] = r
	}

	// Canonical arm, seed and fixture ordering.
	armIDs := make([]string, 0, len(armRoles))
	for armID := range armRoles {
		armIDs = append(armIDs, armID)
	}
	sort.Strings(armIDs)
	seeds := append([]uint64(nil), m.Seeds...)
	sort.Slice(seeds, func(i, j int) bool { return seeds[i] < seeds[j] })
	fixtures := append([]string(nil), m.FixtureIDs...)
	sort.Strings(fixtures)

	result := KRAEX07Result{}
	var holdCodes []string
	for _, seed := range seeds {
		for _, fixture := range fixtures {
			pair := KRAEX07Pair{
				Seed:      seed,
				FixtureID: fixture,
				Complete:  true,
			}
			for _, armID := range armIDs {
				key := KRAEX07CellKey{ArmID: armID, Seed: seed, FixtureID: fixture}
				receipt, present := receiptByCell[key]
				cell := KRAEX07Cell{ArmID: armID, Seed: seed, FixtureID: fixture}
				if !present {
					cell.Status = KRAEX07CellAbsent
					result.Missing = append(result.Missing, key)
					holdCodes = append(holdCodes, KRAEX07ReasonMissingReceipt)
				} else {
					cell.ReceiptID = receipt.ReceiptID
					cell.OutcomeDigest = receipt.OutcomeDigest
					switch receipt.Status {
					case KRAEX07OutcomeComplete:
						cell.Status = KRAEX07CellComplete
					case KRAEX07OutcomeFailed:
						cell.Status = KRAEX07CellFailed
						holdCodes = append(holdCodes, KRAEX07ReasonFailedArmRetained)
					case KRAEX07OutcomeMissing:
						cell.Status = KRAEX07CellMissing
						result.Missing = append(result.Missing, key)
						holdCodes = append(holdCodes, KRAEX07ReasonExplicitMissing)
					}
				}
				if cell.Status != KRAEX07CellComplete {
					pair.Complete = false
				}
				pair.Receipts = append(pair.Receipts, KRAEX07PairedID{
					ArmID:     armID,
					ReceiptID: cell.ReceiptID,
					Status:    cell.Status,
				})
				result.Cells = append(result.Cells, cell)
			}
			result.Pairs = append(result.Pairs, pair)
		}
	}

	if len(holdCodes) > 0 {
		result.Status = KRAEX07StatusHold
		result.Reason = "HOLD: " + KRAEX07kraex07JoinCodes(holdCodes)
		return result
	}
	result.Status = KRAEX07StatusComparable
	result.Reason = "COMPARABLE: " + KRAEX07ReasonAllComplete
	return result
}

// kraex07ExpectedCellCount is a small deterministic helper used by tests and
// callers to report the preregistered matrix size.
func KRAEX07kraex07ExpectedCellCount(manifest KRAEX07Manifest) (int64, error) {
	if len(manifest.Arms) == 0 || len(manifest.Seeds) == 0 || len(manifest.FixtureIDs) == 0 {
		return 0, fmt.Errorf("kraex07 manifest has an empty dimension")
	}
	return int64(len(manifest.Arms)) * int64(len(manifest.Seeds)) * int64(len(manifest.FixtureIDs)), nil
}
