package historical

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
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

func originalGenerateFixtures(candidates []string, controls []string, worlds []string) ([]Fixture, error) {
	// Basic validation
	if len(candidates) < 2 {
		return nil, errors.New("at least two candidates required")
	}
	if len(controls) < 2 {
		return nil, errors.New("at least two controls required")
	}

	// Detect duplicates
	seen := make(map[string]struct{})
	for _, id := range candidates {
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("duplicate candidate id: %s", id)
		}
		seen[id] = struct{}{}
	}
	seen = make(map[string]struct{})
	for _, id := range controls {
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("duplicate control id: %s", id)
		}
		seen[id] = struct{}{}
	}

	// Sort to guarantee determinism
	sort.Strings(candidates)
	sort.Strings(controls)
	sort.Strings(worlds)

	const capital = 100000.0
	fixtures := make([]Fixture, 0, len(worlds)*(len(candidates)+len(controls)))

	for wIdx, wID := range worlds {
		seed := int64(wIdx * 1000)
		riskID := fmt.Sprintf("risk%s", wID)
		costID := fmt.Sprintf("cost%s", wID)

		// Candidate fixtures
		for _, cand := range candidates {
			rivals := make([]string, 0, len(candidates)-1)
			for _, other := range candidates {
				if other != cand {
					rivals = append(rivals, other)
				}
			}
			sort.Strings(rivals)
			snapshotBytes, _ := json.Marshal(rivals)
			snapshot := string(snapshotBytes)
			fixtures = append(fixtures, Fixture{
				WorldID:       wID,
				OwnID:         cand,
				RivalIDs:      rivals,
				Capital:       capital,
				RivalSnapshot: snapshot,
				ExogenousSeed: seed,
				RiskID:        riskID,
				CostID:        costID,
			})
		}
		// Control fixtures
		for _, ctrl := range controls {
			rivals := make([]string, 0, len(controls)-1)
			for _, other := range controls {
				if other != ctrl {
					rivals = append(rivals, other)
				}
			}
			sort.Strings(rivals)
			snapshotBytes, _ := json.Marshal(rivals)
			snapshot := string(snapshotBytes)
			fixtures = append(fixtures, Fixture{
				WorldID:       wID,
				OwnID:         ctrl,
				RivalIDs:      rivals,
				Capital:       capital,
				RivalSnapshot: snapshot,
				ExogenousSeed: seed,
				RiskID:        riskID,
				CostID:        costID,
			})
		}
	}

	return fixtures, nil
}

func TestGenerateFixturesReference(t *testing.T) {
	cases := []struct{ c, d, w []string }{
		{[]string{"Z", "A", "B"}, []string{"B", "A"}, []string{"w2", "w1", "w2"}},
		{[]string{"z", "a"}, []string{"y", "x"}, nil},
		{[]string{"a", "a"}, []string{"x", "y"}, []string{"w"}},
		{[]string{"a", "b"}, []string{"x", "x"}, []string{"w"}},
		{[]string{"a"}, []string{"x", "x"}, nil},
		{[]string{"a", "b"}, []string{"x"}, nil},
	}
	for _, tc := range cases {
		c := append([]string(nil), tc.c...)
		d := append([]string(nil), tc.d...)
		w := append([]string(nil), tc.w...)
		oc := append([]string(nil), c...)
		od := append([]string(nil), d...)
		ow := append([]string(nil), w...)
		want, we := originalGenerateFixtures(oc, od, ow)
		got, ge := GenerateFixtures(c, d, w)
		if !reflect.DeepEqual(want, got) || fmt.Sprint(we) != fmt.Sprint(ge) || !reflect.DeepEqual(c, oc) || !reflect.DeepEqual(d, od) || !reflect.DeepEqual(w, ow) {
			t.Fatalf("mismatch got=%v %v want=%v %v", got, ge, want, we)
		}
		if len(got) > 1 {
			got[0].RivalIDs[0] = "changed"
			want[0].RivalIDs[0] = "changed"
			if !reflect.DeepEqual(got, want) {
				t.Fatal("rival slice aliases another fixture")
			}
		}
	}
}

var fixturesBenchResult []Fixture

func BenchmarkGenerateFixturesWorlds(b *testing.B) {
	for _, n := range []int{8, 64} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			cs := []string{"c6", "c3", "c1", "c5", "c4", "c2"}
			ds := []string{"d3", "d1", "d2"}
			ws := make([]string, n)
			for i := range ws {
				ws[i] = fmt.Sprintf("w%03d", n-i)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v, e := GenerateFixtures(append([]string(nil), cs...), append([]string(nil), ds...), append([]string(nil), ws...))
				if e != nil {
					b.Fatal(e)
				}
				fixturesBenchResult = v
			}
		})
	}
}
