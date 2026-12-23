package ktb

import (
	"testing"
	"time"
)

func TestNewKILFindingRecord(t *testing.T) {
	now := time.Now().Add(-time.Minute)
	tests := []struct {
		name    string
		input   KILFindingInput
		wantErr bool
	}{
		{
			name: "valid record",
			input: KILFindingInput{
				ID:              "id1",
				Source:          "source1",
				System:          "systemA",
				Module:          "moduleX",
				Version:         "v1.0",
				SymptomCode:     "E001",
				Window:          "2026-01-01T00:00:00Z",
				Expected:        "ok",
				Actual:          "ok",
				EvidenceSummary: "all good",
				ReceiptTime:     now,
				Visibility:      "public",
			},
			wantErr: false,
		},
		{
			name: "empty version",
			input: KILFindingInput{
				ID:              "id2",
				Source:          "source1",
				System:          "systemA",
				Module:          "moduleX",
				Version:         "",
				SymptomCode:     "E002",
				Window:          "2026-01-01T00:00:00Z",
				Expected:        "ok",
				Actual:          "ok",
				EvidenceSummary: "ok",
				ReceiptTime:     now,
				Visibility:      "public",
			},
			wantErr: true,
		},
		{
			name: "future receipt time",
			input: KILFindingInput{
				ID:              "id3",
				Source:          "source1",
				System:          "systemA",
				Module:          "moduleX",
				Version:         "v1.0",
				SymptomCode:     "E003",
				Window:          "2026-01-01T00:00:00Z",
				Expected:        "ok",
				Actual:          "ok",
				EvidenceSummary: "ok",
				ReceiptTime:     time.Now().Add(10 * time.Minute),
				Visibility:      "public",
			},
			wantErr: true,
		},
		{
			name: "evidence contains key",
			input: KILFindingInput{
				ID:              "id4",
				Source:          "source1",
				System:          "systemA",
				Module:          "moduleX",
				Version:         "v1.0",
				SymptomCode:     "E004",
				Window:          "2026-01-01T00:00:00Z",
				Expected:        "ok",
				Actual:          "ok",
				EvidenceSummary: "contains a secret key",
				ReceiptTime:     now,
				Visibility:      "public",
			},
			wantErr: true,
		},
		{
			name: "evidence contains sealed",
			input: KILFindingInput{
				ID:              "id5",
				Source:          "source1",
				System:          "systemA",
				Module:          "moduleX",
				Version:         "v1.0",
				SymptomCode:     "E005",
				Window:          "2026-01-01T00:00:00Z",
				Expected:        "ok",
				Actual:          "ok",
				EvidenceSummary: "sealed data",
				ReceiptTime:     now,
				Visibility:      "public",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec, err := NewKILFindingRecord(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
			if err == nil && rec == nil {
				t.Fatalf("records is nil but no error")
			}
			// In the valid case, verify fields match input.
			if !tc.wantErr {
				if rec.ID != tc.input.ID ||
					rec.Source != tc.input.Source ||
					rec.System != tc.input.System ||
					rec.Module != tc.input.Module ||
					rec.Version != tc.input.Version ||
					rec.SymptomCode != tc.input.SymptomCode ||
					rec.Window != tc.input.Window ||
					rec.Expected != tc.input.Expected ||
					rec.Actual != tc.input.Actual ||
					rec.EvidenceSummary != tc.input.EvidenceSummary ||
					rec.Visibility != tc.input.Visibility {
					t.Fatalf("fields do not match input")
				}
			}
		})
	}
}

func TestKILFindingRecordEquality(t *testing.T) {
	now := time.Now().Add(-time.Minute)
	input := KILFindingInput{
		ID:              "id123",
		Source:          "source",
		System:          "sys",
		Module:          "mod",
		Version:         "v1",
		SymptomCode:     "E01",
		Window:          "win",
		Expected:        "exp",
		Actual:          "act",
		EvidenceSummary: "summary",
		ReceiptTime:     now,
		Visibility:      "public",
	}
	rec1, err := NewKILFindingRecord(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rec2, err := NewKILFindingRecord(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rec1.Equal(rec2) {
		t.Fatalf("equal records considered not equal")
	}
}
