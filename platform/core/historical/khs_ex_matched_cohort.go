package historical

// KHS-EX08: exact shared evaluation cohort builder.
//
// Given caller-supplied frozen asset x timestamp receipts from several
// experiment arms, this primitive computes the preregistered intersection of
// keys that have feature, label and cost availability in every arm before the
// common availability cutoff. It does not perform a raw data coverage census,
// ingest data, generate worlds, choose windows by performance or consume any
// strategy score; failures are never discarded after observing scores.
//
// All identifiers in this file are prefixed with KHSEX08 (or khse08) to avoid
// collisions with existing package historical primitives. The implementation
// uses only the Go 1.22 standard library and explicit UTC timestamps.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"sort"
	"strconv"
	"time"
)

// KHSEX08Status is the typed outcome of a KHSEX08 call.
type KHSEX08Status string

// KHSEX08 status values. EMPTY is a successfully computed empty intersection,
// distinct from INVALID input.
const (
	KHSEX08StatusOK      KHSEX08Status = "OK"
	KHSEX08StatusEmpty   KHSEX08Status = "EMPTY"
	KHSEX08StatusInvalid KHSEX08Status = "INVALID"
)

// KHSEX08ReasonCode explains why an expected key is not part of a cohort.
type KHSEX08ReasonCode string

// KHSEX08 per-key reason codes. UNKNOWN means the arm supplied no receipt for
// an expected key; it is never silently counted as an exclusion or as zero.
const (
	KHSEX08ReasonUnknown                 KHSEX08ReasonCode = "UNKNOWN"
	KHSEX08ReasonFeatureUnavailable      KHSEX08ReasonCode = "FEATURE_UNAVAILABLE"
	KHSEX08ReasonLabelUnavailable        KHSEX08ReasonCode = "LABEL_UNAVAILABLE"
	KHSEX08ReasonCostUnavailable         KHSEX08ReasonCode = "COST_UNAVAILABLE"
	KHSEX08ReasonAvailabilityAfterCutoff KHSEX08ReasonCode = "AVAILABILITY_AFTER_CUTOFF"
)

// KHSEX08Limits carries explicit caller-supplied bounds. All fields must be
// strictly positive; zero values are rejected instead of defaulted.
type KHSEX08Limits struct {
	MaxArms               int
	MaxUniverse           int
	MaxGridTimestamps     int
	MaxObservationsPerArm int
	MaxWork               int64
}

// KHSEX08DefaultLimits returns explicit, bounded defaults.
func KHSEX08DefaultLimits() KHSEX08Limits {
	return KHSEX08Limits{
		MaxArms:               32,
		MaxUniverse:           256,
		MaxGridTimestamps:     10000,
		MaxObservationsPerArm: 100000,
		MaxWork:               1_000_000,
	}
}

func KHSEX08khse08LimitsOK(limits KHSEX08Limits) bool {
	return limits.MaxArms > 0 &&
		limits.MaxUniverse > 0 &&
		limits.MaxGridTimestamps > 0 &&
		limits.MaxObservationsPerArm > 0 &&
		limits.MaxWork > 0
}

// KHSEX08Schema is the preregistered schema that every arm must share exactly:
// schema/feature/label/cost identifiers, common universe, common timestamp
// grid, common evaluation window and a common availability cutoff. Universe
// and grid are treated as sets and canonically sorted before hashing/comparison.
type KHSEX08Schema struct {
	SchemaVersion         string
	FeatureSetID          string
	LabelHorizon          string
	CostModelID           string
	Universe              []string
	GridTimestampsUTC     []time.Time
	WindowStartUTC        time.Time
	WindowEndUTC          time.Time
	AvailabilityCutoffUTC time.Time
}

// KHSEX08Observation is one frozen arm receipt for an asset x timestamp key.
// AvailableAtUTC is the evidence availability timestamp; it must be explicit
// UTC and may not be after the shared availability cutoff for the key to count.
type KHSEX08Observation struct {
	Asset            string
	TimestampUTC     time.Time
	FeatureAvailable bool
	LabelAvailable   bool
	CostAvailable    bool
	Source           string
	AvailableAtUTC   time.Time
}

// KHSEX08ArmReceipt is the caller-supplied, frozen evidence of one arm.
type KHSEX08ArmReceipt struct {
	ArmID          string
	Schema         KHSEX08Schema
	Observations   []KHSEX08Observation
	Source         string
	AvailableAtUTC time.Time
}

// KHSEX08Key identifies one shared asset x UTC timestamp evaluation key.
// TimestampUnixNano is the exact UTC instant in nanoseconds since the epoch.
type KHSEX08Key struct {
	Asset             string
	TimestampUnixNano int64
}

// KHSEX08ReasonCount pairs a reason code with its count.
type KHSEX08ReasonCount struct {
	Reason KHSEX08ReasonCode
	Count  int
}

// KHSEX08ArmCounts retains per-arm expected/observed/excluded/missing counts.
// InCohort is the number of shared intersection keys this arm supports and
// DroppedFromCohort is Eligible-InCohort (keys lost because another arm could
// not support them). Missing equals Unknown: expected keys absent from the
// receipt, never fabrications.
type KHSEX08ArmCounts struct {
	ArmID             string
	Expected          int
	Supplied          int
	Eligible          int
	Excluded          int
	Missing           int
	Unknown           int
	InCohort          int
	DroppedFromCohort int
	ExcludedReasons   []KHSEX08ReasonCount
}

// KHSEX08Result is the deterministic outcome of KHSEX08BuildCohort.
type KHSEX08Result struct {
	Status       KHSEX08Status
	Reason       string
	SchemaSHA256 string
	CohortSHA256 string
	CohortSize   int
	Cohort       []KHSEX08Key
	Arms         []KHSEX08ArmCounts
}

// khse08HashString writes a length-prefixed string into a hash.
func KHSEX08khse08HashString(h interface{ Write([]byte) (int, error) }, s string) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(len(s)))
	_, _ = h.Write(buf[:])
	_, _ = h.Write([]byte(s))
}

// khse08HashU64 writes a big-endian uint64 into a hash.
func KHSEX08khse08HashU64(h interface{ Write([]byte) (int, error) }, v uint64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], v)
	_, _ = h.Write(buf[:])
}

// khse08ValidUTC reports whether ts is non-zero, explicitly UTC and within a
// range whose UnixNano representation is well-defined.
func KHSEX08khse08ValidUTC(ts time.Time) bool {
	if ts.IsZero() || ts.Location() != time.UTC {
		return false
	}
	return ts.Year() >= 1970 && ts.Year() <= 2200
}

// khse08NormalizeSchema validates a schema and returns a canonical copy with
// universe and grid sorted. Duplicate universe assets or duplicate grid
// timestamps are rejected.
func KHSEX08khse08NormalizeSchema(s KHSEX08Schema, limits KHSEX08Limits) (KHSEX08Schema, KHSEX08Status, string) {
	if !KHSEX08khse08LimitsOK(limits) {
		return KHSEX08Schema{}, KHSEX08StatusInvalid, "limits must be explicit and positive"
	}
	if s.SchemaVersion == "" || s.FeatureSetID == "" || s.LabelHorizon == "" || s.CostModelID == "" {
		return KHSEX08Schema{}, KHSEX08StatusInvalid, "schema identifiers must be non-empty"
	}
	if !KHSEX08khse08ValidUTC(s.WindowStartUTC) || !KHSEX08khse08ValidUTC(s.WindowEndUTC) {
		return KHSEX08Schema{}, KHSEX08StatusInvalid, "window bounds must be explicit UTC"
	}
	if !s.WindowStartUTC.Before(s.WindowEndUTC) {
		return KHSEX08Schema{}, KHSEX08StatusInvalid, "window start must precede window end"
	}
	if !KHSEX08khse08ValidUTC(s.AvailabilityCutoffUTC) {
		return KHSEX08Schema{}, KHSEX08StatusInvalid, "availability cutoff must be explicit UTC"
	}
	if len(s.Universe) < 1 || len(s.Universe) > limits.MaxUniverse {
		return KHSEX08Schema{}, KHSEX08StatusInvalid, "universe size must be within explicit caps"
	}
	if len(s.GridTimestampsUTC) < 1 || len(s.GridTimestampsUTC) > limits.MaxGridTimestamps {
		return KHSEX08Schema{}, KHSEX08StatusInvalid, "grid size must be within explicit caps"
	}

	universe := append([]string(nil), s.Universe...)
	seenAssets := make(map[string]struct{}, len(universe))
	for _, asset := range universe {
		if asset == "" {
			return KHSEX08Schema{}, KHSEX08StatusInvalid, "universe asset must be non-empty"
		}
		if _, dup := seenAssets[asset]; dup {
			return KHSEX08Schema{}, KHSEX08StatusInvalid, "duplicate universe asset"
		}
		seenAssets[asset] = struct{}{}
	}
	sort.Strings(universe)

	grid := append([]time.Time(nil), s.GridTimestampsUTC...)
	seenGrid := make(map[int64]struct{}, len(grid))
	for _, ts := range grid {
		if !KHSEX08khse08ValidUTC(ts) {
			return KHSEX08Schema{}, KHSEX08StatusInvalid, "grid timestamp must be explicit UTC within supported range"
		}
		if ts.Before(s.WindowStartUTC) || ts.After(s.WindowEndUTC) {
			return KHSEX08Schema{}, KHSEX08StatusInvalid, "grid timestamp outside preregistered window"
		}
		nano := ts.UTC().UnixNano()
		if _, dup := seenGrid[nano]; dup {
			return KHSEX08Schema{}, KHSEX08StatusInvalid, "duplicate grid timestamp"
		}
		seenGrid[nano] = struct{}{}
	}
	sort.Slice(grid, func(i, j int) bool { return grid[i].UTC().UnixNano() < grid[j].UTC().UnixNano() })

	return KHSEX08Schema{
		SchemaVersion:         s.SchemaVersion,
		FeatureSetID:          s.FeatureSetID,
		LabelHorizon:          s.LabelHorizon,
		CostModelID:           s.CostModelID,
		Universe:              universe,
		GridTimestampsUTC:     grid,
		WindowStartUTC:        s.WindowStartUTC.UTC(),
		WindowEndUTC:          s.WindowEndUTC.UTC(),
		AvailabilityCutoffUTC: s.AvailabilityCutoffUTC.UTC(),
	}, KHSEX08StatusOK, ""
}

// khse08SchemaDigest returns the lowercase hex SHA-256 of the canonical
// normalized schema.
func KHSEX08khse08SchemaDigest(s KHSEX08Schema) string {
	h := sha256.New()
	_, _ = h.Write([]byte("KHSEX08SCHEMA1"))
	KHSEX08khse08HashString(h, s.SchemaVersion)
	KHSEX08khse08HashString(h, s.FeatureSetID)
	KHSEX08khse08HashString(h, s.LabelHorizon)
	KHSEX08khse08HashString(h, s.CostModelID)
	KHSEX08khse08HashString(h, s.WindowStartUTC.UTC().Format(time.RFC3339Nano))
	KHSEX08khse08HashString(h, s.WindowEndUTC.UTC().Format(time.RFC3339Nano))
	KHSEX08khse08HashString(h, s.AvailabilityCutoffUTC.UTC().Format(time.RFC3339Nano))
	KHSEX08khse08HashU64(h, uint64(len(s.Universe)))
	for _, asset := range s.Universe {
		KHSEX08khse08HashString(h, asset)
	}
	KHSEX08khse08HashU64(h, uint64(len(s.GridTimestampsUTC)))
	for _, ts := range s.GridTimestampsUTC {
		KHSEX08khse08HashString(h, ts.UTC().Format(time.RFC3339Nano))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// khse08SortKeys returns a sorted copy of keys (asset, then UTC instant) and
// the maximum absolute value of their timestamps.
func KHSEX08khse08SortKeys(keys []KHSEX08Key) []KHSEX08Key {
	out := append([]KHSEX08Key(nil), keys...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Asset != out[j].Asset {
			return out[i].Asset < out[j].Asset
		}
		return out[i].TimestampUnixNano < out[j].TimestampUnixNano
	})
	return out
}

// KHSEX08CohortSHA256 computes the canonical SHA-256 of the normalized schema
// and the sorted cohort keys. Callers can use it to check exact replay.
func KHSEX08CohortSHA256(schema KHSEX08Schema, cohort []KHSEX08Key) string {
	normalized, status, _ := KHSEX08khse08NormalizeSchema(schema, KHSEX08DefaultLimits())
	if status != KHSEX08StatusOK {
		// An invalid schema yields a deterministic but unusable marker digest;
		// callers must treat the enclosing result as INVALID.
		return ""
	}
	keys := KHSEX08khse08SortKeys(cohort)
	h := sha256.New()
	_, _ = h.Write([]byte("KHSEX08COHORT1"))
	KHSEX08khse08HashString(h, KHSEX08khse08SchemaDigest(normalized))
	KHSEX08khse08HashU64(h, uint64(len(keys)))
	for _, key := range keys {
		KHSEX08khse08HashString(h, key.Asset)
		KHSEX08khse08HashU64(h, uint64(key.TimestampUnixNano))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// khse08ExcludedReasons converts a reason->count map into a deterministic,
// sorted slice and always includes UNKNOWN (missing keys) with its count.
func KHSEX08khse08ExcludedReasons(reasons map[KHSEX08ReasonCode]int, missing int) []KHSEX08ReasonCount {
	reasons[KHSEX08ReasonUnknown] = missing
	codes := make([]string, 0, len(reasons))
	for code := range reasons {
		codes = append(codes, string(code))
	}
	sort.Strings(codes)
	out := make([]KHSEX08ReasonCount, 0, len(codes))
	for _, code := range codes {
		out = append(out, KHSEX08ReasonCount{
			Reason: KHSEX08ReasonCode(code),
			Count:  reasons[KHSEX08ReasonCode(code)],
		})
	}
	return out
}

// KHSEX08BuildCohort computes the exact preregistered intersection of eligible
// keys across all supplied arms. It returns INVALID on malformed or
// conflicting evidence, EMPTY when the computed intersection has no keys, and
// OK otherwise. Every arm's counts are retained in all non-INVALID results.
func KHSEX08BuildCohort(arms []KHSEX08ArmReceipt, limits KHSEX08Limits) KHSEX08Result {
	invalid := func(reason string) KHSEX08Result {
		return KHSEX08Result{Status: KHSEX08StatusInvalid, Reason: reason}
	}
	if !KHSEX08khse08LimitsOK(limits) {
		return invalid("limits must be explicit and positive")
	}
	if len(arms) < 2 {
		return invalid("at least two arms are required for a shared cohort")
	}
	if len(arms) > limits.MaxArms {
		return invalid("arm cap exceeded")
	}

	// Sort arms by ID so processing and output are independent of input order.
	sorted := append([]KHSEX08ArmReceipt(nil), arms...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ArmID < sorted[j].ArmID })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].ArmID == sorted[i-1].ArmID {
			return invalid("duplicate arm ID")
		}
	}

	// Validate each arm and require one exact shared schema.
	var referenceSchema KHSEX08Schema
	referenceDigest := ""
	normalized := make([]KHSEX08Schema, len(sorted))
	digests := make([]string, len(sorted))
	for i, arm := range sorted {
		if arm.ArmID == "" {
			return invalid("arm ID must be non-empty")
		}
		if arm.Source == "" {
			return invalid("arm source must be non-empty")
		}
		if !KHSEX08khse08ValidUTC(arm.AvailableAtUTC) {
			return invalid("arm availability timestamp must be explicit UTC")
		}
		schema, status, reason := KHSEX08khse08NormalizeSchema(arm.Schema, limits)
		if status != KHSEX08StatusOK {
			return invalid("arm " + arm.ArmID + " schema invalid: " + reason)
		}
		digest := KHSEX08khse08SchemaDigest(schema)
		if i == 0 {
			referenceSchema = schema
			referenceDigest = digest
		} else if digest != referenceDigest {
			return invalid("schema mismatch: arm " + arm.ArmID + " does not match shared preregistered schema")
		}
		if len(arm.Observations) > limits.MaxObservationsPerArm {
			return invalid("observation cap exceeded for arm " + arm.ArmID)
		}
		normalized[i] = schema
		digests[i] = digest
	}

	expected := len(referenceSchema.Universe) * len(referenceSchema.GridTimestampsUTC)
	if expected < 1 {
		return invalid("expected key count must be positive")
	}
	// Total work = arms * expected keys, guarded against int64 overflow.
	if int64(len(sorted)) > limits.MaxWork/int64(expected) {
		return invalid("work cap exceeded for arms*expected keys")
	}

	universeSet := make(map[string]struct{}, len(referenceSchema.Universe))
	for _, asset := range referenceSchema.Universe {
		universeSet[asset] = struct{}{}
	}
	gridSet := make(map[int64]struct{}, len(referenceSchema.GridTimestampsUTC))
	for _, ts := range referenceSchema.GridTimestampsUTC {
		gridSet[ts.UTC().UnixNano()] = struct{}{}
	}
	cutoff := referenceSchema.AvailabilityCutoffUTC

	eligibleMaps := make([]map[KHSEX08Key]struct{}, len(sorted))
	counts := make([]KHSEX08ArmCounts, len(sorted))
	for i, arm := range sorted {
		eligible := make(map[KHSEX08Key]struct{}, len(arm.Observations))
		reasons := make(map[KHSEX08ReasonCode]int)
		seen := make(map[KHSEX08Key]struct{}, len(arm.Observations))
		excluded := 0
		for _, obs := range arm.Observations {
			if obs.Asset == "" {
				return invalid("observation asset must be non-empty")
			}
			if _, ok := universeSet[obs.Asset]; !ok {
				return invalid("observation asset outside preregistered universe")
			}
			if !KHSEX08khse08ValidUTC(obs.TimestampUTC) {
				return invalid("observation timestamp must be explicit UTC within supported range")
			}
			key := KHSEX08Key{Asset: obs.Asset, TimestampUnixNano: obs.TimestampUTC.UTC().UnixNano()}
			if _, ok := gridSet[key.TimestampUnixNano]; !ok {
				return invalid("observation timestamp outside preregistered grid")
			}
			if obs.Source == "" {
				return invalid("observation source must be non-empty")
			}
			if !KHSEX08khse08ValidUTC(obs.AvailableAtUTC) {
				return invalid("observation availability timestamp must be explicit UTC")
			}
			if _, dup := seen[key]; dup {
				return invalid("duplicate observation for arm " + arm.ArmID)
			}
			seen[key] = struct{}{}

			// Deterministic primary exclusion reason: feature, label, cost,
			// then evidence-availability cutoff.
			var reason KHSEX08ReasonCode
			switch {
			case !obs.FeatureAvailable:
				reason = KHSEX08ReasonFeatureUnavailable
			case !obs.LabelAvailable:
				reason = KHSEX08ReasonLabelUnavailable
			case !obs.CostAvailable:
				reason = KHSEX08ReasonCostUnavailable
			case obs.AvailableAtUTC.After(cutoff):
				reason = KHSEX08ReasonAvailabilityAfterCutoff
			}
			if reason != "" {
				excluded++
				reasons[reason]++
				continue
			}
			eligible[key] = struct{}{}
		}

		missing := expected - len(arm.Observations)
		if missing < 0 {
			return invalid("observation count exceeds preregistered expected keys for arm " + arm.ArmID)
		}
		eligibleMaps[i] = eligible
		counts[i] = KHSEX08ArmCounts{
			ArmID:           arm.ArmID,
			Expected:        expected,
			Supplied:        len(arm.Observations),
			Eligible:        len(eligible),
			Excluded:        excluded,
			Missing:         missing,
			Unknown:         missing,
			ExcludedReasons: KHSEX08khse08ExcludedReasons(reasons, missing),
		}
		_ = digests[i]
	}

	// Preregistered intersection across all arms.
	cohortMap := make(map[KHSEX08Key]struct{}, len(eligibleMaps[0]))
	for key := range eligibleMaps[0] {
		cohortMap[key] = struct{}{}
	}
	for i := 1; i < len(eligibleMaps); i++ {
		for key := range cohortMap {
			if _, ok := eligibleMaps[i][key]; !ok {
				delete(cohortMap, key)
			}
		}
	}
	cohort := make([]KHSEX08Key, 0, len(cohortMap))
	for key := range cohortMap {
		cohort = append(cohort, key)
	}
	cohort = KHSEX08khse08SortKeys(cohort)

	for i := range counts {
		counts[i].InCohort = len(cohort)
		counts[i].DroppedFromCohort = counts[i].Eligible - len(cohort)
		if counts[i].DroppedFromCohort < 0 {
			return invalid("internal cohort accounting inconsistency")
		}
	}

	result := KHSEX08Result{
		SchemaSHA256: referenceDigest,
		CohortSHA256: KHSEX08CohortSHA256(referenceSchema, cohort),
		CohortSize:   len(cohort),
		Cohort:       cohort,
		Arms:         counts,
	}
	if len(cohort) == 0 {
		result.Status = KHSEX08StatusEmpty
		result.Reason = "empty preregistered intersection; no comparable evaluation keys"
		return result
	}
	result.Status = KHSEX08StatusOK
	result.Reason = "preregistered intersection computed"
	return result
}

// khse08CountLabel is a deterministic helper for error/reason formatting in
// tests and callers; it avoids locale-dependent formatting.
func KHSEX08khse08CountLabel(count int) string {
	return strconv.Itoa(count)
}
