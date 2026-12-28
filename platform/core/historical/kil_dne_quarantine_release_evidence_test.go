package historical

import (
	"crypto/ed25519"
	"encoding/hex"
	"reflect"
	"strings"
	"testing"
)

func kildnedn10Fixture(reason string) (KILDNEDN10Record, KILDNEDN10Record, KILDNEDN10Authority, ed25519.PrivateKey) {
	old := KILDNEDN10Record{KILDNEDN10ID: "rec1", KILDNEDN10SourceID: "source-a", KILDNEDN10ContentSHA256: strings.Repeat("1", 64), KILDNEDN10Version: 1, KILDNEDN10Grade: KILDNEDN10GradeD, KILDNEDN10Reason: reason, KILDNEDN10Evidence: []string{"det2", "det1"}, KILDNEDN10Tasks: []string{"task2", "task1"}, KILDNEDN10Corpora: []string{"corpus"}}
	next := kildnedn10CopyRecord(old)
	next.KILDNEDN10Version = 2
	next.KILDNEDN10Grade = KILDNEDN10GradeA
	next.KILDNEDN10Reason = KILDNEDN10ReasonCorrection
	next.KILDNEDN10ContentSHA256 = strings.Repeat("2", 64)
	next.KILDNEDN10Evidence = []string{"corrected"}
	seed := make([]byte, ed25519.SeedSize)
	seed[0] = 7
	private := ed25519.NewKeyFromSeed(seed)
	auth := KILDNEDN10Authority{KILDNEDN10ReviewerID: "reviewer", KILDNEDN10SourceID: "independent-source", KILDNEDN10Role: KILDNEDN10ReviewerRole, KILDNEDN10PublicKey: private.Public().(ed25519.PublicKey), KILDNEDN10Tasks: []string{"task1", "task2"}, KILDNEDN10Corpora: []string{"corpus"}}
	return old, next, auth, private
}
func kildnedn10Queue(t *testing.T, old KILDNEDN10Record, auth []KILDNEDN10Authority) *KILDNEDN10ReviewQueue {
	t.Helper()
	q, e := KILDNEDN10NewReviewQueue(auth)
	if e != nil {
		t.Fatal(e)
	}
	if e = q.KILDNEDN10Add(old); e != nil {
		t.Fatal(e)
	}
	return q
}
func kildnedn10Sign(t *testing.T, old, next KILDNEDN10Record, private ed25519.PrivateKey) KILDNEDN10Receipt {
	t.Helper()
	oh, e := KILDNEDN10RecordHash(old)
	if e != nil {
		t.Fatal(e)
	}
	nh, e := KILDNEDN10RecordHash(next)
	if e != nil {
		t.Fatal(e)
	}
	r := KILDNEDN10Receipt{KILDNEDN10ReviewerID: "reviewer", KILDNEDN10OldHash: oh, KILDNEDN10NewHash: nh, KILDNEDN10EvidenceID: "independent-quality", KILDNEDN10EvidenceSHA256: strings.Repeat("a", 64), KILDNEDN10Verdict: KILDNEDN10Approval}
	p, e := KILDNEDN10ReceiptPayload(r)
	if e != nil {
		t.Fatal(e)
	}
	r.KILDNEDN10Signature = ed25519.Sign(private, p)
	return r
}
func TestKILDNEDN10OriginalAliasCounterexample(t *testing.T) {
	old, _, a, _ := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	before, _ := q.KILDNEDN10Get("rec1", 1)
	old.KILDNEDN10Grade = KILDNEDN10GradeS
	old.KILDNEDN10Evidence[0] = "tampered"
	old.KILDNEDN10Tasks[0] = "bad"
	other, _ := q.KILDNEDN10Get("rec1", 1)
	other.KILDNEDN10Record.KILDNEDN10Grade = KILDNEDN10GradeS
	other.KILDNEDN10Record.KILDNEDN10Evidence[0] = "tamper"
	after, _ := q.KILDNEDN10Get("rec1", 1)
	if !reflect.DeepEqual(before, after) || after.KILDNEDN10TrainEligible || after.KILDNEDN10TrustedRetrieval || after.KILDNEDN10Record.KILDNEDN10Grade != KILDNEDN10GradeD {
		t.Fatal("caller alias changed quarantine")
	}
}
func TestKILDNEDN10OriginalUnauthorizedCounterexample(t *testing.T) {
	old, next, a, private := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	next.KILDNEDN10Grade = KILDNEDN10GradeS
	next.KILDNEDN10Evidence = []string{"mere-string"}
	if e := q.KILDNEDN10Resolve("rec1", 1, next, KILDNEDN10Receipt{}); e == nil {
		t.Fatal("D to S accepted without receipt")
	}
	if e := q.KILDNEDN10Resolve("rec1", 1, next, kildnedn10Sign(t, old, next, private)); e == nil {
		t.Fatal("D to S accepted even with ordinary quality receipt")
	}
	next.KILDNEDN10Grade = KILDNEDN10GradeA
	r := kildnedn10Sign(t, old, next, private)
	r.KILDNEDN10Signature = nil
	if e := q.KILDNEDN10Resolve("rec1", 1, next, r); e == nil {
		t.Fatal("unsigned quality claim accepted")
	}
	if _, ok := q.KILDNEDN10Get("rec1", 2); ok {
		t.Fatal("invalid partial record")
	}
}
func TestKILDNEDN10LabelCorrectionAndHistory(t *testing.T) {
	old, next, a, private := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	before, _ := q.KILDNEDN10Get("rec1", 1)
	r := kildnedn10Sign(t, old, next, private)
	// The authority's key/scope snapshot is held independently of caller slices.
	a.KILDNEDN10PublicKey[0] ^= 0xff
	a.KILDNEDN10Tasks[0] = "tampered"
	if e := q.KILDNEDN10Resolve("rec1", 1, next, r); e != nil {
		t.Fatal(e)
	}
	h, e := q.KILDNEDN10History("rec1")
	if e != nil || len(h) != 2 {
		t.Fatal(h, e)
	}
	if h[0].KILDNEDN10State != KILDNEDN10StateRetained || h[0].KILDNEDN10Hash != before.KILDNEDN10Hash || !reflect.DeepEqual(h[0].KILDNEDN10Record, before.KILDNEDN10Record) || h[0].KILDNEDN10TrainEligible || h[0].KILDNEDN10TrustedRetrieval {
		t.Fatal("old D not retained safely")
	}
	if h[1].KILDNEDN10State != KILDNEDN10StateReleased || !h[1].KILDNEDN10TrainEligible || !h[1].KILDNEDN10TrustedRetrieval || h[1].KILDNEDN10PriorHash != h[0].KILDNEDN10Hash || h[1].KILDNEDN10Receipt == nil {
		t.Fatal("incorrect quality release")
	}
	// caller signature, new-record slices, and returned history are independent.
	r.KILDNEDN10Signature[0] ^= 1
	next.KILDNEDN10Evidence[0] = "bad"
	h[1].KILDNEDN10Receipt.KILDNEDN10Signature[1] ^= 1
	h[1].KILDNEDN10Record.KILDNEDN10Evidence[0] = "bad2"
	got, _ := q.KILDNEDN10Get("rec1", 2)
	payload, e := KILDNEDN10ReceiptPayload(*got.KILDNEDN10Receipt)
	if e != nil || !ed25519.Verify(private.Public().(ed25519.PublicKey), payload, got.KILDNEDN10Receipt.KILDNEDN10Signature) || got.KILDNEDN10Record.KILDNEDN10Evidence[0] != "corrected" {
		t.Fatal("released history alias")
	}
	if e := q.KILDNEDN10Resolve("rec1", 1, next, r); e == nil {
		t.Fatal("stale repeat resolve")
	}
}
func TestKILDNEDN10EvidenceBindingAndScope(t *testing.T) {
	cases := []struct {
		name  string
		alter func(*KILDNEDN10Record, *KILDNEDN10Authority, *KILDNEDN10Receipt)
	}{
		{"wrong-id", func(n *KILDNEDN10Record, _ *KILDNEDN10Authority, _ *KILDNEDN10Receipt) { n.KILDNEDN10ID = "other" }},
		{"wrong-version", func(n *KILDNEDN10Record, _ *KILDNEDN10Authority, _ *KILDNEDN10Receipt) { n.KILDNEDN10Version = 3 }},
		{"wrong-source", func(n *KILDNEDN10Record, _ *KILDNEDN10Authority, _ *KILDNEDN10Receipt) {
			n.KILDNEDN10SourceID = "other"
		}},
		{"wrong-scope", func(n *KILDNEDN10Record, _ *KILDNEDN10Authority, _ *KILDNEDN10Receipt) {
			n.KILDNEDN10Tasks = []string{"task2"}
		}},
		{"same-source", func(_ *KILDNEDN10Record, a *KILDNEDN10Authority, _ *KILDNEDN10Receipt) {
			a.KILDNEDN10SourceID = "source-a"
		}},
		{"wrong-authority-scope", func(_ *KILDNEDN10Record, a *KILDNEDN10Authority, _ *KILDNEDN10Receipt) {
			a.KILDNEDN10Corpora = []string{"other"}
		}},
		{"forged-hash", func(_ *KILDNEDN10Record, _ *KILDNEDN10Authority, r *KILDNEDN10Receipt) {
			r.KILDNEDN10OldHash = strings.Repeat("f", 64)
		}},
		{"forged-signature", func(_ *KILDNEDN10Record, _ *KILDNEDN10Authority, r *KILDNEDN10Receipt) { r.KILDNEDN10Signature[0] ^= 1 }},
		{"unknown-reviewer", func(_ *KILDNEDN10Record, _ *KILDNEDN10Authority, r *KILDNEDN10Receipt) {
			r.KILDNEDN10ReviewerID = "not-in-roster"
		}},
		{"reused-detection", func(_ *KILDNEDN10Record, _ *KILDNEDN10Authority, r *KILDNEDN10Receipt) {
			r.KILDNEDN10EvidenceID = "det1"
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			old, next, a, priv := kildnedn10Fixture(KILDNEDN10ReasonLabel)
			r := kildnedn10Sign(t, old, next, priv)
			tc.alter(&next, &a, &r)
			// Re-sign the altered receipt where appropriate to exercise semantic
			// binding/authority rules independently from signature failure.
			if tc.name != "forged-signature" {
				if p, e := KILDNEDN10ReceiptPayload(r); e == nil {
					r.KILDNEDN10Signature = ed25519.Sign(priv, p)
				}
			}
			q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
			before, _ := q.KILDNEDN10History("rec1")
			if e := q.KILDNEDN10Resolve("rec1", 1, next, r); e == nil {
				t.Fatal("bad binding accepted")
			}
			after, _ := q.KILDNEDN10History("rec1")
			if !reflect.DeepEqual(before, after) {
				t.Fatal("partial invalid mutation")
			}
		})
	}
}
func TestKILDNEDN10QuarantineReasonsAndDuplicate(t *testing.T) {
	for _, reason := range []string{KILDNEDN10ReasonUnknown, KILDNEDN10ReasonPermanent} {
		old, next, a, priv := kildnedn10Fixture(reason)
		q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
		if e := q.KILDNEDN10Resolve("rec1", 1, next, kildnedn10Sign(t, old, next, priv)); e == nil {
			t.Fatal("unverified source released")
		}
	}
	old, next, a, priv := kildnedn10Fixture(KILDNEDN10ReasonFalse)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	dup := kildnedn10CopyRecord(old)
	dup.KILDNEDN10ID = "duplicate"
	dup.KILDNEDN10Reason = KILDNEDN10ReasonDuplicate
	dup.KILDNEDN10CanonicalID = "missing"
	if e := q.KILDNEDN10Add(dup); e == nil {
		t.Fatal("unknown canonical accepted")
	}
	dup.KILDNEDN10CanonicalID = "rec1"
	if e := q.KILDNEDN10Add(dup); e != nil {
		t.Fatal(e)
	}
	if e := q.KILDNEDN10Add(dup); e == nil {
		t.Fatal("duplicate ID/version accepted")
	}
	got, _ := q.KILDNEDN10Get("duplicate", 1)
	if got.KILDNEDN10TrainEligible || got.KILDNEDN10TrustedRetrieval {
		t.Fatal("duplicate escaped")
	}
	// An already corrected content digest existing elsewhere cannot be released.
	other := kildnedn10CopyRecord(old)
	other.KILDNEDN10ID = "other"
	other.KILDNEDN10ContentSHA256 = next.KILDNEDN10ContentSHA256
	if e := q.KILDNEDN10Add(other); e != nil {
		t.Fatal(e)
	}
	if e := q.KILDNEDN10Resolve("rec1", 1, next, kildnedn10Sign(t, old, next, priv)); e == nil {
		t.Fatal("duplicate quarantined content released")
	}
	// Legitimate negative evidence remains research-only, not contamination.
	neg := kildnedn10CopyRecord(old)
	neg.KILDNEDN10ID = "negative"
	neg.KILDNEDN10Reason = KILDNEDN10ReasonNegative
	neg.KILDNEDN10Grade = KILDNEDN10GradeB
	neg.KILDNEDN10ContentSHA256 = strings.Repeat("3", 64)
	if e := q.KILDNEDN10Add(neg); e != nil {
		t.Fatal(e)
	}
	n, _ := q.KILDNEDN10Get("negative", 1)
	if n.KILDNEDN10State != KILDNEDN10StateResearch || n.KILDNEDN10TrainEligible || n.KILDNEDN10TrustedRetrieval {
		t.Fatal("negative evidence misclassified")
	}
}
func TestKILDNEDN10AccusationAndGradeBRemainResearchOnly(t *testing.T) {
	old, next, a, priv := kildnedn10Fixture(KILDNEDN10ReasonAccusation)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	next.KILDNEDN10ContentSHA256 = old.KILDNEDN10ContentSHA256
	next.KILDNEDN10Grade = KILDNEDN10GradeB
	if e := q.KILDNEDN10Resolve("rec1", 1, next, KILDNEDN10Receipt{}); e == nil {
		t.Fatal("unresolved accusation cleared")
	}
	if e := q.KILDNEDN10Resolve("rec1", 1, next, kildnedn10Sign(t, old, next, priv)); e != nil {
		t.Fatal(e)
	}
	n, _ := q.KILDNEDN10Get("rec1", 2)
	if n.KILDNEDN10TrainEligible || n.KILDNEDN10TrustedRetrieval {
		t.Fatal("B grade made trusted")
	}
}
func TestKILDNEDN10CanonicalReferenceAndBoundaries(t *testing.T) {
	old, _, a, _ := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	h, e := KILDNEDN10RecordHash(old)
	if e != nil {
		t.Fatal(e)
	}
	// Independent fixed SHA256 vector from Python canonical compact JSON.
	const kildnedn10Expected = "022c2356a65251a53bb2dd52e8bee95cb114ba81fc148188f4f0e91132b58829"
	if h != kildnedn10Expected {
		t.Fatal("canonical hash reference mismatch", h)
	}
	copyOld := kildnedn10CopyRecord(old)
	copyOld.KILDNEDN10Tasks[0], copyOld.KILDNEDN10Tasks[1] = copyOld.KILDNEDN10Tasks[1], copyOld.KILDNEDN10Tasks[0]
	if hh, e := KILDNEDN10RecordHash(copyOld); e != nil || h != hh {
		t.Fatal("set order changed hash", hh, e)
	}
	copyOld.KILDNEDN10Version = 2
	if hh, _ := KILDNEDN10RecordHash(copyOld); h == hh {
		t.Fatal("version not bound")
	}
	for _, change := range []func(*KILDNEDN10Record){
		func(r *KILDNEDN10Record) { r.KILDNEDN10ID = "" }, func(r *KILDNEDN10Record) { r.KILDNEDN10Version = 0 }, func(r *KILDNEDN10Record) { r.KILDNEDN10Grade = 'F' }, func(r *KILDNEDN10Record) { r.KILDNEDN10Reason = "" }, func(r *KILDNEDN10Record) { r.KILDNEDN10ContentSHA256 = "unknown" }, func(r *KILDNEDN10Record) { r.KILDNEDN10Evidence = make([]string, KILDNEDN10MaxRefs+1) }, func(r *KILDNEDN10Record) { r.KILDNEDN10Tasks = []string{"a", "a"} }, func(r *KILDNEDN10Record) { r.KILDNEDN10Corpora = nil },
	} {
		bad := kildnedn10CopyRecord(old)
		change(&bad)
		if got, e := KILDNEDN10NewRecord(bad); e == nil || !reflect.DeepEqual(got, KILDNEDN10Record{}) {
			t.Fatal("invalid partial record", got, e)
		}
	}
	a.KILDNEDN10Role = "MODEL_VOTE"
	if q, e := KILDNEDN10NewReviewQueue([]KILDNEDN10Authority{a}); q != nil || e == nil {
		t.Fatal("model authority accepted")
	}
	q, e := KILDNEDN10NewReviewQueue(nil)
	if e != nil {
		t.Fatal(e)
	}
	if h, e := q.KILDNEDN10History("missing"); h != nil || e == nil {
		t.Fatal("unknown history silently valid")
	}
	// Bound queue size, with unique IDs and digests; the next add is rejected.
	for i := 0; i < KILDNEDN10MaxRecords; i++ {
		r := kildnedn10CopyRecord(old)
		r.KILDNEDN10ID = hex.EncodeToString([]byte{byte(i >> 8), byte(i)})
		if e := q.KILDNEDN10Add(r); e != nil {
			t.Fatal(i, e)
		}
	}
	if e := q.KILDNEDN10Add(old); e == nil {
		t.Fatal("capacity exceeded")
	}
}
