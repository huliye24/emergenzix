package ktb

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestKILFeedbackLinkBasic(t *testing.T) {
	kl := New()

	rec := HistoryRecord{
		ProblemKey: "Q-001",
		ProposalID: "P-001",
		PublishOp:  "publish",
		FormalID:   "F-001",
		ClaimID:    "C-001",
		Tree:       "T1",
		RunID:      "R-001",
		Outcome:    "accepted",
	}
	if err := kl.Add(rec); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// Retrieve
	got := kl.Get("Q-001", "P-001")
	if len(got) != 1 {
		t.Fatalf("expected 1 record, got %d", len(got))
	}
	if got[0] != rec {
		t.Fatalf("record mismatch: got %+v", got[0])
	}

	// Outcome filtering
	filtered := HistoryByOutcome(got, "accepted")
	if len(filtered) != 1 {
		t.Fatalf("expected 1 accepted, got %d", len(filtered))
	}
	if !IsAccepted(got) {
		t.Fatalf("IsAccepted returned false for accepted record")
	}
}

func TestDuplicateRunIDSameTree(t *testing.T) {
	kl := New()

	rec1 := HistoryRecord{ProblemKey: "Q-001", ProposalID: "P-001", Tree: "T1", RunID: "R-001", Outcome: "accepted"}
	if err := kl.Add(rec1); err != nil {
		t.Fatalf("Add1 failed: %v", err)
	}
	rec2 := HistoryRecord{ProblemKey: "Q-002", ProposalID: "P-002", Tree: "T1", RunID: "R-001", Outcome: "reject"}
	if err := kl.Add(rec2); err == nil {
		t.Fatalf("expected error on duplicate runway, tree, got nil")
	}
}

func TestDuplicateRunIDDifferentTree(t *testing.T) {
	kl := New()

	rec1 := HistoryRecord{ProblemKey: "Q-001", ProposalID: "P-001", Tree: "T1", RunID: "R-001", Outcome: "accepted"}
	if err := kl.Add(rec1); err != nil {
		t.Fatalf("Add1 failed: %v", err)
	}
	rec2 := HistoryRecord{ProblemKey: "Q-002", ProposalID: "P-002", Tree: "T2", RunID: "R-001", Outcome: "reject"}
	if err := kl.Add(rec2); err != nil {
		t.Fatalf("Add2 failed unexpectedly: %v", err)
	}

	// Both records present
	all := kl.records
	if len(all) != 2 {
		t.Fatalf("expected 2 records, got %d", len(all))
	}
}

func TestUnknownOutcome(t *testing.T) {
	kl := New()
	bad := HistoryRecord{ProblemKey: "Q-001", ProposalID: "P-001", Tree: "T1", RunID: "R-001", Outcome: "unknown"}
	if err := kl.Add(bad); err == nil {
		t.Fatalf("expected error on unknown outcome, got nil")
	}
}

// referenceFeedbackLink preserves the original append-and-scan implementation.
type referenceFeedbackLink struct {
	records []HistoryRecord
	idx     map[string][]int
}

func newReferenceFeedbackLink() *referenceFeedbackLink {
	return &referenceFeedbackLink{idx: make(map[string][]int)}
}
func (k *referenceFeedbackLink) Add(r HistoryRecord) error {
	if !allowedOutcome[r.Outcome] {
		return errors.New("unknown outcome: " + r.Outcome)
	}
	for _, existing := range k.records {
		if existing.RunID == r.RunID && existing.Tree == r.Tree {
			return errors.New("duplicate runID and tree pair")
		}
	}
	k.records = append(k.records, r)
	key := r.ProblemKey + "|" + r.ProposalID
	k.idx[key] = append(k.idx[key], len(k.records)-1)
	return nil
}
func (k *referenceFeedbackLink) Get(p, q string) []HistoryRecord {
	var out []HistoryRecord
	for _, i := range k.idx[p+"|"+q] {
		out = append(out, k.records[i])
	}
	return out
}
func testFeedbackRecord(i int) HistoryRecord {
	return HistoryRecord{ProblemKey: fmt.Sprintf("problem-%d", i%17), ProposalID: fmt.Sprintf("proposal-%d", i%31),
		RunID: fmt.Sprintf("run-%d", i), Tree: fmt.Sprintf("tree-%d", i%7), Outcome: "reported"}
}
func checkFeedbackAdd(t *testing.T, k *KILFeedbackLink, ref *referenceFeedbackLink, r HistoryRecord) {
	t.Helper()
	want := ref.Add(r)
	got := k.Add(r)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("Add(%+v) got %v want %v", r, got, want)
	}
	if !reflect.DeepEqual(k.records, ref.records) || !reflect.DeepEqual(k.idx, ref.idx) {
		t.Fatal("records/index differ from reference")
	}
}
func TestFeedbackLinkOriginalEquivalence(t *testing.T) {
	k, ref := New(), newReferenceFeedbackLink()
	records := []HistoryRecord{
		{RunID: "a|b", Tree: "c", Outcome: "accepted", ProblemKey: "x|y", ProposalID: "z"},
		{RunID: "a", Tree: "b|c", Outcome: "reject", ProblemKey: "x", ProposalID: "y|z"},
		{RunID: "a|b", Tree: "d", Outcome: "reported", ProblemKey: "x", ProposalID: "p"},
		{RunID: "other", Tree: "c", Outcome: "claimed", ProblemKey: "x", ProposalID: "p"},
		{RunID: "a|b", Tree: "c", Outcome: "unknown", ProblemKey: "different"},
		{RunID: "a|b", Tree: "c", Outcome: "reported", ProblemKey: "different"},
		{RunID: "", Tree: "", Outcome: "withdraw"},
		{RunID: "", Tree: "", Outcome: "withdraw"},
	}
	if !reflect.DeepEqual(k.Get("missing", "missing"), ref.Get("missing", "missing")) {
		t.Fatal("empty Get")
	}
	for _, r := range records {
		checkFeedbackAdd(t, k, ref, r)
	}
	for i := 0; i < 1200; i++ {
		r := testFeedbackRecord(i)
		checkFeedbackAdd(t, k, ref, r)
		if i%7 == 0 {
			r.ProblemKey = "different"
			checkFeedbackAdd(t, k, ref, r)
		}
	}
	for _, keys := range [][2]string{{"x|y", "z"}, {"x", "y|z"}, {"x", "p"}, {"problem-2", "proposal-3"}, {"missing", "missing"}} {
		got, want := k.Get(keys[0], keys[1]), ref.Get(keys[0], keys[1])
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(HistoryByOutcome(got, "reported"), HistoryByOutcome(want, "reported")) || CountOutcome(got, "reported") != CountOutcome(want, "reported") || IsAccepted(got) != IsAccepted(want) {
			t.Fatal("Get or outcome mismatch")
		}
		if len(got) > 0 {
			got[0].Outcome = "changed"
			if !reflect.DeepEqual(k.Get(keys[0], keys[1]), want) {
				t.Fatal("caller mutated stored record")
			}
		}
	}
}
func TestFeedbackLinkShallowCopyLegacyDuplicateCheck(t *testing.T) {
	k, ref := New(), newReferenceFeedbackLink()
	for i := 0; i < 3; i++ {
		checkFeedbackAdd(t, k, ref, testFeedbackRecord(i))
	}
	// Guarantee spare shared backing capacity so append through one shallow copy
	// can overwrite the sibling's last record as it could in the original type.
	old := make([]HistoryRecord, len(k.records), len(k.records)+8)
	copy(old, k.records)
	k.records = old
	oldRef := make([]HistoryRecord, len(ref.records), len(ref.records)+8)
	copy(oldRef, ref.records)
	ref.records = oldRef
	sibling, siblingRef := *k, *ref
	a, b := testFeedbackRecord(100), testFeedbackRecord(101)
	checkFeedbackAdd(t, k, ref, a)
	checkFeedbackAdd(t, &sibling, &siblingRef, b)
	// Original's record at that shared slot is now b, so a must be accepted.
	checkFeedbackAdd(t, k, ref, a)
	checkFeedbackAdd(t, k, ref, b)
	checkFeedbackAdd(t, &sibling, &siblingRef, b)
	checkFeedbackAdd(t, &sibling, &siblingRef, testFeedbackRecord(102))
}
func TestFeedbackLinkZeroValueBaseline(t *testing.T) {
	var k KILFeedbackLink
	var ref referenceFeedbackLink
	if !reflect.DeepEqual(k.Get("p", "q"), ref.Get("p", "q")) {
		t.Fatal("zero Get")
	}
	r := testFeedbackRecord(1)
	r.Outcome = "unknown"
	checkFeedbackAdd(t, &k, &ref, r)
	// The legacy valid zero-value Add panics on nil idx; preserve this behavior
	// in the optimization rather than expanding the zero-value contract.
	r.Outcome = "accepted"
	panics := func(fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Error("expected legacy nil-map panic")
			}
		}()
		fn()
	}
	panics(func() { _ = ref.Add(r) })
	panics(func() { _ = k.Add(r) })
}

var feedbackBenchmarkSink *KILFeedbackLink

func BenchmarkKILFeedbackLinkAppend(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		for _, duplicate := range []bool{false, true} {
			name := fmt.Sprintf("%d/unique", n)
			if duplicate {
				name = fmt.Sprintf("%d/with_duplicates", n)
			}
			b.Run(name, func(b *testing.B) {
				records := make([]HistoryRecord, 0, n+n/10)
				for i := 0; i < n; i++ {
					r := testFeedbackRecord(i)
					records = append(records, r)
					if duplicate && i%10 == 0 {
						records = append(records, r)
					}
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					k := New()
					for _, r := range records {
						_ = k.Add(r)
					}
					if len(k.records) != n {
						b.Fatalf("got %d records want %d", len(k.records), n)
					}
					feedbackBenchmarkSink = k
				}
			})
		}
	}
}

func TestFeedbackRestoreThenAppend(t *testing.T) {
	k := New()
	a, b := testFeedbackRecord(1), testFeedbackRecord(2)
	if err := k.Add(a); err != nil {
		t.Fatal(err)
	}
	saved := *k
	if err := k.Add(b); err != nil {
		t.Fatal(err)
	}
	*k = saved
	if err := k.Add(b); err != nil {
		t.Fatal(err)
	}
	if err := k.Add(b); err == nil {
		t.Fatal("expected error")
	}
	if err := k.Add(a); err == nil {
		t.Fatal("expected error")
	}
}
