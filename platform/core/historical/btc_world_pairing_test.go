package historical

import (
	"reflect"
	"testing"
)

func TestGenerateFixturesCount(t *testing.T) {
	candidates := []string{"BTC01", "BTC02", "BTC03", "BTC04", "BTC05", "BTC06"}
	controls := []string{"C01", "C02", "C03"}
	worlds := []string{"W0", "W1", "W2", "W3", "W4", "W5", "W6", "W7"}
	fixtures, err := GenerateFixtures(candidates, controls, worlds)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 72
	if len(fixtures) != expected {
		t.Fatalf("expected %d fixtures, got %d", expected, len(fixtures))
	}
	// Ensure all fixtures are unique by stringifying
	seen := make(map[string]struct{})
	for _, f := range fixtures {
		key := f.WorldID + ":" + f.OwnID
		if _, ok := seen[key]; ok {
			t.Fatalf("duplicate fixture detected for %s", key)
		}
		seen[key] = struct{}{}
	}
}

func TestGenerateFixturesReorderedCandidates(t *testing.T) {
	baseCand := []string{"BTC01", "BTC02", "BTC03", "BTC04", "BTC05", "BTC06"}
	shuffledCand := []string{"BTC04", "BTC01", "BTC03", "BTC06", "BTC02", "BTC05"}
	controls := []string{"C01", "C02", "C03"}
	worlds := []string{"W0", "W1", "W2", "W3", "W4", "W5", "W6", "W7"}

	f1, _ := GenerateFixtures(baseCand, controls, worlds)
	f2, _ := GenerateFixtures(shuffledCand, controls, worlds)

	if !reflect.DeepEqual(f1, f2) {
		t.Fatalf("fixtures differ when candidates reordered")
	}
}

func TestDuplicateControlError(t *testing.T) {
	cand := []string{"BTC01", "BTC02"}
	dupCtrl := []string{"C01", "C01"}
	worlds := []string{"W0"}
	if _, err := GenerateFixtures(cand, dupCtrl, worlds); err == nil {
		t.Fatal("expected error for duplicate control, got nil")
	}
}

func TestN1Rejected(t *testing.T) {
	cand := []string{"BTC01"}
	ctrl := []string{"C01", "C02"}
	worlds := []string{"W0"}
	if _, err := GenerateFixtures(cand, ctrl, worlds); err == nil {
		t.Fatal("expected error for N=1 candidate, got nil")
	}
	cand = []string{"BTC01", "BTC02"}
	ctrl = []string{"C01"}
	if _, err := GenerateFixtures(cand, ctrl, worlds); err == nil {
		t.Fatal("expected error for N=1 control, got nil")
	}
}

func TestSnapshotDeterministic(t *testing.T) {
	cand := []string{"BTC01", "BTC02"}
	ctrl := []string{"C01", "C02"}
	worlds := []string{"W0"}
	fixtures, _ := GenerateFixtures(cand, ctrl, worlds)

	// For BTC01, rivals should be ["BTC02"]
	var btc01 Fixture
	for _, f := range fixtures {
		if f.OwnID == "BTC01" {
			btc01 = f
			break
		}
	}
	if len(btc01.RivalIDs) != 1 || btc01.RivalIDs[0] != "BTC02" {
		t.Fatalf("unexpected rivals for BTC01: %v", btc01.RivalIDs)
	}
	if btc01.RivalSnapshot != "[\"BTC02\"]" {
		t.Fatalf("unexpected snapshot %s", btc01.RivalSnapshot)
	}
}
