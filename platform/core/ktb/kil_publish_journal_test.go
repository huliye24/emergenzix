package ktb

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestPublishJournalNormalFlow(t *testing.T) {
	payload := []byte("sample card payload")
	j, err := NewJournal("op-123", "card-001", payload, 5)
	if err != nil {
		t.Fatalf("unexpected error creating journal: %v", err)
	}

	// State should be Unknown initially
	if s := j.State(); s != Unknown {
		t.Fatalf("expected state Unknown, got %v", s)
	}

	// Prepare
	if err := j.Prepare(); err != nil {
		t.Fatalf("failed Prepare: %v", err)
	}
	if s := j.State(); s != Prepared {
		t.Fatalf("expected state Prepared, got %v", s)
	}

	// ShowCard
	if err := j.ShowCard(); err != nil {
		t.Fatalf("failed ShowCard: %v", err)
	}
	if s := j.State(); s != CardVisible {
		t.Fatalf("expected state CardVisible, got %v", s)
	}

	// ShowBoard
	if err := j.ShowBoard(); err != nil {
		t.Fatalf("failed ShowBoard: %v", err)
	}
	if s := j.State(); s != BoardVisible {
		t.Fatalf("expected state BoardVisible, got %v", s)
	}

	// Ack
	if err := j.Ack(); err != nil {
		t.Fatalf("failed Ack: %v", err)
	}
	if s := j.State(); s != Acked {
		t.Fatalf("expected state Acked, got %v", s)
	}

	// Validate digest double SHA256
	h1 := sha256.Sum256(payload)
	h2 := sha256.Sum256(h1[:])
	expected := hex.EncodeToString(h2[:])
	if got := j.Digest(); got != expected {
		t.Fatalf("digest mismatch: got %s, want %s", got, expected)
	}
}

func TestPublishJournalInvalidTrans(t *testing.T) {
	payload := []byte("abc")
	j, _ := NewJournal("op1", "card1", payload, 1)

	tests := []struct {
		name    string
		action  func() error
		wantErr string
	}{
		{"ShowCard before Prepare", j.ShowCard, "showCard requires state Prepared"},
		{"ShowBoard before Prepare", j.ShowBoard, "showBoard requires state CardVisible"},
		{"Ack before Prepare", j.Ack, "ack requires state BoardVisible"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.action()
			if err == nil || !contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestPrepareCalledOnce(t *testing.T) {
	payload := []byte("data")
	j, _ := NewJournal("opX", "cardX", payload, 1)
	if err := j.Prepare(); err != nil {
		t.Fatalf("first Prepare failed: %v", err)
	}
	if err := j.Prepare(); err == nil {
		t.Fatalf("second Prepare should have failed, but succeeded")
	}
}

func contains(s, substr string) bool {
	return bytes.Contains([]byte(s), []byte(substr))
}
