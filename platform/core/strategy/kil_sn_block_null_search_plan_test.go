package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func kILSN05TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kILSN05Fixture() KILSN05Plan {
	h := kILSN05TestSHA
	p := KILSN05Plan{"SYNTHETIC_DEVELOPMENT", "COMMON_ORDERED_BLOCK_PERMUTATION", "DECLARED", h("justification"), h("search"), h("selection"), 1, 10, 2, 1, 1, 30, []string{"A", "B"}, []string{"f", "g"}, nil, []KILSN05Seed{{"seed1", 99}, {"seed2", 77}}}
	for i := 0; i < 14; i++ {
		sp, reg := "DEVELOPMENT", "R1"
		if i >= 9 {
			sp = "SEALED"
		}
		if i >= 12 {
			sp = "DEVELOPMENT"
			reg = "R2"
		}
		p.Slots = append(p.Slots, KILSN05Slot{10 + int64(i*10), sp, reg})
	}
	return p
}
func TestKILSN05OrderedBlocksAndSplit(t *testing.T) {
	p := kILSN05Fixture()
	r, e := KILSN05Build(p, nil)
	if e != nil || r.Eligible != 4 || r.Excluded != 10 || r.Missing != 2 || r.InferentialValid || r.ActualVerified {
		t.Fatal(r, e)
	}
	for _, run := range r.Runs {
		m := run.Mapping
		if len(m) != 4 || m[0].Destination != 20 || m[1].Source-m[0].Source != 10 || m[3].Source-m[2].Source != 10 || m[0].Source == m[2].Source {
			t.Fatal(m)
		}
		for _, x := range m {
			if x.Source < 20 || x.Source > 60 {
				t.Fatal("split leak", x)
			}
		}
	}
	q, e := KILSN05Build(p, nil)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, r, e)
	}
}
func TestKILSN05ReceiptsAndUnknown(t *testing.T) {
	p := kILSN05Fixture()
	r, _ := KILSN05Build(p, nil)
	x := KILSN05Receipt{p.Seeds[0].ID, r.PlanSHA, r.Runs[0].MappingSHA, p.SearchSHA, p.SelectionSHA, "FAILED", p.Budget, 3}
	q, e := KILSN05Build(p, []KILSN05Receipt{x})
	if e != nil || q.Failed != 1 || q.Missing != 1 || q.Runs[0].Attempted != 3 {
		t.Fatal(q, e)
	}
	x.Budget++
	if _, e = KILSN05Build(p, []KILSN05Receipt{x}); e == nil {
		t.Fatal("budget")
	}
	p.Exchangeability = "UNKNOWN"
	p.JustificationSHA = ""
	q, e = KILSN05Build(p, nil)
	if e != nil || q.Status != "DESCRIPTIVE_ONLY" {
		t.Fatal(q, e)
	}
}
func TestKILSN05Invalid(t *testing.T) {
	p := kILSN05Fixture()
	p.Seeds[1].Value = p.Seeds[0].Value
	if q, e := KILSN05Build(p, nil); e == nil || !reflect.DeepEqual(q, KILSN05Report{}) {
		t.Fatal(q, e)
	}
}

func TestKILSN05ReviewerSeedAlias(t *testing.T) {
	p := kILSN05Fixture()
	p.Seeds[0].Value = 1
	p.Seeds[1].Value = 2147483648
	if q, e := KILSN05Build(p, nil); e == nil || !reflect.DeepEqual(q, KILSN05Report{}) {
		t.Errorf("alias seed pair accepted: %+v %v", q, e)
	}
}

func TestKILSN05ReviewerCoincidentMappings(t *testing.T) {
	p := kILSN05Fixture()
	p.Seeds = append(p.Seeds, KILSN05Seed{"third", 123})
	q, e := KILSN05Build(p, nil)
	if e != nil || q.UniqueMappings+q.RepeatedMappings != 3 || q.RepeatedMappings < 1 {
		t.Fatal(q, e)
	}
	for i, a := range q.Runs {
		for j, b := range q.Runs[:i] {
			if reflect.DeepEqual(a.Mapping, b.Mapping) && (a.MappingContentSHA != b.MappingContentSHA || !a.RepeatedMapping || a.MappingSHA == b.MappingSHA) {
				t.Fatal(i, j, a, b)
			}
		}
	}
}
