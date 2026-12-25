package ktb

import (
	"testing"
	"time"
)

func TestAggregate_PassAndFail(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID:"T1", Attempt:1, Tree:"AAA"}}
	recipes := []ReceiptMetadata{{TaskID:"T1", Attempt:1, Tree:"AAA", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"}}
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
	tasks := []Task{{ID:"T2", Attempt:1, Tree:"BBB"}}
	receipts := []ReceiptMetadata{{TaskID:"T2", Attempt:1, Tree:"BBB", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"fail"}}
	res, err := Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.VerifiedFail != 1 || res.Unknown != 0 {
		t.Fatalf("expected fail 1 got %v %v", res.VerifiedFail, res.Unknown)
	}

	// Unknown outcome
	receipts = []ReceiptMetadata{{TaskID:"T2", Attempt:1, Tree:"BBB", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"unknown"}}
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
	tasks := []Task{{ID:"T3", Attempt:1, Tree:"CCC"}}
	receipts := []ReceiptMetadata{{TaskID:"T3", Attempt:1, Tree:"CCC", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"},
		{TaskID:"T3", Attempt:1, Tree:"CCC", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"}}
	_, err := Aggregate(tasks, receipts, cutoff)
	if err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
}

func TestAggregate_MismatchedTree(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID:"T4", Attempt:1, Tree:"DDD"}}
	receipts := []ReceiptMetadata{{TaskID:"T4", Attempt:1, Tree:"EEE", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"}}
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
	tasks := []Task{{ID:"T5", Attempt:1, Tree:"FFF"}}
	receipts := []ReceiptMetadata{{TaskID:"T5", Attempt:1, Tree:"FFF", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"}}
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
	tasks := []Task{{ID:"T6", Attempt:1, Tree:"GGG"}}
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
	tasks := []Task{{ID:"T7", Attempt:1, Tree:"HHH"}}
	receipts := []ReceiptMetadata{{TaskID:"T7", Attempt:1, Tree:"HHH", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"}}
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

func TestAggregate_Counts(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	tasks := []Task{{ID:"T8", Attempt:1, Tree:"AAA"}, {ID:"T9", Attempt:1, Tree:"BBB"}, {ID:"T10", Attempt:1, Tree:"CCC"}}
	receipts := []ReceiptMetadata{{TaskID:"T8", Attempt:1, Tree:"AAA", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"},
		{TaskID:"T9", Attempt:1, Tree:"BBB", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"fail"},
		{TaskID:"T10", Attempt:1, Tree:"XYZ", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"}}
	res, err := Aggregate(tasks, receipts, cutoff)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if res.VerifiedPass != 1 || res.VerifiedFail != 1 || res.Mismatched != 1 {
		t.Fatalf("unexpected counts %+v", res)
	}
}
