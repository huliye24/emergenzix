package historical

import (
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
	if _, err := T900x215ValidateShardManifest("exp", T900x215testHash, 0, 100, nil); err == nil {
		t.Fatal("empty shards must reject")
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
