package strategy

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

// KRAEX02 focused tests for the shared-shock / separate-strategy-RNG audit.
// All fixtures are synthetic, frozen and caller-supplied; no clock, network or
// filesystem access is used.

func KRAEX02kraex02TestLimits() KRAEX02Limits {
	return KRAEX02Limits{
		MaxArms:      8,
		MaxEvents:    16,
		MaxDraws:     16,
		MaxWork:      1000,
		MaxStringLen: 256,
	}
}

func KRAEX02kraex02TestTime() time.Time {
	return time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
}

func KRAEX02kraex02TestBinding(seed uint64) KRAEX02Binding {
	return KRAEX02Binding{ScenarioID: "scenario-1", WorldID: "world-A", Version: "v1", Seed: seed}
}

func KRAEX02kraex02TestEvents(n int) []KRAEX02EventReceipt {
	events := make([]KRAEX02EventReceipt, n)
	for i := 0; i < n; i++ {
		events[i] = KRAEX02EventReceipt{
			Ordinal:     i,
			Fingerprint: fmt.Sprintf("event-%02d-fingerprint", i),
		}
	}
	return events
}

func KRAEX02kraex02TestManifest(binding KRAEX02Binding, events []KRAEX02EventReceipt) KRAEX02Manifest {
	return KRAEX02Manifest{
		Binding:        binding,
		Role:           KRAEX02RoleMarketShock,
		Proof:          KRAEX02ProofFrozenReceipt,
		Events:         events,
		DeclaredDigest: KRAEX02kraex02MarketDigest(binding, events),
		Source:         "synthetic-kraex02-manifest",
		AvailableAtUTC: KRAEX02kraex02TestTime(),
	}
}

func KRAEX02kraex02TestDraws(salt string, n int) []KRAEX02DrawReceipt {
	draws := make([]KRAEX02DrawReceipt, n)
	for i := 0; i < n; i++ {
		draws[i] = KRAEX02DrawReceipt{
			Ordinal:     i,
			Fingerprint: fmt.Sprintf("%s-draw-%02d", salt, i),
		}
	}
	return draws
}

func KRAEX02kraex02TestRNG(namespace string, seed uint64, draws []KRAEX02DrawReceipt) KRAEX02RNGReceipt {
	return KRAEX02RNGReceipt{
		Namespace:      namespace,
		Role:           KRAEX02RoleStrategyInternal,
		Seed:           seed,
		Preregistered:  true,
		Proof:          KRAEX02ProofFrozenReceipt,
		Draws:          draws,
		DeclaredDigest: KRAEX02kraex02StrategyDigest(namespace, seed, draws),
		Source:         "synthetic-kraex02-rng",
		AvailableAtUTC: KRAEX02kraex02TestTime(),
	}
}

func KRAEX02kraex02TestArm(armID string, binding KRAEX02Binding, events []KRAEX02EventReceipt, rng KRAEX02RNGReceipt) KRAEX02ArmReceipt {
	return KRAEX02ArmReceipt{
		ArmID:                armID,
		Binding:              binding,
		Events:               events,
		DeclaredMarketDigest: KRAEX02kraex02MarketDigest(binding, events),
		RNG:                  rng,
		Source:               "synthetic-kraex02-arm",
		AvailableAtUTC:       KRAEX02kraex02TestTime(),
	}
}

func KRAEX02kraex02TestBaseRequest() KRAEX02Request {
	binding := KRAEX02kraex02TestBinding(42)
	events := KRAEX02kraex02TestEvents(3)
	manifest := KRAEX02kraex02TestManifest(binding, events)
	eventsA := append([]KRAEX02EventReceipt(nil), events...)
	eventsB := append([]KRAEX02EventReceipt(nil), events...)
	armA := KRAEX02kraex02TestArm("arm-a", binding, eventsA, KRAEX02kraex02TestRNG("policy:arm-a", 7, KRAEX02kraex02TestDraws("alpha", 2)))
	armB := KRAEX02kraex02TestArm("arm-b", binding, eventsB, KRAEX02kraex02TestRNG("policy:arm-b", 8, KRAEX02kraex02TestDraws("beta", 2)))
	return KRAEX02Request{Manifest: manifest, Arms: []KRAEX02ArmReceipt{armA, armB}}
}

func KRAEX02kraex02CopyRequest(req KRAEX02Request) KRAEX02Request {
	out := req
	out.Manifest.Events = append([]KRAEX02EventReceipt(nil), req.Manifest.Events...)
	out.Arms = make([]KRAEX02ArmReceipt, len(req.Arms))
	for i, arm := range req.Arms {
		out.Arms[i] = arm
		out.Arms[i].Events = append([]KRAEX02EventReceipt(nil), arm.Events...)
		out.Arms[i].RNG.Draws = append([]KRAEX02DrawReceipt(nil), arm.RNG.Draws...)
	}
	return out
}

func KRAEX02kraex02HasReason(reasons []KRAEX02Reason, code string) bool {
	for _, reason := range reasons {
		if reason.Code == code {
			return true
		}
	}
	return false
}

func KRAEX02kraex02FindArm(t *testing.T, result KRAEX02Result, armID string) KRAEX02ArmResult {
	t.Helper()
	for _, arm := range result.Arms {
		if arm.ArmID == armID {
			return arm
		}
	}
	t.Fatalf("arm %s not preserved in result", armID)
	return KRAEX02ArmResult{}
}

func TestKRAEX02SharedShockDifferentPolicyDraws(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	result := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusPassed {
		t.Fatalf("status = %s, reasons = %+v, want PASSED", result.Status, result.Reasons)
	}
	if len(result.Arms) != 2 {
		t.Fatalf("arms = %d, want 2", len(result.Arms))
	}
	if result.ManifestMarketDigest == "" {
		t.Fatalf("manifest market digest must be non-empty")
	}
	armA := KRAEX02kraex02FindArm(t, result, "arm-a")
	armB := KRAEX02kraex02FindArm(t, result, "arm-b")
	if armA.Status != KRAEX02ArmOK || armB.Status != KRAEX02ArmOK {
		t.Fatalf("arm statuses = %s / %s, want OK/OK", armA.Status, armB.Status)
	}
	if armA.MarketDigest != armB.MarketDigest || armA.MarketDigest != result.ManifestMarketDigest {
		t.Fatalf("arms must share the manifest market digest")
	}
	if armA.StrategyDigest == armB.StrategyDigest {
		t.Fatalf("different policy draws in separate namespaces must have distinct strategy digests")
	}
}

func TestKRAEX02ExtraStrategyDrawDoesNotChangeMarketWorld(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	base := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if base.Status != KRAEX02StatusPassed {
		t.Fatalf("base audit failed: %s %+v", base.Status, base.Reasons)
	}
	baseArmB := KRAEX02kraex02FindArm(t, base, "arm-b")

	// Append one strategy-only draw and refresh only the strategy digest.
	req.Arms[1].RNG.Draws = append(req.Arms[1].RNG.Draws, KRAEX02DrawReceipt{Ordinal: 2, Fingerprint: "beta-draw-02"})
	req.Arms[1].RNG.DeclaredDigest = KRAEX02kraex02StrategyDigest(req.Arms[1].RNG.Namespace, req.Arms[1].RNG.Seed, req.Arms[1].RNG.Draws)

	after := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if after.Status != KRAEX02StatusPassed {
		t.Fatalf("extra strategy draw must not fail the audit: %s %+v", after.Status, after.Reasons)
	}
	afterArmB := KRAEX02kraex02FindArm(t, after, "arm-b")
	if after.ManifestMarketDigest != base.ManifestMarketDigest {
		t.Fatalf("strategy-only draw changed the market world digest")
	}
	if afterArmB.MarketDigest != baseArmB.MarketDigest {
		t.Fatalf("strategy-only draw changed the arm market digest")
	}
	if afterArmB.StrategyDigest == baseArmB.StrategyDigest {
		t.Fatalf("extra strategy draw should change the strategy digest")
	}

	// Stale declared strategy digest after a draw must be rejected.
	stale := KRAEX02kraex02CopyRequest(req)
	stale.Arms[1].RNG.DeclaredDigest = baseArmB.StrategyDigest
	staleResult := KRAEX02AuditStreams(stale, KRAEX02kraex02TestLimits())
	if staleResult.Status != KRAEX02StatusFailed {
		t.Fatalf("stale strategy digest: status = %s, want FAILED", staleResult.Status)
	}
	staleArmB := KRAEX02kraex02FindArm(t, staleResult, "arm-b")
	if !KRAEX02kraex02HasReason(staleArmB.Reasons, "RNG_DIGEST_MISMATCH") {
		t.Fatalf("stale strategy digest must report RNG_DIGEST_MISMATCH, got %+v", staleArmB.Reasons)
	}
}

func TestKRAEX02MismatchedStreamHashRejected(t *testing.T) {
	// Same seed, same binding, different observed market event fingerprint.
	req := KRAEX02kraex02TestBaseRequest()
	req.Arms[1].Events[1].Fingerprint = "tampered-fingerprint"
	req.Arms[1].DeclaredMarketDigest = KRAEX02kraex02MarketDigest(req.Arms[1].Binding, req.Arms[1].Events)
	result := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("mismatched stream: status = %s, want FAILED", result.Status)
	}
	if len(result.Arms) != 2 {
		t.Fatalf("failed audit must preserve both arms, got %d", len(result.Arms))
	}
	armA := KRAEX02kraex02FindArm(t, result, "arm-a")
	armB := KRAEX02kraex02FindArm(t, result, "arm-b")
	if armA.Status != KRAEX02ArmOK {
		t.Fatalf("innocent arm-a should remain OK, got %s %+v", armA.Status, armA.Reasons)
	}
	if armB.Status != KRAEX02ArmFailed || !KRAEX02kraex02HasReason(armB.Reasons, "MISMATCHED_MARKET_STREAM") {
		t.Fatalf("arm-b must be FAILED with MISMATCHED_MARKET_STREAM, got %s %+v", armB.Status, armB.Reasons)
	}

	// Same seed but stale declared digest (declared digest does not match the
	// arm's own events).
	stale := KRAEX02kraex02TestBaseRequest()
	stale.Arms[1].Events[1].Fingerprint = "tampered-fingerprint"
	staleResult := KRAEX02AuditStreams(stale, KRAEX02kraex02TestLimits())
	if staleResult.Status != KRAEX02StatusFailed {
		t.Fatalf("stale stream digest: status = %s, want FAILED", staleResult.Status)
	}
	staleArmB := KRAEX02kraex02FindArm(t, staleResult, "arm-b")
	if !KRAEX02kraex02HasReason(staleArmB.Reasons, "STREAM_DIGEST_MISMATCH") {
		t.Fatalf("stale stream digest must report STREAM_DIGEST_MISMATCH, got %+v", staleArmB.Reasons)
	}
}

func TestKRAEX02ReorderedMissingDuplicateEventsRejected(t *testing.T) {
	// Reordered arm events.
	reordered := KRAEX02kraex02TestBaseRequest()
	reordered.Arms[1].Events[0], reordered.Arms[1].Events[1] = reordered.Arms[1].Events[1], reordered.Arms[1].Events[0]
	reordered.Arms[1].DeclaredMarketDigest = KRAEX02kraex02MarketDigest(reordered.Arms[1].Binding, reordered.Arms[1].Events)
	result := KRAEX02AuditStreams(reordered, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("reordered events: status = %s, want FAILED", result.Status)
	}
	if armB := KRAEX02kraex02FindArm(t, result, "arm-b"); !KRAEX02kraex02HasReason(armB.Reasons, "REORDERED_EVENT") {
		t.Fatalf("reordered events must report REORDERED_EVENT, got %+v", armB.Reasons)
	}

	// Missing arm event.
	missing := KRAEX02kraex02TestBaseRequest()
	missing.Arms[1].Events = missing.Arms[1].Events[:2]
	missing.Arms[1].DeclaredMarketDigest = KRAEX02kraex02MarketDigest(missing.Arms[1].Binding, missing.Arms[1].Events)
	result = KRAEX02AuditStreams(missing, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("missing events: status = %s, want FAILED", result.Status)
	}
	if armB := KRAEX02kraex02FindArm(t, result, "arm-b"); !KRAEX02kraex02HasReason(armB.Reasons, "MISSING_EVENT") {
		t.Fatalf("missing event must report MISSING_EVENT, got %+v", armB.Reasons)
	}

	// Duplicate arm event.
	duplicate := KRAEX02kraex02TestBaseRequest()
	duplicate.Arms[1].Events = []KRAEX02EventReceipt{
		{Ordinal: 0, Fingerprint: "event-00-fingerprint"},
		{Ordinal: 0, Fingerprint: "event-00-fingerprint"},
		{Ordinal: 2, Fingerprint: "event-02-fingerprint"},
	}
	duplicate.Arms[1].DeclaredMarketDigest = KRAEX02kraex02MarketDigest(duplicate.Arms[1].Binding, duplicate.Arms[1].Events)
	result = KRAEX02AuditStreams(duplicate, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("duplicate events: status = %s, want FAILED", result.Status)
	}
	if armB := KRAEX02kraex02FindArm(t, result, "arm-b"); !KRAEX02kraex02HasReason(armB.Reasons, "DUPLICATE_EVENT") {
		t.Fatalf("duplicate event must report DUPLICATE_EVENT, got %+v", armB.Reasons)
	}

	// Reordered manifest events are rejected globally.
	manifestReq := KRAEX02kraex02TestBaseRequest()
	manifestReq.Manifest.Events[0], manifestReq.Manifest.Events[1] = manifestReq.Manifest.Events[1], manifestReq.Manifest.Events[0]
	manifestReq.Manifest.DeclaredDigest = KRAEX02kraex02MarketDigest(manifestReq.Manifest.Binding, manifestReq.Manifest.Events)
	result = KRAEX02AuditStreams(manifestReq, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "REORDERED_EVENT") {
		t.Fatalf("reordered manifest: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	// Duplicate manifest event.
	manifestReq = KRAEX02kraex02TestBaseRequest()
	manifestReq.Manifest.Events = []KRAEX02EventReceipt{
		{Ordinal: 0, Fingerprint: "event-00-fingerprint"},
		{Ordinal: 0, Fingerprint: "event-00-fingerprint"},
	}
	manifestReq.Manifest.DeclaredDigest = KRAEX02kraex02MarketDigest(manifestReq.Manifest.Binding, manifestReq.Manifest.Events)
	result = KRAEX02AuditStreams(manifestReq, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "DUPLICATE_EVENT") {
		t.Fatalf("duplicate manifest: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	// Missing manifest ordinal (gap).
	manifestReq = KRAEX02kraex02TestBaseRequest()
	manifestReq.Manifest.Events = []KRAEX02EventReceipt{
		{Ordinal: 0, Fingerprint: "event-00-fingerprint"},
		{Ordinal: 2, Fingerprint: "event-02-fingerprint"},
	}
	manifestReq.Manifest.DeclaredDigest = KRAEX02kraex02MarketDigest(manifestReq.Manifest.Binding, manifestReq.Manifest.Events)
	result = KRAEX02AuditStreams(manifestReq, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "MISSING_EVENT") {
		t.Fatalf("missing manifest event: status=%s reasons=%+v", result.Status, result.Reasons)
	}
}

func TestKRAEX02RoleConflictRejected(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	req.Manifest.Role = KRAEX02RoleStrategyInternal
	result := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "ROLE_CONFLICT") {
		t.Fatalf("manifest role conflict: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Arms[1].RNG.Role = KRAEX02RoleMarketShock
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("arm RNG role conflict: status = %s, want FAILED", result.Status)
	}
	if armB := KRAEX02kraex02FindArm(t, result, "arm-b"); !KRAEX02kraex02HasReason(armB.Reasons, "ROLE_CONFLICT") {
		t.Fatalf("arm RNG role conflict must report ROLE_CONFLICT, got %+v", armB.Reasons)
	}
}

func TestKRAEX02UnknownProofRejected(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	req.Manifest.Proof = KRAEX02Proof("UNKNOWN")
	result := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "UNKNOWN_PROOF") {
		t.Fatalf("manifest unknown proof: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Manifest.Proof = KRAEX02Proof("")
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "UNKNOWN_PROOF") {
		t.Fatalf("manifest empty proof: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Arms[1].RNG.Proof = KRAEX02Proof("UNKNOWN")
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "UNKNOWN_PROOF") {
		t.Fatalf("arm unknown proof: status=%s reasons=%+v", result.Status, result.Reasons)
	}
}

func TestKRAEX02ExceededWorkRejected(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()

	limits := KRAEX02kraex02TestLimits()
	limits.MaxWork = 5
	result := KRAEX02AuditStreams(req, limits)
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "WORK_EXCEEDED") {
		t.Fatalf("work cap: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	limits = KRAEX02kraex02TestLimits()
	limits.MaxEvents = 2
	result = KRAEX02AuditStreams(req, limits)
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "WORK_EXCEEDED") {
		t.Fatalf("event cap: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	limits = KRAEX02kraex02TestLimits()
	limits.MaxDraws = 1
	result = KRAEX02AuditStreams(req, limits)
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "WORK_EXCEEDED") {
		t.Fatalf("draw cap: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	limits = KRAEX02kraex02TestLimits()
	limits.MaxArms = 1
	result = KRAEX02AuditStreams(req, limits)
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "ARM_COUNT") {
		t.Fatalf("arm cap: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	result = KRAEX02AuditStreams(req, KRAEX02Limits{})
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "LIMITS") {
		t.Fatalf("zero limits: status=%s reasons=%+v", result.Status, result.Reasons)
	}
}

func TestKRAEX02NamespaceCollisionAndPreregistrationRejected(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	req.Arms[1].RNG.Namespace = req.Arms[0].RNG.Namespace
	req.Arms[1].RNG.DeclaredDigest = KRAEX02kraex02StrategyDigest(req.Arms[1].RNG.Namespace, req.Arms[1].RNG.Seed, req.Arms[1].RNG.Draws)
	result := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("namespace collision: status = %s, want FAILED", result.Status)
	}
	for _, arm := range result.Arms {
		if !KRAEX02kraex02HasReason(arm.Reasons, "NAMESPACE_COLLISION") {
			t.Fatalf("arm %s must report NAMESPACE_COLLISION, got %+v", arm.ArmID, arm.Reasons)
		}
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Arms[1].RNG.Preregistered = false
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("unpreregistered RNG: status = %s, want FAILED", result.Status)
	}
	if armB := KRAEX02kraex02FindArm(t, result, "arm-b"); !KRAEX02kraex02HasReason(armB.Reasons, "RNG_NOT_PREREGISTERED") {
		t.Fatalf("unpreregistered RNG must report RNG_NOT_PREREGISTERED, got %+v", armB.Reasons)
	}
}

func TestKRAEX02WrongWorldRejected(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	req.Arms[1].Binding.WorldID = "world-B"
	req.Arms[1].DeclaredMarketDigest = KRAEX02kraex02MarketDigest(req.Arms[1].Binding, req.Arms[1].Events)
	result := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("wrong world: status = %s, want FAILED", result.Status)
	}
	if armB := KRAEX02kraex02FindArm(t, result, "arm-b"); !KRAEX02kraex02HasReason(armB.Reasons, "WRONG_WORLD") {
		t.Fatalf("wrong world must report WRONG_WORLD, got %+v", armB.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Arms[1].Binding.Seed = 43
	req.Arms[1].DeclaredMarketDigest = KRAEX02kraex02MarketDigest(req.Arms[1].Binding, req.Arms[1].Events)
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusFailed {
		t.Fatalf("wrong seed: status = %s, want FAILED", result.Status)
	}
	if armB := KRAEX02kraex02FindArm(t, result, "arm-b"); !KRAEX02kraex02HasReason(armB.Reasons, "BINDING_MISMATCH") {
		t.Fatalf("wrong seed must report BINDING_MISMATCH, got %+v", armB.Reasons)
	}
}

func TestKRAEX02MalformedRejected(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	req.Manifest.AvailableAtUTC = req.Manifest.AvailableAtUTC.In(time.FixedZone("X", 3600))
	result := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "MALFORMED_MANIFEST") {
		t.Fatalf("non-UTC manifest availability: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Arms[1].Source = ""
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "MALFORMED_ARM") {
		t.Fatalf("empty arm source: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Manifest.DeclaredDigest = "not-the-real-digest"
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "STREAM_DIGEST_MISMATCH") {
		t.Fatalf("bad manifest digest: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Manifest.Events = nil
	req.Manifest.DeclaredDigest = KRAEX02kraex02MarketDigest(req.Manifest.Binding, req.Manifest.Events)
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "MISSING_EVENT") {
		t.Fatalf("empty manifest events: status=%s reasons=%+v", result.Status, result.Reasons)
	}

	req = KRAEX02kraex02TestBaseRequest()
	req.Arms[1].ArmID = req.Arms[0].ArmID
	result = KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if result.Status != KRAEX02StatusInvalid || !KRAEX02kraex02HasReason(result.Reasons, "ARM_ID") {
		t.Fatalf("duplicate arm ID: status=%s reasons=%+v", result.Status, result.Reasons)
	}
}

func TestKRAEX02ExactReplayAndImmutability(t *testing.T) {
	req := KRAEX02kraex02TestBaseRequest()
	before := KRAEX02kraex02CopyRequest(req)
	first := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	second := KRAEX02AuditStreams(req, KRAEX02kraex02TestLimits())
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("exact replay mismatch")
	}
	if !reflect.DeepEqual(req, before) {
		t.Fatalf("audit mutated caller-supplied request")
	}

	// Swapping arm input order must not change the deterministic result.
	swapped := KRAEX02kraex02CopyRequest(req)
	swapped.Arms[0], swapped.Arms[1] = swapped.Arms[1], swapped.Arms[0]
	third := KRAEX02AuditStreams(swapped, KRAEX02kraex02TestLimits())
	if !reflect.DeepEqual(third, first) {
		t.Fatalf("arm order changed the deterministic audit result")
	}
}
