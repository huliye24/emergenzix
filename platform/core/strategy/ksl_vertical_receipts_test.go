package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"
)

func vreceiptDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func vreceiptBase(now time.Time) []VerticalReceipt {
	cutoff := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	obsStart := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	obsEnd := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	common := func(stage Stage, payload string, observed time.Time, prev string) VerticalReceipt {
		bs := []byte(payload)
		return VerticalReceipt{
			ReceiptID: "r-" + string(stage), CandidateID: "btc-candidate-1", Version: 2,
			Stage: stage, Instrument: "BTCUSDT", FrozenDataID: "khs-btc-2026-12-01",
			ProtocolID: "protocol-v1", CostRiskVersion: vreceiptDigest([]byte("cost-risk-v1")),
			DataCutoff: cutoff, ObservationStart: obsStart, ObservationEnd: obsEnd,
			ObservedAt: observed, PayloadBytes: bs, Digest: vreceiptDigest(bs),
			PrevDigest: prev, Source: VerticalSourceFixture,
		}
	}
	game := common(StageGame, "kra-game", time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), "")
	historical := common(StageHistorical, "khs-historical", time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), game.Digest)
	paper := common(StagePaper, "kairos-paper", time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC), historical.Digest)
	ktb := common(StageKTB, "independent-ktb", time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), paper.Digest)
	ktb.ChainDigest = verticalChainDigest([]VerticalReceipt{game, historical, paper})
	_ = now
	return []VerticalReceipt{game, historical, paper, ktb}
}

func vreceiptsWith(now time.Time, mutate func([]VerticalReceipt) []VerticalReceipt) []VerticalReceipt {
	return mutate(vreceiptBase(now))
}

func TestValidateBundleVerticalSlice(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	base := vreceiptBase(now)

	cases := []struct {
		name   string
		mutate func([]VerticalReceipt) []VerticalReceipt
		want   VerticalResult
		reason string
	}{
		{name: "complete fixture", mutate: func(r []VerticalReceipt) []VerticalReceipt { return r }, want: ResultFixtureOnly},
		{name: "source change not bound", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			for i := range r {
				r[i].Source = VerticalSourceExternal
			}
			return r
		}, want: ResultHold, reason: "chain_digest does not match evaluated chain"},
		{name: "complete external", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			for i := range r {
				r[i].Source = VerticalSourceExternal
			}
			r[3].ChainDigest = verticalChainDigest(r[:3])
			return r
		}, want: ResultCoherentForManualReview},
		{name: "missing paper", mutate: func(r []VerticalReceipt) []VerticalReceipt { return []VerticalReceipt{r[0], r[1], r[3]} }, want: ResultHold, reason: "missing required stage paper"},
		{name: "missing ktb", mutate: func(r []VerticalReceipt) []VerticalReceipt { return r[:3] }, want: ResultHold, reason: "missing required stage ktb"},
		{name: "digest tamper", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[1].PayloadBytes = []byte("tampered")
			return r
		}, want: ResultHold, reason: "digest does not match payload"},
		{name: "cross candidate", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[1].CandidateID = "other"
			return r
		}, want: ResultHold, reason: "mixed candidate_id"},
		{name: "cross symbol", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[2].Instrument = "ETHUSDT"
			return r
		}, want: ResultHold, reason: "mixed instrument"},
		{name: "parent mismatch", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[1].PrevDigest = vreceiptDigest([]byte("wrong"))
			return r
		}, want: ResultHold, reason: "prev_digest does not match game digest"},
		{name: "duplicate stage", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			return append(r, r[2])
		}, want: ResultHold, reason: "duplicate stage paper"},
		{name: "negative result", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[0].Negative = true
			return r
		}, want: ResultHold, reason: "negative result"},
		{name: "revoked", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[1].Revoked = true
			return r
		}, want: ResultHold, reason: "revoked receipt"},
		{name: "suspicious", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[2].Suspicious = true
			return r
		}, want: ResultHold, reason: "suspicious receipt"},
		{name: "future observed", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[3].ObservedAt = now.Add(time.Hour)
			return r
		}, want: ResultHold, reason: "future observed_at"},
		{name: "stale observed", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[0].ObservedAt = now.Add(-31 * 24 * time.Hour)
			return r
		}, want: ResultHold, reason: "stale observed_at"},
		{name: "missing observation window", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[2].ObservationStart = time.Time{}
			return r
		}, want: ResultHold, reason: "missing observation window"},
		{name: "chain digest mismatch", mutate: func(r []VerticalReceipt) []VerticalReceipt {
			r[3].ChainDigest = vreceiptDigest([]byte("wrong-chain"))
			return r
		}, want: ResultHold, reason: "chain_digest does not match evaluated chain"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			received := tc.mutate(append([]VerticalReceipt(nil), base...))
			snapshot := make([]VerticalReceipt, len(received))
			for i := range received {
				snapshot[i] = received[i]
				snapshot[i].PayloadBytes = append([]byte(nil), received[i].PayloadBytes...)
			}
			got := ValidateBundleAt(received, now)
			if got.Result != tc.want {
				t.Fatalf("result=%q want=%q reasons=%v", got.Result, tc.want, got.Reasons)
			}
			if tc.reason != "" {
				found := false
				for _, reason := range got.Reasons {
					if containsVertical(reason, tc.reason) {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("missing reason %q in %v", tc.reason, got.Reasons)
				}
			}
			if got.RuntimeReady || got.PermissionsGranted || got.OwnerApproval {
				t.Fatalf("validator granted authority: %+v", got)
			}
			if !reflect.DeepEqual(received, snapshot) {
				t.Fatal("validator mutated input")
			}
		})
	}
}

func TestVerticalBundleOrderAndReplay(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	base := vreceiptBase(now)
	reversed := []VerticalReceipt{base[3], base[2], base[1], base[0]}
	got1 := ValidateBundleAt(base, now)
	got2 := ValidateBundleAt(reversed, now)
	if got1.Result != ResultFixtureOnly || got2.Result != ResultFixtureOnly {
		t.Fatalf("unexpected results %q / %q", got1.Result, got2.Result)
	}
	if got1.EvidenceHash != got2.EvidenceHash {
		t.Fatalf("hash depends on input order: %s vs %s", got1.EvidenceHash, got2.EvidenceHash)
	}
	if !reflect.DeepEqual(got1.Reasons, got2.Reasons) {
		t.Fatalf("reasons differ: %v vs %v", got1.Reasons, got2.Reasons)
	}
	hash1, _ := HashBundle(base)
	hash2, _ := HashBundle(reversed)
	if hash1 != hash2 {
		t.Fatalf("HashBundle depends on order")
	}
	again := ValidateBundleAt(base, now)
	if !reflect.DeepEqual(got1, again) {
		t.Fatalf("same-input replay differs: %+v vs %+v", got1, again)
	}
}

func TestVerticalCandidateOptionalAndFixtureNeverReady(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	base := vreceiptBase(now)
	candidate := base[0]
	candidate.Stage = StageCandidate
	candidate.ReceiptID = "r-candidate"
	candidate.PayloadBytes = []byte("candidate")
	candidate.Digest = vreceiptDigest(candidate.PayloadBytes)
	candidate.PrevDigest = ""
	candidate.ObservedAt = time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	game := base[0]
	game.PrevDigest = candidate.Digest
	game.ObservedAt = candidate.ObservedAt.Add(time.Hour)
	historical := base[1]
	historical.PrevDigest = game.Digest
	paper := base[2]
	paper.PrevDigest = historical.Digest
	ktb := base[3]
	ktb.PrevDigest = paper.Digest
	ktb.ChainDigest = verticalChainDigest([]VerticalReceipt{candidate, game, historical, paper})
	got := ValidateBundleAt([]VerticalReceipt{game, historical, paper, ktb, candidate}, now)
	if got.Result != ResultFixtureOnly {
		t.Fatalf("candidate chain result=%q reasons=%v", got.Result, got.Reasons)
	}
	if got.RuntimeReady || got.PermissionsGranted || got.OwnerApproval {
		t.Fatalf("fixture produced runtime/permission/owner authority: %+v", got)
	}
}

func TestVerticalChainBindsIdentity(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	receipts := vreceiptBase(now)
	for i := range receipts {
		receipts[i].CandidateID = "other-candidate"
	}
	got := ValidateBundleAt(receipts, now)
	if got.Result != ResultHold {
		t.Fatalf("uniform identity change accepted: result=%q reasons=%v", got.Result, got.Reasons)
	}
	found := false
	for _, reason := range got.Reasons {
		if containsVertical(reason, "chain_digest does not match evaluated chain") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing chain identity reason: %v", got.Reasons)
	}
}

func containsVertical(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
