package historical

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

const T900x215testHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func T900x215shard(id string, start, end int64, outcome string) T900x215Shard {
	return T900x215Shard{ID: id, Experiment: "exp", ConfigHash: T900x215testHash, Start: start, End: end, Outcome: outcome}
}

func TestT900x215ValidateShardManifestExactAndShuffled(t *testing.T) {
	shards := []T900x215Shard{T900x215shard("c", 80, 100, "success"), T900x215shard("a", 0, 30, "success"), T900x215shard("b", 30, 80, "success")}
	cp := append([]T900x215Shard(nil), shards...)
	res, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, shards)
	if err != nil || !res.Complete || !res.AllSuccessful || res.Expected != 100 || res.Covered != 100 || res.Missing != 0 || res.Status != "COMPLETE" {
		t.Fatalf("exact manifest wrong: %+v err=%v", res, err)
	}
	for i := range shards {
		if shards[i] != cp[i] {
			t.Fatal("input mutated")
		}
	}
}

func TestT900x215ValidateShardManifestGapsAndOutcomes(t *testing.T) {
	gap, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, []T900x215Shard{T900x215shard("a", 0, 20, "success"), T900x215shard("c", 50, 100, "success")})
	if err != nil || gap.Complete || gap.Missing != 30 || gap.Covered != 70 {
		t.Fatalf("gap wrong: %+v err=%v", gap, err)
	}
	missingStart, _ := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, []T900x215Shard{T900x215shard("b", 30, 100, "success")})
	if missingStart.Missing != 30 || missingStart.Complete {
		t.Fatalf("missing start wrong: %+v", missingStart)
	}
	missingEnd, _ := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, []T900x215Shard{T900x215shard("a", 0, 60, "success")})
	if missingEnd.Missing != 40 || missingEnd.Complete {
		t.Fatalf("missing end wrong: %+v", missingEnd)
	}
	failed, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, []T900x215Shard{T900x215shard("a", 0, 50, "failed"), T900x215shard("b", 50, 100, "success")})
	if err != nil || !failed.Complete || failed.AllSuccessful || failed.Failed != 1 || failed.Status != "INCOMPLETE_OUTCOMES" {
		t.Fatalf("failed shard handling wrong: %+v err=%v", failed, err)
	}
}

func TestT900x215ValidateShardManifestRejectsInvalid(t *testing.T) {
	cases := [][]T900x215Shard{
		{T900x215shard("a", 0, 50, "success"), T900x215shard("a", 50, 100, "success")},
		{T900x215shard("a", 0, 60, "success"), T900x215shard("b", 50, 100, "success")},
		{T900x215shard("a", 0, 110, "success")},
		{T900x215shard("a", 30, 30, "success")},
	}
	for i, shards := range cases {
		if _, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, shards); err == nil {
			t.Fatalf("case %d should reject", i)
		}
	}
	if _, err := T900x215ValidateShardManifest("other", T900x215testHash, 0, 100, []T900x215Shard{T900x215shard("a", 0, 100, "success")}); err == nil {
		t.Fatal("experiment mismatch must reject")
	}
	badCfg := T900x215shard("a", 0, 100, "success")
	badCfg.ConfigHash = "bad"
	if _, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, []T900x215Shard{badCfg}); err == nil {
		t.Fatal("bad config hash must reject")
	}
	if r, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, nil); err != nil || r.Status != "INCOMPLETE_COVERAGE" || r.Expected != 100 || r.Missing != 100 || r.Complete {
		t.Fatal("empty shards must remain incomplete", r, err)
	}
	huge := []T900x215Shard{T900x215shard("a", 0, 1<<61, "success"), T900x215shard("b", 1<<61, 1<<62, "success")}
	res, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 1<<62, huge)
	if err != nil || !res.Complete || res.Expected != 1<<62 {
		t.Fatalf("bounded huge range wrong: %+v err=%v", res, err)
	}
	if !strings.Contains(res.Status, "COMPLETE") {
		t.Fatal("unexpected status")
	}
}

func TestT900x215DeterministicOverlapUnionAndNoAttribution(t *testing.T) {
	shards := []T900x215Shard{T900x215shard("a", 2, 5, "success"), T900x215shard("b", 2, 7, "failed"), T900x215shard("c", 3, 4, "pending"), T900x215shard("d", 8, 9, "success")}
	original := append([]T900x215Shard(nil), shards...)
	a, e := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 10, shards)
	if e == nil || a.Status != "INVALID" || !a.Overlap || !a.CoverageDefined || a.OutcomesDefined || a.Covered != 6 || a.Missing != 4 || a.Expected != 10 || a.SuccessfulSeeds != 0 || a.FailedSeeds != 0 || a.PendingSeeds != 0 || a.Failed != 0 || a.Pending != 0 || a.Complete || a.AllSuccessful || !reflect.DeepEqual(shards, original) {
		t.Fatal(a, e)
	}
	for i, j := 0, len(shards)-1; i < j; i, j = i+1, j-1 {
		shards[i], shards[j] = shards[j], shards[i]
	}
	b, e := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 10, shards)
	if e == nil || a != b {
		t.Fatal(a, b, e)
	}
	shards = []T900x215Shard{T900x215shard("a", 0, 10, "success"), T900x215shard("b", 2, 3, "failed")}
	r, e := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 10, shards)
	if e == nil || r.Covered != 10 || r.Missing != 0 || r.Complete || r.OutcomesDefined {
		t.Fatal(r, e)
	}
}
func TestT900x215SeparateSeedOutcomesAndInvalidShape(t *testing.T) {
	shards := []T900x215Shard{T900x215shard("a", 1, 3, "success"), T900x215shard("b", 3, 8, "failed"), T900x215shard("c", 9, 10, "pending")}
	r, e := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 10, shards)
	if e != nil || !r.CoverageDefined || !r.OutcomesDefined || r.Covered != 8 || r.Missing != 2 || r.SuccessfulSeeds != 2 || r.FailedSeeds != 5 || r.PendingSeeds != 1 || r.Failed != 1 || r.Pending != 1 || r.Complete || r.AllSuccessful {
		t.Fatal(r, e)
	}
	shards[2].ID = " "
	r, e = T900x215ValidateShardManifest("exp", T900x215testHash, 0, 10, shards)
	if e == nil || r.CoverageDefined || r.OutcomesDefined || r.Covered != 0 || r.SuccessfulSeeds != 0 {
		t.Fatal(r, e)
	}
	for _, h := range []string{strings.Repeat("A", 64), strings.Repeat("0", 64), "bad"} {
		if _, e := T900x215ValidateShardManifest("exp", h, 0, 10, nil); e == nil {
			t.Fatal("invalid hash", h)
		}
	}
	for _, bounds := range [][2]int64{{-1, 1}, {1, 1}, {2, 1}, {0, math.MaxInt64}} {
		if _, e := T900x215ValidateShardManifest("exp", T900x215testHash, bounds[0], bounds[1], nil); e == nil {
			t.Fatal(bounds)
		}
	}
	if _, e := T900x215ValidateShardManifest(" exp", T900x215testHash, 0, 10, nil); e == nil {
		t.Fatal("blank/padded identity")
	}
}
func TestT900x215IndependentSmallUnion(t *testing.T) {
	for seed := 0; seed < 128; seed++ {
		counts := [32]int{}
		outcomes := [32]string{}
		shards := []T900x215Shard{}
		for i := 0; i < 7; i++ {
			a := (seed*13 + i*i*3 + i*7) % 30
			b := a + 1 + (seed+i)%3
			s := T900x215shard(string(rune('a'+i)), int64(a), int64(b), []string{"success", "failed", "pending"}[(seed+i)%3])
			shards = append(shards, s)
			for j := a; j < b; j++ {
				counts[j]++
				outcomes[j] = s.Outcome
			}
		}
		covered, success, failed, pending := 0, 0, 0, 0
		overlap := false
		for i, c := range counts {
			if c > 0 {
				covered++
				switch outcomes[i] {
				case "success":
					success++
				case "failed":
					failed++
				case "pending":
					pending++
				}
			}
			if c > 1 {
				overlap = true
			}
		}
		r, e := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 32, shards)
		if r.Covered != int64(covered) || r.Missing != int64(32-covered) || r.Overlap != overlap || r.CoverageDefined != true || (e != nil) != overlap {
			t.Fatal(seed, r, e)
		}
		if overlap {
			if r.OutcomesDefined || r.SuccessfulSeeds != 0 || r.FailedSeeds != 0 || r.PendingSeeds != 0 {
				t.Fatal(seed, r)
			}
		} else if !r.OutcomesDefined || r.SuccessfulSeeds != int64(success) || r.FailedSeeds != int64(failed) || r.PendingSeeds != int64(pending) {
			t.Fatal(seed, r)
		}
	}
}
