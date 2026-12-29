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

func TestKILDNEDN10FrozenAuthorityKeyMetadata(t *testing.T) {
	_, _, good, _ := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	if q, err := KILDNEDN10NewReviewQueue([]KILDNEDN10Authority{good}); q == nil || err != nil {
		t.Fatal("valid synthetic authority key rejected", err)
	}
	// Only malformed public-key metadata; no crafted signatures or external
	// credentials. Empty, wrong-length, zero, noncanonical and identity
	// representations cannot establish a reviewer trust root.
	identity := make(ed25519.PublicKey, ed25519.PublicKeySize)
	identity[0] = 1
	badKeys := []ed25519.PublicKey{
		nil,
		make(ed25519.PublicKey, ed25519.PublicKeySize-1),
		make(ed25519.PublicKey, ed25519.PublicKeySize+1),
		make(ed25519.PublicKey, ed25519.PublicKeySize),
		ed25519.PublicKey([]byte(strings.Repeat("\xff", ed25519.PublicKeySize))),
		identity,
	}
	for i, key := range badKeys {
		bad := good
		bad.KILDNEDN10PublicKey = key
		if q, err := KILDNEDN10NewReviewQueue([]KILDNEDN10Authority{bad}); q != nil || err == nil {
			t.Fatalf("invalid public-key metadata %d was enrolled", i)
		}
	}
	alias := good
	alias.KILDNEDN10ReviewerID = "another-reviewer"
	alias.KILDNEDN10SourceID = "another-declared-source"
	if q, err := KILDNEDN10NewReviewQueue([]KILDNEDN10Authority{good, alias}); q != nil || err == nil {
		t.Fatal("same reviewer key admitted under multiple identities")
	}
	// Deterministic distinct valid fixture key, not a generated credential.
	seed := make([]byte, ed25519.SeedSize)
	seed[0] = 8
	alias.KILDNEDN10PublicKey = ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	if q, err := KILDNEDN10NewReviewQueue([]KILDNEDN10Authority{good, alias}); q == nil || err != nil {
		t.Fatal("distinct valid synthetic reviewer keys rejected", err)
	}
}

func kildnedn10FreshReview(t *testing.T, old, next KILDNEDN10Record, private ed25519.PrivateKey) KILDNEDN10Receipt {
	t.Helper()
	r := kildnedn10Sign(t, old, next, private)
	r.KILDNEDN10EvidenceID = "independent-renewed-quality"
	r.KILDNEDN10EvidenceSHA256 = strings.Repeat("b", 64)
	p, err := KILDNEDN10ReceiptPayload(r)
	if err != nil {
		t.Fatal(err)
	}
	r.KILDNEDN10Signature = ed25519.Sign(private, p)
	return r
}

func kildnedn10RevokedView(t *testing.T, q *KILDNEDN10ReviewQueue, before KILDNEDN10Entry) {
	t.Helper()
	id, ver := before.KILDNEDN10Record.KILDNEDN10ID, before.KILDNEDN10Record.KILDNEDN10Version
	got, ok := q.KILDNEDN10Get(id, ver)
	want := kildnedn10CopyEntry(before)
	want.KILDNEDN10TrainEligible, want.KILDNEDN10TrustedRetrieval = false, false
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatal("qualification was not revoked or historical release evidence was changed")
	}
	history, err := q.KILDNEDN10History(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range history {
		if v.KILDNEDN10Record.KILDNEDN10Version == ver {
			if !reflect.DeepEqual(v, want) {
				t.Fatal("historical read exposed stale qualification or modified release evidence")
			}
			return
		}
	}
	t.Fatal("historical release disappeared")
}

func TestKILDNEDN10RenewedQuarantineAndFreshRelease(t *testing.T) {
	old, corrected, a, private := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	if err := q.KILDNEDN10Resolve("rec1", 1, corrected, kildnedn10Sign(t, old, corrected, private)); err != nil {
		t.Fatal(err)
	}
	before, ok := q.KILDNEDN10Get("rec1", 2)
	if !ok || !before.KILDNEDN10TrainEligible || !before.KILDNEDN10TrustedRetrieval {
		t.Fatal("ordinary quality release unavailable")
	}
	renewed := kildnedn10CopyRecord(corrected)
	renewed.KILDNEDN10Version = 3
	renewed.KILDNEDN10Grade = KILDNEDN10GradeD
	renewed.KILDNEDN10Reason = KILDNEDN10ReasonProcessing
	renewed.KILDNEDN10Evidence = []string{"renewed-detection"}
	for _, edit := range []func(*KILDNEDN10Record){
		func(r *KILDNEDN10Record) { r.KILDNEDN10Version++ },
		func(r *KILDNEDN10Record) { r.KILDNEDN10SourceID = "different-source" },
		func(r *KILDNEDN10Record) { r.KILDNEDN10Tasks = []string{"task1"} },
		func(r *KILDNEDN10Record) { r.KILDNEDN10Corpora = []string{"different-corpus"} },
		func(r *KILDNEDN10Record) { r.KILDNEDN10ContentSHA256 = strings.Repeat("5", 64) },
	} {
		invalid := kildnedn10CopyRecord(renewed)
		edit(&invalid)
		if err := q.KILDNEDN10Add(invalid); err == nil {
			t.Fatal("mismatched renewed detection accepted")
		}
		after, _ := q.KILDNEDN10Get("rec1", 2)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("invalid detection changed state")
		}
	}
	if err := q.KILDNEDN10Add(renewed); err != nil {
		t.Fatal(err)
	}
	kildnedn10RevokedView(t, q, before)
	open, ok := q.KILDNEDN10Get("rec1", 3)
	if !ok || open.KILDNEDN10State != KILDNEDN10StateQuarantine ||
		open.KILDNEDN10PriorHash != before.KILDNEDN10Hash || open.KILDNEDN10TrainEligible || open.KILDNEDN10TrustedRetrieval {
		t.Fatal("renewed detection was not retained with lineage and no eligibility")
	}
	fresh := kildnedn10CopyRecord(renewed)
	fresh.KILDNEDN10Version = 4
	fresh.KILDNEDN10Grade = KILDNEDN10GradeA
	fresh.KILDNEDN10Reason = KILDNEDN10ReasonCorrection
	fresh.KILDNEDN10ContentSHA256 = strings.Repeat("3", 64)
	fresh.KILDNEDN10Evidence = []string{"new-correction"}
	// A new review cannot reuse the superseded quality evidence.
	if err := q.KILDNEDN10Resolve("rec1", 3, fresh, kildnedn10Sign(t, renewed, fresh, private)); err == nil {
		t.Fatal("old independent review evidence reused for renewed contamination")
	}
	if _, ok := q.KILDNEDN10Get("rec1", 4); ok {
		t.Fatal("invalid partial release recorded")
	}
	if err := q.KILDNEDN10Resolve("rec1", 3, fresh, kildnedn10FreshReview(t, renewed, fresh, private)); err != nil {
		t.Fatal(err)
	}
	kildnedn10RevokedView(t, q, before)
	current, ok := q.KILDNEDN10Get("rec1", 4)
	if !ok || current.KILDNEDN10PriorHash != open.KILDNEDN10Hash || !current.KILDNEDN10TrainEligible ||
		!current.KILDNEDN10TrustedRetrieval || current.KILDNEDN10Receipt == nil {
		t.Fatal("fresh independently reviewed version was not qualified")
	}
}

func TestKILDNEDN10CrossRecordContaminationRevokesCurrentQualification(t *testing.T) {
	old, corrected, a, private := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	if err := q.KILDNEDN10Resolve("rec1", 1, corrected, kildnedn10Sign(t, old, corrected, private)); err != nil {
		t.Fatal(err)
	}
	before, _ := q.KILDNEDN10Get("rec1", 2)
	other := kildnedn10CopyRecord(corrected)
	other.KILDNEDN10ID = "other"
	other.KILDNEDN10Version = 1
	other.KILDNEDN10Grade = KILDNEDN10GradeD
	other.KILDNEDN10Reason = KILDNEDN10ReasonFalse
	other.KILDNEDN10Evidence = []string{"other-detection"}
	if err := q.KILDNEDN10Add(other); err != nil {
		t.Fatal(err)
	}
	kildnedn10RevokedView(t, q, before)
	otherCorrected := kildnedn10CopyRecord(other)
	otherCorrected.KILDNEDN10Version = 2
	otherCorrected.KILDNEDN10Grade = KILDNEDN10GradeA
	otherCorrected.KILDNEDN10Reason = KILDNEDN10ReasonCorrection
	otherCorrected.KILDNEDN10ContentSHA256 = strings.Repeat("4", 64)
	otherCorrected.KILDNEDN10Evidence = []string{"other-correction"}
	if err := q.KILDNEDN10Resolve("other", 1, otherCorrected, kildnedn10FreshReview(t, other, otherCorrected, private)); err != nil {
		t.Fatal(err)
	}
	kildnedn10RevokedView(t, q, before)
	current, ok := q.KILDNEDN10Get("other", 2)
	if !ok || !current.KILDNEDN10TrainEligible || !current.KILDNEDN10TrustedRetrieval {
		t.Fatal("different independently corrected digest was not qualified")
	}
}

func TestKILDNEDN10RenewedAccusationNeedsFreshReceipt(t *testing.T) {
	old, corrected, a, private := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	if err := q.KILDNEDN10Resolve("rec1", 1, corrected, kildnedn10Sign(t, old, corrected, private)); err != nil {
		t.Fatal(err)
	}
	before, _ := q.KILDNEDN10Get("rec1", 2)
	renewed := kildnedn10CopyRecord(corrected)
	renewed.KILDNEDN10Version = 3
	renewed.KILDNEDN10Grade = KILDNEDN10GradeD
	renewed.KILDNEDN10Reason = KILDNEDN10ReasonAccusation
	renewed.KILDNEDN10Evidence = []string{"new-accusation"}
	if err := q.KILDNEDN10Add(renewed); err != nil {
		t.Fatal(err)
	}
	kildnedn10RevokedView(t, q, before)
	cleared := kildnedn10CopyRecord(corrected)
	cleared.KILDNEDN10Version = 4
	cleared.KILDNEDN10Evidence = []string{"new-accusation-cleared"}
	if err := q.KILDNEDN10Resolve("rec1", 3, cleared, KILDNEDN10Receipt{}); err == nil {
		t.Fatal("renewed accusation cleared without independent review")
	}
	if err := q.KILDNEDN10Resolve("rec1", 3, cleared, kildnedn10FreshReview(t, renewed, cleared, private)); err != nil {
		t.Fatal("fresh receipt could not clear same-lineage unchanged accusation", err)
	}
	kildnedn10RevokedView(t, q, before)
	current, ok := q.KILDNEDN10Get("rec1", 4)
	if !ok || !current.KILDNEDN10TrainEligible || !current.KILDNEDN10TrustedRetrieval {
		t.Fatal("only the new independently reviewed version should qualify")
	}
}

func TestKILDNEDN10ExhaustedHistoryFailsClosed(t *testing.T) {
	old, corrected, a, private := kildnedn10Fixture(KILDNEDN10ReasonLabel)
	old.KILDNEDN10Version = KILDNEDN10MaxVersion - 1
	corrected.KILDNEDN10Version = KILDNEDN10MaxVersion
	q := kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	if err := q.KILDNEDN10Resolve("rec1", old.KILDNEDN10Version, corrected, kildnedn10Sign(t, old, corrected, private)); err != nil {
		t.Fatal(err)
	}
	last, ok := q.KILDNEDN10Get("rec1", corrected.KILDNEDN10Version)
	if !ok || last.KILDNEDN10Receipt == nil || last.KILDNEDN10TrainEligible || last.KILDNEDN10TrustedRetrieval {
		t.Fatal("exhausted version history cannot accept any future contamination")
	}

	old, corrected, a, private = kildnedn10Fixture(KILDNEDN10ReasonLabel)
	q = kildnedn10Queue(t, old, []KILDNEDN10Authority{a})
	if err := q.KILDNEDN10Resolve("rec1", 1, corrected, kildnedn10Sign(t, old, corrected, private)); err != nil {
		t.Fatal(err)
	}
	before, _ := q.KILDNEDN10Get("rec1", 2)
	for i := 0; i < KILDNEDN10MaxRecords-2; i++ {
		r := kildnedn10CopyRecord(old)
		r.KILDNEDN10ID = "capacity-" + hex.EncodeToString([]byte{byte(i >> 8), byte(i)})
		if err := q.KILDNEDN10Add(r); err != nil {
			t.Fatal(i, err)
		}
	}
	kildnedn10RevokedView(t, q, before)
}
