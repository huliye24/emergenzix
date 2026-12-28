package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const C301MaxAccounts = 256

func c301Token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c301Synthetic(s string) bool { return c301Token(s) && strings.HasPrefix(s, "SYNTH_") }
func c301SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) || strings.ToLower(s) != s {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}

// Legacy account-only helpers. Invalid/empty inputs return NaN (unknown),
// not zero. No beneficial ownership inference.
func c301Legacy(b map[string]float64, n int) (float64, float64) {
	if len(b) == 0 || len(b) > C301MaxAccounts || n <= 0 {
		return math.NaN(), math.NaN()
	}
	vals := []float64{}
	for k, v := range b {
		if !c301Token(k) || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return math.NaN(), math.NaN()
		}
		vals = append(vals, v)
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(vals)))
	total := new(big.Rat)
	for _, v := range vals {
		total.Add(total, new(big.Rat).SetFloat64(v))
	}
	if total.Sign() == 0 {
		return math.NaN(), math.NaN()
	}
	sum, sq := new(big.Rat), new(big.Rat)
	for j, v := range vals {
		x := new(big.Rat).Quo(new(big.Rat).SetFloat64(v), total)
		if j < n {
			sum.Add(sum, x)
		}
		sq.Add(sq, new(big.Rat).Mul(x, x))
	}
	h, _ := sq.Float64()
	s, _ := sum.Float64()
	return h, s
}
func TokenConcentrationHHI(b map[string]float64) float64 { h, _ := c301Legacy(b, 1); return h }
func TokenConcentrationTopNShare(b map[string]float64, n int) float64 {
	_, s := c301Legacy(b, n)
	return s
}

type C301Plan struct {
	Scope, Dataset, Version, Source, Asset, Unit, Split string
	FrozenAt, SnapshotAt, Cutoff, SupplyLots            int64
	TopN                                                int
	Expected                                            []string
}
type C301Account struct {
	ID, PlanSHA, Source, Role, OwnerGroup, ReceiptSHA string
	At, AvailableAt, Lots                             int64
	Known                                             bool
}
type C301Report struct {
	// Exact full-supply role shares remain empty until all expected accounts and supply are observed.
	RoleShareStatus, ObservedCustodySupplyShareLowerBound, ObservedDirectSupplyShareLowerBound, ObservedUnclassifiedSupplyShareLowerBound                                    string
	PlanSHA, Status, AccountHHI, TopNAccountShare, CustodySupplyShare, DirectSupplyShare, UnclassifiedSupplyShare, DirectGroupHHI, EconomicStatus, BeneficialOwnershipStatus string
	Expected, Known, Missing, NotDue                                                                                                                                         int
	KnownLots, CustodyLots, DirectLots, UnclassifiedLots, UnobservedLots                                                                                                     int64
	ActualVerified, TradingPermitted                                                                                                                                         bool
}

func C301PlanSHA(p C301Plan) string {
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.Unit != "TOKEN_LOTS" || p.Split != "SYNTHETIC_DEV" || !c301Token(p.Dataset) || !c301Token(p.Version) || !c301Token(p.Source) || !c301Synthetic(p.Asset) || p.FrozenAt <= 0 || p.SnapshotAt <= p.FrozenAt || p.Cutoff < p.FrozenAt || p.SupplyLots <= 0 || p.SupplyLots > 1e15 || p.TopN < 1 || p.TopN > C301MaxAccounts || len(p.Expected) < 1 || len(p.Expected) > C301MaxAccounts {
		return ""
	}
	for _, id := range p.Expected {
		if !c301Synthetic(id) {
			return ""
		}
	}
	p.Expected = append([]string(nil), p.Expected...)
	sort.Strings(p.Expected)
	for j, id := range p.Expected {
		if !c301Synthetic(id) || (j > 0 && id == p.Expected[j-1]) {
			return ""
		}
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C301-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C301ReceiptSHA(v C301Account) string {
	if !c301Synthetic(v.ID) || !c301SHA(v.PlanSHA) || !c301Token(v.Source) || !v.Known || v.At <= 0 || v.AvailableAt < v.At || v.Lots < 0 || v.Lots > 1e15 {
		return ""
	}
	switch v.Role {
	case "DIRECT_DECLARED":
		if !c301Synthetic(v.OwnerGroup) {
			return ""
		}
	case "CUSTODY_DECLARED", "UNCLASSIFIED":
		if v.OwnerGroup != "" {
			return ""
		}
	default:
		return ""
	}
	v.ReceiptSHA = ""
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C301-account-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func c301RatMetrics(v []int64, total int64, n int) (string, string) {
	if total <= 0 {
		return "", ""
	}
	sort.Slice(v, func(i, j int) bool { return v[i] > v[j] })
	sum, sq := new(big.Rat), new(big.Rat)
	for j, a := range v {
		x := big.NewRat(a, total)
		sq.Add(sq, new(big.Rat).Mul(x, x))
		if j < n {
			sum.Add(sum, x)
		}
	}
	return sq.RatString(), sum.RatString()
}
func C301Audit(p C301Plan, obs []C301Account) (C301Report, error) {
	var z C301Report
	bad := func() (C301Report, error) { return z, fmt.Errorf("invalid C301 synthetic holdings census") }
	sha := C301PlanSHA(p)
	if sha == "" || len(obs) > 2*C301MaxAccounts {
		return bad()
	}
	expected := map[string]bool{}
	for _, id := range p.Expected {
		expected[id] = true
	}
	seen := map[string]bool{}
	groups := map[string]int64{}
	vals := []int64{}
	r := C301Report{PlanSHA: sha, Status: "UNKNOWN_INCOMPLETE_SYNTHETIC_CENSUS", RoleShareStatus: "UNKNOWN_INCOMPLETE_SYNTHETIC_ROLE_CENSUS", EconomicStatus: "UNKNOWN_NO_EXECUTION", BeneficialOwnershipStatus: "UNKNOWN_NOT_AUTHENTICATED", Expected: len(p.Expected)}
	for _, x := range obs {
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.At > p.Cutoff) {
			continue
		}
		if !c301Synthetic(x.ID) || !expected[x.ID] || x.At != p.SnapshotAt || x.At > p.Cutoff || x.PlanSHA != sha || x.Source != p.Source {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.Lots != 0 || x.Role != "" || x.OwnerGroup != "" || x.ReceiptSHA != "" {
				return bad()
			}
			continue
		}
		if seen[x.ID] || !c301SHA(x.ReceiptSHA) || x.ReceiptSHA != C301ReceiptSHA(x) || x.Lots > p.SupplyLots-r.KnownLots {
			return bad()
		}
		seen[x.ID] = true
		r.Known++
		r.KnownLots += x.Lots
		vals = append(vals, x.Lots)
		switch x.Role {
		case "DIRECT_DECLARED":
			r.DirectLots += x.Lots
			groups[x.OwnerGroup] += x.Lots
		case "CUSTODY_DECLARED":
			r.CustodyLots += x.Lots
		case "UNCLASSIFIED":
			r.UnclassifiedLots += x.Lots
		}
	}
	r.UnobservedLots = p.SupplyLots - r.KnownLots
	if p.SnapshotAt > p.Cutoff {
		r.NotDue = r.Expected
		return r, nil
	}
	r.Missing = r.Expected - r.Known
	r.ObservedCustodySupplyShareLowerBound = big.NewRat(r.CustodyLots, p.SupplyLots).RatString()
	r.ObservedDirectSupplyShareLowerBound = big.NewRat(r.DirectLots, p.SupplyLots).RatString()
	r.ObservedUnclassifiedSupplyShareLowerBound = big.NewRat(r.UnclassifiedLots, p.SupplyLots).RatString()
	if r.Known != r.Expected || r.UnobservedLots != 0 {
		return r, nil
	}
	r.Status = "SYNTHETIC_ACCOUNT_CONCENTRATION_ONLY"
	r.RoleShareStatus = "COMPLETE_CALLER_DECLARED_SYNTHETIC_ROLE_CENSUS"
	r.CustodySupplyShare = r.ObservedCustodySupplyShareLowerBound
	r.DirectSupplyShare = r.ObservedDirectSupplyShareLowerBound
	r.UnclassifiedSupplyShare = r.ObservedUnclassifiedSupplyShareLowerBound
	r.AccountHHI, r.TopNAccountShare = c301RatMetrics(vals, p.SupplyLots, p.TopN)
	// Only the declared direct subset has the declared grouping metric. Custody
	// balances are not one beneficial owner and are never assigned to a person.
	g := []int64{}
	for _, v := range groups {
		g = append(g, v)
	}
	r.DirectGroupHHI, _ = c301RatMetrics(g, r.DirectLots, 1)
	return r, nil
}
