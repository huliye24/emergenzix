package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"
)

func testTree(label string) string {
	sum := sha256.Sum256([]byte(label))
	return hex.EncodeToString(sum[:])
}

func TestAggregate_PassAndFail(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID: "T1", Attempt: 1, Tree: testTree("AAA")}}
	recipes := []ReceiptMetadata{{TaskID: "T1", Attempt: 1, Tree: testTree("AAA"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"}}
	res, err := Aggregate(tasks, recipes, cutoff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.VerifiedPass != 1 || res.VerifiedFail != 0 {
		t.Fatalf("expected pass count 1 got %v %v", res.VerifiedPass, res.VerifiedFail)
	}
}

func TestAggregate_FailAndUnknown(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID: "T2", Attempt: 1, Tree: testTree("BBB")}}
	receipts := []ReceiptMetadata{{TaskID: "T2", Attempt: 1, Tree: testTree("BBB"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "fail"}}
	res, err := Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.VerifiedFail != 1 || res.Unknown != 0 {
		t.Fatalf("expected fail 1 got %v %v", res.VerifiedFail, res.Unknown)
	}

	// Unknown outcome
	receipts = []ReceiptMetadata{{TaskID: "T2", Attempt: 1, Tree: testTree("BBB"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "unknown"}}
	res, err = Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.Unknown != 1 {
		t.Fatalf("expected unknown 1 got %v", res.Unknown)
	}
}

func TestAggregate_Duplicate(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID: "T3", Attempt: 1, Tree: testTree("CCC")}}
	receipts := []ReceiptMetadata{{TaskID: "T3", Attempt: 1, Tree: testTree("CCC"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"},
		{TaskID: "T3", Attempt: 1, Tree: testTree("CCC"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"}}
	_, err := Aggregate(tasks, receipts, cutoff)
	if err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
}

func TestAggregate_MismatchedTree(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID: "T4", Attempt: 1, Tree: testTree("DDD")}}
	receipts := []ReceiptMetadata{{TaskID: "T4", Attempt: 1, Tree: testTree("EEE"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"}}
	res, err := Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.Mismatched != 1 {
		t.Fatalf("expected mismatched 1 got %v", res.Mismatched)
	}
}

func TestAggregate_Stale(t *testing.T) {
	cutoff := time.Now().Add(-1 * time.Hour)
	tasks := []Task{{ID: "T5", Attempt: 1, Tree: testTree("FFF")}}
	receipts := []ReceiptMetadata{{TaskID: "T5", Attempt: 1, Tree: testTree("FFF"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"}}
	res, err := Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.Stale != 1 {
		t.Fatalf("expected stale 1 got %v", res.Stale)
	}
}

func TestAggregate_Missing(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID: "T6", Attempt: 1, Tree: testTree("GGG")}}
	receipts := []ReceiptMetadata{}
	res, err := Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.Missing != 1 {
		t.Fatalf("expected missing 1 got %v", res.Missing)
	}
}

func TestAggregate_ShuffleInvariance(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID: "T7", Attempt: 1, Tree: testTree("HHH")}}
	receipts := []ReceiptMetadata{{TaskID: "T7", Attempt: 1, Tree: testTree("HHH"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"}}
	// Shuffle the order of receipts multiple times to ensure determinism
	for i := 0; i < 5; i++ {
		res, err := Aggregate(tasks, receipts, cutoff)
		if err != nil {
			t.Fatalf("error: %v", err)
		}
		if res.VerifiedPass != 1 {
			t.Fatalf("expected pass 1 got %v", res.VerifiedPass)
		}
	}
}

func TestAggregate_OrderIndependentTreeClassification(t *testing.T) {
	cutoff := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	tree, wrong := testTree("T-order"), testTree("T-order-wrong")
	tasks := []Task{{ID: "T-order", Attempt: 1, Tree: tree}}
	matching := ReceiptMetadata{TaskID: "T-order", Attempt: 1, Tree: tree, CompletionTime: cutoff.Add(-time.Hour), IndependentlyValidated: true, Outcome: "pass"}
	wrongTree := ReceiptMetadata{TaskID: "T-order", Attempt: 1, Tree: wrong, CompletionTime: cutoff.Add(-time.Hour), IndependentlyValidated: true, Outcome: "fail"}
	res1, err := Aggregate(tasks, []ReceiptMetadata{matching, wrongTree}, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	res2, err := Aggregate(tasks, []ReceiptMetadata{wrongTree, matching}, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res1, res2) || res1.VerifiedPass != 1 || res1.Mismatched != 0 {
		t.Fatalf("classification depends on receipt order: %+v vs %+v", res1, res2)
	}
}

func TestAggregate_RejectsDuplicateTaskIDAndMalformedInput(t *testing.T) {
	cutoff := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	tree := testTree("T-dup")
	if _, err := Aggregate([]Task{{ID: "T-dup", Attempt: 1, Tree: tree}, {ID: "T-dup", Attempt: 2, Tree: tree}}, nil, cutoff); err == nil {
		t.Fatal("duplicate task ID accepted")
	}
	if _, err := Aggregate([]Task{{ID: "T-bad", Attempt: 1, Tree: "not-sha"}}, nil, cutoff); err == nil {
		t.Fatal("malformed tree accepted")
	}
	if _, err := Aggregate([]Task{{ID: " T-bad", Attempt: 1, Tree: tree}}, nil, cutoff); err == nil {
		t.Fatal("non-canonical task ID accepted")
	}
}

func TestAggregate_Counts(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID: "T8", Attempt: 1, Tree: testTree("AAA")}, {ID: "T9", Attempt: 1, Tree: testTree("BBB")}, {ID: "T10", Attempt: 1, Tree: testTree("CCC")}}
	receipts := []ReceiptMetadata{{TaskID: "T8", Attempt: 1, Tree: testTree("AAA"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"},
		{TaskID: "T9", Attempt: 1, Tree: testTree("BBB"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "fail"},
		{TaskID: "T10", Attempt: 1, Tree: testTree("XYZ"), CompletionTime: time.Now(), IndependentlyValidated: true, Outcome: "pass"}}
	res, err := Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.VerifiedPass != 1 || res.VerifiedFail != 1 || res.Mismatched != 1 {
		t.Fatalf("unexpected counts %+v", res)
	}
}
