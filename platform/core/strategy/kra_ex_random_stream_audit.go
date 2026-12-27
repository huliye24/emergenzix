package strategy

// KRA-EX02: paired-use audit of shared exogenous shock randomness and separate
// strategy-internal RNG namespaces.
//
// The primitive consumes caller-supplied frozen world stream receipts. It does
// not generate market paths, ingest data, consult a clock, or duplicate
// existing world_streams generation. It binds scenario/world/version/seed, the
// stream role, contiguous event ordinals and their fingerprints, and verifies
// that every comparable arm observed the exact same market shock stream while
// each arm's strategy-internal RNG has a separately preregistered namespace and
// digest. Negative audit outcomes are preserved in the result instead of
// dropping failing arms.
//
// All identifiers in this file are prefixed with KRAEX02 (or kraex02) to avoid
// collisions with existing package strategy primitives.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

// KRAEX02StreamRole distinguishes the shared market shock stream from each
// arm's internal strategy RNG stream.
type KRAEX02StreamRole string

// KRAEX02 stream roles.
const (
	KRAEX02RoleMarketShock      KRAEX02StreamRole = "MARKET_SHOCK"
	KRAEX02RoleStrategyInternal KRAEX02StreamRole = "STRATEGY_INTERNAL"
)

// KRAEX02Proof is the only accepted stream receipt proof kind. Any other value,
// including empty or "UNKNOWN", is rejected as an unknown proof.
type KRAEX02Proof string

// KRAEX02ProofFrozenReceipt marks a caller-supplied frozen SHA-256 receipt.
const KRAEX02ProofFrozenReceipt KRAEX02Proof = "FROZEN_RECEIPT_SHA256"

// KRAEX02Status is the typed outcome of a KRAEX02 audit.
type KRAEX02Status string

// KRAEX02 overall status values.
const (
	KRAEX02StatusPassed  KRAEX02Status = "PASSED"
	KRAEX02StatusFailed  KRAEX02Status = "FAILED"
	KRAEX02StatusInvalid KRAEX02Status = "INVALID"
)

// KRAEX02ArmStatus is the per-arm audit status, retained even on failure.
type KRAEX02ArmStatus string

// KRAEX02 per-arm status values.
const (
	KRAEX02ArmOK      KRAEX02ArmStatus = "OK"
	KRAEX02ArmFailed  KRAEX02ArmStatus = "FAILED"
	KRAEX02ArmInvalid KRAEX02ArmStatus = "INVALID"
)

// KRAEX02Limits carries explicit caller-supplied bounds. Every field must be
// finite and strictly positive; zero values are rejected rather than defaulted.
type KRAEX02Limits struct {
	MaxArms      int
	MaxEvents    int
	MaxDraws     int
	MaxWork      int64
	MaxStringLen int
}

// KRAEX02DefaultLimits returns explicit, bounded defaults.
func KRAEX02DefaultLimits() KRAEX02Limits {
	return KRAEX02Limits{
		MaxArms:      32,
		MaxEvents:    10000,
		MaxDraws:     10000,
		MaxWork:      1_000_000,
		MaxStringLen: 512,
	}
}

func KRAEX02kraex02LimitsOK(limits KRAEX02Limits) bool {
	return limits.MaxArms > 0 &&
		limits.MaxEvents > 0 &&
		limits.MaxDraws > 0 &&
		limits.MaxWork > 0 &&
		limits.MaxStringLen > 0
}

// KRAEX02Binding binds a stream receipt to a preregistered scenario, world,
// version and seed.
type KRAEX02Binding struct {
	ScenarioID string
	WorldID    string
	Version    string
	Seed       uint64
}

// KRAEX02EventReceipt is one exogenous market event: a contiguous zero-based
// ordinal and its frozen fingerprint.
type KRAEX02EventReceipt struct {
	Ordinal     int
	Fingerprint string
}

// KRAEX02Manifest is the preregistered shared world shock stream. Role must be
// MARKET_SHOCK and DeclaredDigest must match the digest recomputed from the
// binding and ordered events.
type KRAEX02Manifest struct {
	Binding        KRAEX02Binding
	Role           KRAEX02StreamRole
	Proof          KRAEX02Proof
	Events         []KRAEX02EventReceipt
	DeclaredDigest string
	Source         string
	AvailableAtUTC time.Time
}

// KRAEX02DrawReceipt is one strategy-internal draw ordinal/fingerprint.
type KRAEX02DrawReceipt struct {
	Ordinal     int
	Fingerprint string
}

// KRAEX02RNGReceipt is an arm's separately preregistered strategy-internal
// RNG namespace. It is never compared as a market stream, but its namespace
// must be unique across arms and its digest must be self-consistent.
type KRAEX02RNGReceipt struct {
	Namespace      string
	Role           KRAEX02StreamRole
	Seed           uint64
	Preregistered  bool
	Proof          KRAEX02Proof
	Draws          []KRAEX02DrawReceipt
	DeclaredDigest string
	Source         string
	AvailableAtUTC time.Time
}

// KRAEX02ArmReceipt is one comparable arm's observed market stream and its
// strategy-internal RNG receipt.
type KRAEX02ArmReceipt struct {
	ArmID                string
	Binding              KRAEX02Binding
	Events               []KRAEX02EventReceipt
	DeclaredMarketDigest string
	RNG                  KRAEX02RNGReceipt
	Source               string
	AvailableAtUTC       time.Time
}

// KRAEX02Request is the complete frozen audit input.
type KRAEX02Request struct {
	Manifest KRAEX02Manifest
	Arms     []KRAEX02ArmReceipt
}

// KRAEX02Reason is a deterministic typed reason code plus detail.
type KRAEX02Reason struct {
	Code   string
	Detail string
}

// KRAEX02ArmResult preserves one arm's audit outcome even when it failed.
type KRAEX02ArmResult struct {
	ArmID          string
	Status         KRAEX02ArmStatus
	MarketDigest   string
	StrategyDigest string
	Reasons        []KRAEX02Reason
}

// KRAEX02Result is the deterministic outcome of KRAEX02AuditStreams.
type KRAEX02Result struct {
	Status               KRAEX02Status
	Reasons              []KRAEX02Reason
	ManifestMarketDigest string
	Arms                 []KRAEX02ArmResult
}

// kraex02ValidString checks non-empty, bounded, trimmed printable strings.
func KRAEX02kraex02ValidString(s string, maxLen int) bool {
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

// kraex02ValidUTC reports whether ts is non-zero and explicitly UTC.
func KRAEX02kraex02ValidUTC(ts time.Time) bool {
	return !ts.IsZero() && ts.Location() == time.UTC
}

func KRAEX02kraex02ValidBinding(b KRAEX02Binding, maxLen int) bool {
	return KRAEX02kraex02ValidString(b.ScenarioID, maxLen) &&
		KRAEX02kraex02ValidString(b.WorldID, maxLen) &&
		KRAEX02kraex02ValidString(b.Version, maxLen)
}

func KRAEX02kraex02ValidProof(p KRAEX02Proof) bool {
	return p == KRAEX02ProofFrozenReceipt
}

// kraex02HashString writes a length-prefixed string into a hash.
func KRAEX02kraex02HashString(h interface{ Write([]byte) (int, error) }, s string) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(len(s)))
	_, _ = h.Write(buf[:])
	_, _ = h.Write([]byte(s))
}

// kraex02HashU64 writes a big-endian uint64 into a hash.
func KRAEX02kraex02HashU64(h interface{ Write([]byte) (int, error) }, v uint64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], v)
	_, _ = h.Write(buf[:])
}

// kraex02ValidateEventList enforces zero-based contiguous, unique, ordered
// event ordinals and valid fingerprints. It distinguishes duplicate, missing
// (gap or truncation) and reordered events.
func KRAEX02kraex02ValidateEventList(events []KRAEX02EventReceipt, maxEvents, maxLen int) (string, string) {
	if len(events) == 0 {
		return "MISSING_EVENT", "at least one event is required"
	}
	if len(events) > maxEvents {
		return "WORK_EXCEEDED", "event cap exceeded"
	}
	seen := make(map[int]struct{}, len(events))
	for i, ev := range events {
		if ev.Ordinal < 0 {
			return "EVENT_ORDINAL", fmt.Sprintf("event at position %d has negative ordinal", i)
		}
		if _, dup := seen[ev.Ordinal]; dup {
			return "DUPLICATE_EVENT", fmt.Sprintf("duplicate event ordinal %d", ev.Ordinal)
		}
		seen[ev.Ordinal] = struct{}{}
		if !KRAEX02kraex02ValidString(ev.Fingerprint, maxLen) {
			return "EVENT_FINGERPRINT", fmt.Sprintf("invalid fingerprint at event ordinal %d", ev.Ordinal)
		}
	}
	// A physically complete set of n ordinals must be exactly 0..n-1;
	// otherwise at least one ordinal is missing.
	for expected := 0; expected < len(events); expected++ {
		if _, ok := seen[expected]; !ok {
			return "MISSING_EVENT", fmt.Sprintf("missing event ordinal %d", expected)
		}
	}
	// With complete ordinals, any position mismatch is a reordering.
	for i, ev := range events {
		if ev.Ordinal != i {
			return "REORDERED_EVENT", fmt.Sprintf("event ordinal %d out of order at position %d", ev.Ordinal, i)
		}
	}
	return "", ""
}

// kraex02ValidateDrawList enforces the same contiguous/unique/ordered rules
// for strategy-internal draws.
func KRAEX02kraex02ValidateDrawList(draws []KRAEX02DrawReceipt, maxDraws, maxLen int) (string, string) {
	if len(draws) > maxDraws {
		return "WORK_EXCEEDED", "draw cap exceeded"
	}
	seen := make(map[int]struct{}, len(draws))
	for i, d := range draws {
		if d.Ordinal < 0 {
			return "DRAW_ORDINAL", fmt.Sprintf("draw at position %d has negative ordinal", i)
		}
		if _, dup := seen[d.Ordinal]; dup {
			return "DUPLICATE_DRAW", fmt.Sprintf("duplicate draw ordinal %d", d.Ordinal)
		}
		seen[d.Ordinal] = struct{}{}
		if !KRAEX02kraex02ValidString(d.Fingerprint, maxLen) {
			return "DRAW_FINGERPRINT", fmt.Sprintf("invalid fingerprint at draw ordinal %d", d.Ordinal)
		}
	}
	for expected := 0; expected < len(draws); expected++ {
		if _, ok := seen[expected]; !ok {
			return "MISSING_DRAW", fmt.Sprintf("missing draw ordinal %d", expected)
		}
	}
	for i, d := range draws {
		if d.Ordinal != i {
			return "REORDERED_DRAW", fmt.Sprintf("draw ordinal %d out of order at position %d", d.Ordinal, i)
		}
	}
	return "", ""
}

// kraex02MarketDigest computes the canonical SHA-256 binding of the scenario,
// world, version, seed and ordered exogenous event fingerprints. Order is
// significant, so reordered, missing or duplicated events change the digest.
func KRAEX02kraex02MarketDigest(b KRAEX02Binding, events []KRAEX02EventReceipt) string {
	h := sha256.New()
	_, _ = h.Write([]byte("KRAEX02MARKET_STREAM1"))
	KRAEX02kraex02HashString(h, b.ScenarioID)
	KRAEX02kraex02HashString(h, b.WorldID)
	KRAEX02kraex02HashString(h, b.Version)
	KRAEX02kraex02HashU64(h, b.Seed)
	KRAEX02kraex02HashU64(h, uint64(len(events)))
	for _, ev := range events {
		KRAEX02kraex02HashU64(h, uint64(ev.Ordinal))
		KRAEX02kraex02HashString(h, ev.Fingerprint)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// kraex02StrategyDigest computes the canonical SHA-256 binding of a
// strategy-internal RNG namespace, seed and ordered draws. It is independent
// of the market shock stream digest.
func KRAEX02kraex02StrategyDigest(namespace string, seed uint64, draws []KRAEX02DrawReceipt) string {
	h := sha256.New()
	_, _ = h.Write([]byte("KRAEX02STRATEGY_STREAM1"))
	KRAEX02kraex02HashString(h, namespace)
	KRAEX02kraex02HashU64(h, seed)
	KRAEX02kraex02HashU64(h, uint64(len(draws)))
	for _, d := range draws {
		KRAEX02kraex02HashU64(h, uint64(d.Ordinal))
		KRAEX02kraex02HashString(h, d.Fingerprint)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// kraex02DedupeReasons removes exact duplicate reasons while preserving the
// deterministic insertion order.
func KRAEX02kraex02DedupeReasons(reasons []KRAEX02Reason) []KRAEX02Reason {
	if len(reasons) == 0 {
		return nil
	}
	seen := make(map[KRAEX02Reason]struct{}, len(reasons))
	out := make([]KRAEX02Reason, 0, len(reasons))
	for _, reason := range reasons {
		if _, ok := seen[reason]; ok {
			continue
		}
		seen[reason] = struct{}{}
		out = append(out, reason)
	}
	return out
}

// KRAEX02AuditStreams audits a frozen request. It returns INVALID for
// malformed/unknown-proof/over-cap input, FAILED when at least one comparable
// arm violates the shared-market or separate-RNG contract, and PASSED only
// when every arm passes. Per-arm results are retained for both PASSED and
// FAILED outcomes so negative evidence is never dropped.
func KRAEX02AuditStreams(req KRAEX02Request, limits KRAEX02Limits) KRAEX02Result {
	invalid := func(code, detail string) KRAEX02Result {
		return KRAEX02Result{
			Status:  KRAEX02StatusInvalid,
			Reasons: []KRAEX02Reason{{Code: code, Detail: detail}},
		}
	}
	if !KRAEX02kraex02LimitsOK(limits) {
		return invalid("LIMITS", "limits must be explicit, finite and positive")
	}

	m := req.Manifest
	if !KRAEX02kraex02ValidBinding(m.Binding, limits.MaxStringLen) {
		return invalid("MALFORMED_MANIFEST", "binding requires non-empty scenario/world/version")
	}
	if m.Role != KRAEX02RoleMarketShock {
		return invalid("ROLE_CONFLICT", "manifest stream role must be MARKET_SHOCK")
	}
	if !KRAEX02kraex02ValidProof(m.Proof) {
		return invalid("UNKNOWN_PROOF", "manifest proof is not a recognized frozen receipt proof")
	}
	if !KRAEX02kraex02ValidString(m.Source, limits.MaxStringLen) || !KRAEX02kraex02ValidUTC(m.AvailableAtUTC) {
		return invalid("MALFORMED_MANIFEST", "manifest requires source and explicit UTC availability")
	}
	if len(m.Events) == 0 {
		return invalid("MISSING_EVENT", "manifest must contain at least one exogenous event")
	}
	if len(m.Events) > limits.MaxEvents {
		return invalid("WORK_EXCEEDED", "manifest event cap exceeded")
	}
	if code, detail := KRAEX02kraex02ValidateEventList(m.Events, limits.MaxEvents, limits.MaxStringLen); code != "" {
		return invalid(code, "manifest: "+detail)
	}
	manifestDigest := KRAEX02kraex02MarketDigest(m.Binding, m.Events)
	if !KRAEX02kraex02ValidString(m.DeclaredDigest, limits.MaxStringLen) || m.DeclaredDigest != manifestDigest {
		return invalid("STREAM_DIGEST_MISMATCH", "manifest declared digest does not match recomputed market stream digest")
	}

	if len(req.Arms) < 2 || len(req.Arms) > limits.MaxArms {
		return invalid("ARM_COUNT", "audit requires at least two comparable arms within the arm cap")
	}
	// Check total work (manifest events + arm events + strategy draws) before
	// doing any per-arm hashing.
	totalWork := int64(len(m.Events))
	for _, arm := range req.Arms {
		if len(arm.Events) > limits.MaxEvents {
			return invalid("WORK_EXCEEDED", "arm event cap exceeded")
		}
		if len(arm.RNG.Draws) > limits.MaxDraws {
			return invalid("WORK_EXCEEDED", "arm strategy draw cap exceeded")
		}
		add := int64(len(arm.Events)) + int64(len(arm.RNG.Draws))
		if totalWork > limits.MaxWork-add {
			return invalid("WORK_EXCEEDED", "total work cap exceeded")
		}
		totalWork += add
	}

	// Sort arms by ID so processing/output is deterministic and independent of
	// input order.
	sorted := append([]KRAEX02ArmReceipt(nil), req.Arms...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ArmID < sorted[j].ArmID })
	seenArmIDs := make(map[string]struct{}, len(sorted))
	for _, arm := range sorted {
		if !KRAEX02kraex02ValidString(arm.ArmID, limits.MaxStringLen) {
			return invalid("MALFORMED_ARM", "arm ID must be non-empty")
		}
		if _, dup := seenArmIDs[arm.ArmID]; dup {
			return invalid("ARM_ID", "duplicate arm ID: "+arm.ArmID)
		}
		seenArmIDs[arm.ArmID] = struct{}{}
	}

	type armState struct {
		arm            KRAEX02ArmReceipt
		status         KRAEX02ArmStatus
		marketDigest   string
		strategyDigest string
		reasons        []KRAEX02Reason
	}
	states := make([]armState, len(sorted))
	namespaceOwners := make(map[string][]int)

	// Phase 1: structural validation, digest recomputation, internal-stream
	// audits. Malformed input and unknown proofs are INVALID.
	for i, arm := range sorted {
		if !KRAEX02kraex02ValidString(arm.Source, limits.MaxStringLen) || !KRAEX02kraex02ValidUTC(arm.AvailableAtUTC) {
			return invalid("MALFORMED_ARM", "arm "+arm.ArmID+" requires source and explicit UTC availability")
		}
		if !KRAEX02kraex02ValidBinding(arm.Binding, limits.MaxStringLen) {
			return invalid("MALFORMED_ARM", "arm "+arm.ArmID+" binding is malformed")
		}
		if !KRAEX02kraex02ValidString(arm.DeclaredMarketDigest, limits.MaxStringLen) {
			return invalid("MALFORMED_ARM", "arm "+arm.ArmID+" declared market digest is malformed")
		}
		rng := arm.RNG
		if !KRAEX02kraex02ValidString(rng.Namespace, limits.MaxStringLen) ||
			!KRAEX02kraex02ValidString(rng.Source, limits.MaxStringLen) ||
			!KRAEX02kraex02ValidUTC(rng.AvailableAtUTC) {
			return invalid("MALFORMED_ARM", "arm "+arm.ArmID+" strategy RNG receipt is malformed")
		}
		if !KRAEX02kraex02ValidProof(rng.Proof) {
			return invalid("UNKNOWN_PROOF", "arm "+arm.ArmID+" strategy RNG proof is not a recognized frozen receipt proof")
		}

		st := armState{
			arm:            arm,
			status:         KRAEX02ArmOK,
			marketDigest:   KRAEX02kraex02MarketDigest(arm.Binding, arm.Events),
			strategyDigest: KRAEX02kraex02StrategyDigest(rng.Namespace, rng.Seed, rng.Draws),
		}
		fail := func(code, detail string) {
			st.status = KRAEX02ArmFailed
			st.reasons = append(st.reasons, KRAEX02Reason{Code: code, Detail: detail})
		}
		if code, detail := KRAEX02kraex02ValidateEventList(arm.Events, limits.MaxEvents, limits.MaxStringLen); code != "" {
			fail(code, "arm "+arm.ArmID+": "+detail)
		}
		if rng.Role != KRAEX02RoleStrategyInternal {
			fail("ROLE_CONFLICT", "arm "+arm.ArmID+": strategy RNG role must be STRATEGY_INTERNAL")
		}
		if !rng.Preregistered {
			fail("RNG_NOT_PREREGISTERED", "arm "+arm.ArmID+": strategy RNG namespace must be preregistered")
		}
		if code, detail := KRAEX02kraex02ValidateDrawList(rng.Draws, limits.MaxDraws, limits.MaxStringLen); code != "" {
			fail(code, "arm "+arm.ArmID+": "+detail)
		}
		if !KRAEX02kraex02ValidString(rng.DeclaredDigest, limits.MaxStringLen) || rng.DeclaredDigest != st.strategyDigest {
			fail("RNG_DIGEST_MISMATCH", "arm "+arm.ArmID+": declared strategy RNG digest does not match recomputed digest")
		}
		states[i] = st
		namespaceOwners[rng.Namespace] = append(namespaceOwners[rng.Namespace], i)
	}

	// Phase 2: namespace collisions mean cross-arm strategy RNG consumption
	// contamination; both/all colliding arms fail.
	for namespace, owners := range namespaceOwners {
		if len(owners) < 2 {
			continue
		}
		for _, idx := range owners {
			states[idx].status = KRAEX02ArmFailed
			states[idx].reasons = append(states[idx].reasons, KRAEX02Reason{
				Code:   "NAMESPACE_COLLISION",
				Detail: "strategy RNG namespace shared across arms: " + namespace,
			})
		}
	}

	// Phase 3: every arm must bind to the manifest world/seed and observe the
	// exact same ordered market shock events and market stream digest.
	for i := range states {
		st := &states[i]
		arm := st.arm
		fail := func(code, detail string) {
			st.status = KRAEX02ArmFailed
			st.reasons = append(st.reasons, KRAEX02Reason{Code: code, Detail: "arm " + arm.ArmID + ": " + detail})
		}
		if arm.Binding.ScenarioID != m.Binding.ScenarioID {
			fail("BINDING_MISMATCH", "scenario ID differs from manifest")
		}
		if arm.Binding.Version != m.Binding.Version {
			fail("BINDING_MISMATCH", "world version differs from manifest")
		}
		if arm.Binding.Seed != m.Binding.Seed {
			fail("BINDING_MISMATCH", "world seed differs from manifest")
		}
		if arm.Binding.WorldID != m.Binding.WorldID {
			fail("WRONG_WORLD", "world ID differs from manifest")
		}
		if len(arm.Events) < len(m.Events) {
			fail("MISSING_EVENT", "arm observed fewer market events than manifest")
		} else if len(arm.Events) > len(m.Events) {
			fail("EXTRA_EVENT", "arm observed more market events than manifest")
		}
		shared := len(arm.Events)
		if len(m.Events) < shared {
			shared = len(m.Events)
		}
		for j := 0; j < shared; j++ {
			if arm.Events[j].Ordinal != m.Events[j].Ordinal {
				if arm.Events[j].Ordinal > m.Events[j].Ordinal {
					fail("MISSING_EVENT", fmt.Sprintf("event ordinal mismatch at position %d", j))
				} else {
					fail("REORDERED_EVENT", fmt.Sprintf("event ordinal out of order at position %d", j))
				}
				continue
			}
			if arm.Events[j].Fingerprint != m.Events[j].Fingerprint {
				fail("MISMATCHED_MARKET_STREAM", fmt.Sprintf("event fingerprint differs at ordinal %d", arm.Events[j].Ordinal))
			}
		}
		if arm.DeclaredMarketDigest != st.marketDigest {
			fail("STREAM_DIGEST_MISMATCH", "declared market digest does not match arm's observed market events")
		}
		if st.marketDigest != manifestDigest {
			fail("MISMATCHED_MARKET_STREAM", "arm market stream digest differs from manifest market stream digest")
		}
	}

	result := KRAEX02Result{ManifestMarketDigest: manifestDigest}
	result.Arms = make([]KRAEX02ArmResult, len(states))
	failedCount := 0
	for i, st := range states {
		result.Arms[i] = KRAEX02ArmResult{
			ArmID:          st.arm.ArmID,
			Status:         st.status,
			MarketDigest:   st.marketDigest,
			StrategyDigest: st.strategyDigest,
			Reasons:        KRAEX02kraex02DedupeReasons(st.reasons),
		}
		if st.status != KRAEX02ArmOK {
			failedCount++
		}
	}
	if failedCount > 0 {
		result.Status = KRAEX02StatusFailed
		result.Reasons = []KRAEX02Reason{{
			Code:   "AUDIT_FAILED",
			Detail: fmt.Sprintf("%d of %d arms failed the shared-shock/separate-RNG audit", failedCount, len(states)),
		}}
		return result
	}
	result.Status = KRAEX02StatusPassed
	result.Reasons = []KRAEX02Reason{{
		Code:   "AUDIT_PASSED",
		Detail: fmt.Sprintf("%d arms share the market shock stream with separate preregistered strategy RNG namespaces", len(states)),
	}}
	return result
}
