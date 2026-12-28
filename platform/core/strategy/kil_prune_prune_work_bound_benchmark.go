package strategy

import (
	"fmt"
	"math"
	"math/big"
	"sort"
)

type KILPRN07Plan struct{ Depth, Actions, Operands, Tokens, Budget uint64 }
type KILPRN07Certificate struct {
	Bound, Budget uint64
	Overbudget    bool
}
type KILPRN07Work struct{ Attempted, Semantic, Expensive, Peak uint64 }
type KILPRN07Setting struct{ Workload, Compiler, Hardware, Cache, Settings string }
type KILPRN07Receipt struct {
	PairID                       string
	Setting                      KILPRN07Setting
	Work                         KILPRN07Work
	Measured                     bool
	NsPerOp, BPerOp, AllocsPerOp uint64
	Admitted                     []string
	AdmittedKnown                bool
}
type KILPRN07Pair struct{ Reference, Early KILPRN07Receipt }
type KILPRN07Median struct{ NsPerOp, BPerOp, AllocsPerOp string }

// The receipt's work census counts each attempted node (including the root), at most one semantic check and one expensive evaluation per node, and only semantically checked nodes may be admitted. Peak counts retained attempted nodes.
type KILPRN07PairWork struct {
	PairID                           string
	Budget                           uint64
	Reference, Early                 KILPRN07Work
	ReferenceMeasured, EarlyMeasured bool
}
type KILPRN07Result struct {
	Certificate                    KILPRN07Certificate
	PairWork                       []KILPRN07PairWork
	Status                         string
	Incomparable, Missing, Unequal int
	Reference, Early               KILPRN07Median
	Slower                         bool
	FewerEvaluations               bool
}

// Conservative full tree: up to actions*operands*tokens children per node.
// Stop before overflowing; no allocation or traversal proportional to declared bound.
func KILPRN07Bound(p KILPRN07Plan) KILPRN07Certificate {
	r := KILPRN07Certificate{Budget: p.Budget}
	if p.Budget == 0 || p.Depth > 1000000 || p.Actions == 0 || p.Operands == 0 || p.Tokens == 0 {
		r.Overbudget = true
		return r
	}
	b := p.Actions
	for _, v := range []uint64{p.Operands, p.Tokens} {
		if b > math.MaxUint64/v {
			r.Overbudget = true
			return r
		}
		b *= v
	}
	total, level := uint64(1), uint64(1)
	if b == 1 {
		if p.Depth >= p.Budget {
			r.Overbudget = true
			return r
		}
		r.Bound = p.Depth + 1
		return r
	}
	for d := uint64(0); d < p.Depth; d++ {
		if level > (p.Budget-total)/b {
			r.Overbudget = true
			return r
		}
		level *= b
		total += level
	}
	r.Bound = total
	return r
}

func KILPRN07MedianOf(v []uint64) string {
	if len(v) == 0 || len(v) > 128 {
		return ""
	}
	v = append([]uint64(nil), v...)
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	n := len(v)
	if n%2 != 0 {
		return new(big.Int).SetUint64(v[n/2]).String()
	}
	a := new(big.Int).SetUint64(v[n/2-1])
	a.Add(a, new(big.Int).SetUint64(v[n/2]))
	return new(big.Rat).SetFrac(a, big.NewInt(2)).RatString()
}
func KILPRN07ValidSetting(s KILPRN07Setting) bool {
	for _, v := range []string{s.Workload, s.Compiler, s.Hardware, s.Cache, s.Settings} {
		if len(v) == 0 || len(v) > 256 {
			return false
		}
	}
	return true
}
func KILPRN07Set(v []string) (map[string]bool, bool) {
	if len(v) > 4096 {
		return nil, false
	}
	m := map[string]bool{}
	for _, id := range v {
		if id == "" || len(id) > 128 || m[id] {
			return nil, false
		}
		m[id] = true
	}
	return m, true
}
func KILPRN07Audit(p KILPRN07Plan, pairs []KILPRN07Pair) (KILPRN07Result, error) {
	bad := func() (KILPRN07Result, error) { return KILPRN07Result{}, fmt.Errorf("invalid benchmark receipt") }
	c := KILPRN07Bound(p)
	if c.Overbudget {
		return KILPRN07Result{Certificate: c, Status: "HOLD_OVERBUDGET"}, nil
	}
	if len(pairs) < 2 || len(pairs) > 128 {
		return bad()
	}
	out := KILPRN07Result{Certificate: c, Status: "HOLD"}
	seen := map[string]bool{}
	var a, b, d, e, f, g []uint64
	less := true
	strict := false
	for _, pair := range pairs {
		x, y := pair.Reference, pair.Early
		if x.PairID == "" || len(x.PairID) > 128 || x.PairID != y.PairID || seen[x.PairID] {
			return bad()
		}
		seen[x.PairID] = true
		for _, r := range []KILPRN07Receipt{x, y} {
			w := r.Work
			if !KILPRN07ValidSetting(r.Setting) || ((r.Measured || r.AdmittedKnown) && w.Attempted == 0) || w.Attempted > c.Bound || w.Semantic > w.Attempted || w.Expensive > w.Semantic || w.Peak > w.Attempted || uint64(len(r.Admitted)) > w.Semantic || (!r.Measured && (r.NsPerOp != 0 || r.BPerOp != 0 || r.AllocsPerOp != 0)) || (r.Measured && r.NsPerOp == 0) || (!r.AdmittedKnown && len(r.Admitted) != 0) {
				return bad()
			}
		}
		sx, ok := KILPRN07Set(x.Admitted)
		sy, ok2 := KILPRN07Set(y.Admitted)
		if !ok || !ok2 {
			return bad()
		}
		out.PairWork = append(out.PairWork, KILPRN07PairWork{x.PairID, p.Budget, x.Work, y.Work, x.Measured, y.Measured})
		if x.Setting != y.Setting || x.Setting != pairs[0].Reference.Setting {
			out.Incomparable++
			continue
		}
		if !x.Measured || !y.Measured || !x.AdmittedKnown || !y.AdmittedKnown {
			out.Missing++
			continue
		}
		equal := len(sx) == len(sy)
		for id := range sx {
			equal = equal && sy[id]
		}
		if !equal {
			out.Unequal++
			continue
		}
		a = append(a, x.NsPerOp)
		b = append(b, x.BPerOp)
		d = append(d, x.AllocsPerOp)
		e = append(e, y.NsPerOp)
		f = append(f, y.BPerOp)
		g = append(g, y.AllocsPerOp)
		less = less && y.Work.Expensive <= x.Work.Expensive
		strict = strict || y.Work.Expensive < x.Work.Expensive
	}
	if out.Incomparable+out.Missing+out.Unequal != 0 {
		return out, nil
	}
	// Repetitions must use identical admitted sets too.
	first, _ := KILPRN07Set(pairs[0].Reference.Admitted)
	for _, pair := range pairs[1:] {
		if len(pair.Reference.Admitted) != len(first) {
			out.Unequal++
			return out, nil
		}
		for _, id := range pair.Reference.Admitted {
			if !first[id] {
				out.Unequal++
				return out, nil
			}
		}
	}
	out.Reference = KILPRN07Median{KILPRN07MedianOf(a), KILPRN07MedianOf(b), KILPRN07MedianOf(d)}
	out.Early = KILPRN07Median{KILPRN07MedianOf(e), KILPRN07MedianOf(f), KILPRN07MedianOf(g)}
	u, _ := new(big.Rat).SetString(out.Reference.NsPerOp)
	v, _ := new(big.Rat).SetString(out.Early.NsPerOp)
	out.Slower = v.Cmp(u) > 0
	out.FewerEvaluations = less && strict
	out.Status = "COMPARABLE_RECEIPTS"
	return out, nil
}
