package ktb

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"strings"

	"testing"
)

func TestHashDeterministic(t *testing.T) {
	r1 := NewTreeRecord([]string{"b", "a", "c", "a"})
	r2 := NewTreeRecord([]string{"a", "b", "c"})
	if h1 := r1.Hash(); h1 != r2.Hash() {
		t.Fatalf("hashes differ: %s vs %s", h1, r2.Hash())
	}
}

func TestDiffWorks(t *testing.T) {
	t1 := NewTreeRecord([]string{"a", "b", "c"})
	t2 := NewTreeRecord([]string{"b", "c", "d"})
	diff := t1.Diff(t2)
	expected := []string{"-a", "+d"}
	if len(diff) != len(expected) {
		t.Fatalf("diff length %d, expected %d", len(diff), len(expected))
	}
	for i, exp := range expected {
		if diff[i] != exp {
			t.Fatalf("diff element %d: got %s, want %s", i, diff[i], exp)
		}
	}
}

func TestDiffEmpty(t *testing.T) {
	t1 := NewTreeRecord([]string{})
	t2 := NewTreeRecord([]string{"x"})
	diff := t1.Diff(t2)
	if len(diff) != 1 || diff[0] != "+x" {
		t.Fatalf("diff expected [+x], got %v", diff)
	}
}

func TestHash160Reference(t *testing.T) {
	rng := rand.New(rand.NewSource(21))
	list := [][]string{nil, {}, {"a"}, {"b", "a", "a", "π", "\x00", ""}, {strings.Repeat("x", 1<<16)}}
	list = append(list, []string{strings.Repeat("x", 4095), "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", strings.Repeat("y", 10000)})
	for n := 0; n < 40; n++ {
		var v []string
		for i := 0; i < n; i++ {
			v = append(v, fmt.Sprint(rng.Int()))
		}
		list = append(list, v)
	}
	for _, v := range list {
		r := TreeRecord{Paths: v}
		if r.Hash() != fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(v, "\x00")))) {
			t.Fatal(len(v))
		}
		if len(v) > 0 {
			old := r.Hash()
			r.Paths[0] += "!"
			if r.Hash() == old {
				t.Fatal("stale")
			}
		}
	}
}
func BenchmarkTree160(b *testing.B) {
	for _, n := range []int{1, 100, 1000, 10000} {
		for _, w := range []int{8, 256} {
			v := make([]string, n)
			for i := range v {
				v[i] = fmt.Sprintf("%0*d", w, i)
			}
			r := NewTreeRecord(v)
			b.Run(fmt.Sprintf("%d/%d", n, w), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					r.Hash()
				}
			})
		}
	}
}
