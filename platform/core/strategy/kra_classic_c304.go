package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

const C304MaxWindows = 256

type C304Window struct {
	ID, Group string
	At        int64
}
type C304Plan struct {
	Scope, Dataset, Version, Source, Instrument, Venue, Unit, Split string
	FrozenAt, Cutoff                                                int64
	AlphaNum, AlphaDen                                              int64
	Windows                                                         []C304Window
}
type C304Observation struct {
	ID, PlanSHA, Source, ReceiptSHA string
	At, AvailableAt                 int64
	Known, Synchronous              bool
}
type C304Report struct {
	PlanSHA, Status, ExactP, NormalPositiveRate, ActualEconomicStatus                                                         string
	Expected, Due, Known, Missing, NotDue, TestExpected, NormalExpected, TestKnown, NormalKnown, TestPositive, NormalPositive int
	NormalPositiveIDs                                                                                                         []string
	StatisticallySignificant, ActualVerified, TradingPermitted                                                                bool
}

func c304token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c304sha(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) || strings.ToLower(s) != s {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func C304PlanSHA(p C304Plan) string {
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.Split != "SYNTHETIC_DEV" || p.Unit != "UTC_UNIX_MS" || !c304token(p.Dataset) || !c304token(p.Version) || !c304token(p.Source) || !c304token(p.Instrument) || !c304token(p.Venue) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.AlphaNum <= 0 || p.AlphaDen <= p.AlphaNum || p.AlphaDen > 1000000 || len(p.Windows) < 2 || len(p.Windows) > C304MaxWindows {
		return ""
	}
	seen := map[string]bool{}
	prev := p.FrozenAt
	groups := map[string]int{}
	for _, w := range p.Windows {
		if !c304token(w.ID) || seen[w.ID] || w.At <= prev || (w.Group != "TEST" && w.Group != "NORMAL_CONTROL") {
			return ""
		}
		seen[w.ID] = true
		prev = w.At
		groups[w.Group]++
	}
	if groups["TEST"] == 0 || groups["NORMAL_CONTROL"] == 0 {
		return ""
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C304-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// C304ReceiptSHA is a canonical caller assertion, not an authenticated receipt.
func C304ReceiptSHA(v C304Observation) string {
	if !c304token(v.ID) || !c304token(v.Source) || !c304sha(v.PlanSHA) || v.At <= 0 || !v.Known || v.AvailableAt < v.At {
		return ""
	}
	v.ReceiptSHA = ""
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C304-observation-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// Audit compares caller-declared aggregate synchronization indicators, not individuals.
// Exact one-sided Fisher conditional hypergeometric test assumes independent,
// exchangeable windows under the null, a single prespecified comparison and
// trustworthy normal labels. None of those premises is independently verified.
// No economic, causality, intent, attribution, execution or trading conclusion.
func C304Audit(p C304Plan, obs []C304Observation) (C304Report, error) {
	var z C304Report
	bad := func() (C304Report, error) { return z, fmt.Errorf("invalid C304 synthetic census") }
	sha := C304PlanSHA(p)
	if sha == "" || len(obs) > 2*C304MaxWindows {
		return bad()
	}
	slots := map[string]C304Window{}
	for _, w := range p.Windows {
		slots[w.ID] = w
	}
	by := map[string]C304Observation{}
	receipts := map[string]bool{}
	for _, v := range obs {
		if v.AvailableAt > p.Cutoff || (!v.Known && v.AvailableAt == 0 && v.At > p.Cutoff) {
			continue
		}
		if !c304token(v.ID) {
			return bad()
		}
		w, ok := slots[v.ID]
		if !ok || v.At != w.At || v.At > p.Cutoff || v.PlanSHA != sha || v.Source != p.Source {
			return bad()
		}
		if !v.Known {
			if v.AvailableAt != 0 || v.Synchronous || v.ReceiptSHA != "" {
				return bad()
			}
			continue
		}
		if v.AvailableAt < v.At || !c304sha(v.ReceiptSHA) || v.ReceiptSHA != C304ReceiptSHA(v) || receipts[v.ReceiptSHA] {
			return bad()
		}
		if _, ok := by[v.ID]; ok {
			return bad()
		}
		receipts[v.ReceiptSHA] = true
		by[v.ID] = v
	}
	r := C304Report{PlanSHA: sha, Status: "UNKNOWN_INCOMPLETE_SYNTHETIC_CENSUS", ActualEconomicStatus: "UNKNOWN_NO_EXECUTION", Expected: len(p.Windows)}
	for _, w := range p.Windows {
		if w.Group == "TEST" {
			r.TestExpected++
		} else {
			r.NormalExpected++
		}
		if w.At > p.Cutoff {
			r.NotDue++
			continue
		}
		r.Due++
		v, ok := by[w.ID]
		if !ok {
			r.Missing++
			continue
		}
		r.Known++
		if w.Group == "TEST" {
			r.TestKnown++
			if v.Synchronous {
				r.TestPositive++
			}
		} else {
			r.NormalKnown++
			if v.Synchronous {
				r.NormalPositive++
				r.NormalPositiveIDs = append(r.NormalPositiveIDs, w.ID)
			}
		}
	}
	if r.NormalKnown > 0 {
		r.NormalPositiveRate = big.NewRat(int64(r.NormalPositive), int64(r.NormalKnown)).RatString()
	}
	if r.Known != r.Expected {
		return r, nil
	}
	n1, n2, k, a := int64(r.TestKnown), int64(r.NormalKnown), int64(r.TestPositive+r.NormalPositive), int64(r.TestPositive)
	sum := new(big.Int)
	for x := a; x <= n1 && x <= k; x++ {
		if k-x < 0 || k-x > n2 {
			continue
		}
		v := new(big.Int).Binomial(n1, x)
		v.Mul(v, new(big.Int).Binomial(n2, k-x))
		sum.Add(sum, v)
	}
	prob := new(big.Rat).SetFrac(sum, new(big.Int).Binomial(n1+n2, k))
	r.ExactP = prob.RatString()
	r.StatisticallySignificant = prob.Cmp(big.NewRat(p.AlphaNum, p.AlphaDen)) <= 0
	r.Status = "SYNTHETIC_CONDITIONAL_TEST_ONLY"
	return r, nil
}
