package historical

import (
	"math"
	"strings"
	"testing"
)

func TestShards215(t *testing.T) {
	p := SeedPlan{"run", strings.Repeat("a", 64), 0, math.MaxInt64}
	a, b := SeedShard{p, "a", true}, SeedShard{p, "b", false}
	a.End = 2
	b.Start = 2
	v := []SeedShard{b, a}
	r := CheckSeedShards(p, v)
	if !r.Complete || r.AllSucceeded || r.Successful != 2 || v[0] != b {
		t.Fatal(r)
	}
	if CheckSeedShards(p, v[:1]).Missing != 2 || CheckSeedShards(p, nil).Complete {
		t.Fatal("gap")
	}
	b.Start--
	if !CheckSeedShards(p, []SeedShard{a, b}).Overlap {
		t.Fatal("overlap")
	}
	b.Start = 2
	b.ID = "a"
	if !CheckSeedShards(p, []SeedShard{a, b}).Invalid {
		t.Fatal("duplicate")
	}
}
