package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"time"
	"unicode/utf8"
)

// Legacy multipliers have no verified evidence. Return a neutral factor only;
// calendar grouping and bounded synthetic evidence testing are separate.
func T900x326WeeklyMultiplier(tsMs int64) float64    { return 1 }
func T900x326MonthlyMultiplier(tsMs int64) float64   { return 1 }
func T900x326UTCHourMultiplier(tsMs int64) float64   { return 1 }
func T900x326TotalSeasonalFactor(tsMs int64) float64 { return 1 }

type C016Episode struct{ Start, End int64 }
type C016Plan struct {
	Scope, Dataset, Version, Source, Unit, CostPolicy string
	FrozenAt, DevCutoff, Cutoff, AlphaPPM             int64
	Episodes                                          []C016Episode
}
type C016Receipt struct {
	PlanSHA                                  string
	Start, End, AvailableAt, GrossBP, CostBP int64
}
type C016Count struct {
	Expected, Known, Missing, Pending, Positive, Negative, Zero int
	NetBPSum                                                    int64
}
type C016Bucket struct {
	Group                                      string
	Value                                      int
	Dev, Holdout                               C016Count
	DevBonferroniP, HoldoutBonferroniP, Status string
}
type C016Report struct {
	PlanSHA, Source, Economics, Inference         string
	FamilySize, Expected, Known, Missing, Pending int
	Buckets                                       []C016Bucket
	ActualVerified                                bool
}

const c016Family = 7 + 31 + 24
const c016MaxTime int64 = 4102444800000 // Exclusive UTC 2100-01-01
func C016PlanSHA(p C016Plan) string {
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "NET_RETURN_BP" || p.FrozenAt <= 0 || p.DevCutoff <= p.FrozenAt || p.DevCutoff >= c016MaxTime || p.Cutoff < p.FrozenAt || p.Cutoff >= c016MaxTime || p.AlphaPPM < 1 || p.AlphaPPM > 1000000 || len(p.Episodes) < 2 || len(p.Episodes) > 512 {
		return ""
	}
	for _, s := range []string{p.Dataset, p.Version, p.Source, p.CostPolicy} {
		if len(s) < 1 || len(s) > 128 || !utf8.ValidString(s) {
			return ""
		}
	}
	last := p.FrozenAt
	dev, hold := 0, 0
	for _, x := range p.Episodes {
		if x.Start <= last || x.End <= x.Start || x.End >= c016MaxTime {
			return ""
		}
		last = x.End
		if x.End <= p.DevCutoff {
			dev++
		} else if x.Start > p.DevCutoff {
			hold++
		} else {
			return ""
		}
	}
	if dev == 0 || hold == 0 {
		return ""
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// c016SignP computes exact two-sided IID sign-test probability, adjusted
// over every predeclared group (including empty groups). Real dependent
// asset returns may violate the IID sign null; this is synthetic evidence only.
func c016SignP(c C016Count) *big.Rat {
	n := c.Positive + c.Negative
	k := c.Positive
	if c.Negative < k {
		k = c.Negative
	}
	if n == 0 {
		return new(big.Rat).SetInt64(1)
	}
	sum := new(big.Int)
	for i := 0; i <= k; i++ {
		sum.Add(sum, new(big.Int).Binomial(int64(n), int64(i)))
	}
	sum.Mul(sum, big.NewInt(2*c016Family))
	den := new(big.Int).Lsh(big.NewInt(1), uint(n))
	if sum.Cmp(den) >= 0 {
		return new(big.Rat).SetInt64(1)
	}
	return new(big.Rat).SetFrac(sum, den)
}
func c016Direction(c C016Count) int {
	if c.Positive > c.Negative {
		return 1
	}
	if c.Positive < c.Negative {
		return -1
	}
	return 0
}

// UTC weekday, day-of-month, and hour are computed on pre-frozen episode
// starts. Each receipt is a caller-supplied hypothetical gross BP minus
// explicit costs. Development receipts must have been available by the
// frozen holdout split; later revisions never select a group.
func C016Evaluate(p C016Plan, receipts []C016Receipt) (C016Report, error) {
	var z C016Report
	h := C016PlanSHA(p)
	n := len(p.Episodes)
	if h == "" || len(receipts) > 2*n {
		return z, fmt.Errorf("invalid protocol")
	}
	byStart := map[int64]int{}
	for i, x := range p.Episodes {
		byStart[x.Start] = i
	}
	by := make([]*C016Receipt, n)
	for _, r := range receipts {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		i, ok := byStart[r.Start]
		if ok && p.Episodes[i].End <= p.DevCutoff && r.AvailableAt > p.DevCutoff {
			continue
		}
		if !ok || r.PlanSHA != h || r.End != p.Episodes[i].End || r.AvailableAt < r.End || r.AvailableAt >= c016MaxTime || r.GrossBP < -1000000 || r.GrossBP > 1000000 || r.CostBP < 0 || r.CostBP > 1000000 || by[i] != nil {
			return z, fmt.Errorf("invalid receipt")
		}
		copy := r
		by[i] = &copy
	}
	r := C016Report{PlanSHA: h, FamilySize: c016Family, Expected: n, Source: "CALLER_SYNTHETIC_UNVERIFIED", Economics: "HYPOTHETICAL_NET_BP_ONLY_NO_EXECUTION_OR_ACTUAL_DRAWDOWN", Inference: "IID_SIGN_TEST_CONDITIONAL_SYNTHETIC_ONLY_REAL_OOS_HOLD"}
	for i := 0; i < 7; i++ {
		r.Buckets = append(r.Buckets, C016Bucket{Group: "UTC_WEEKDAY_SUNDAY_ZERO", Value: i})
	}
	for i := 1; i <= 31; i++ {
		r.Buckets = append(r.Buckets, C016Bucket{Group: "UTC_DAY_OF_MONTH", Value: i})
	}
	for i := 0; i < 24; i++ {
		r.Buckets = append(r.Buckets, C016Bucket{Group: "UTC_HOUR", Value: i})
	}
	for i, x := range p.Episodes {
		t := time.UnixMilli(x.Start).UTC()
		keys := []int{int(t.Weekday()), 7 + t.Day() - 1, 7 + 31 + t.Hour()}
		isDev := x.End <= p.DevCutoff
		receipt := by[i]
		pending := x.End > p.Cutoff
		known := receipt != nil && (!isDev || receipt.AvailableAt <= p.DevCutoff)
		if known {
			r.Known++
		} else if pending {
			r.Pending++
		} else {
			r.Missing++
		}
		for _, k := range keys {
			c := &r.Buckets[k].Holdout
			if isDev {
				c = &r.Buckets[k].Dev
			}
			c.Expected++
			if !known {
				if pending {
					c.Pending++
				} else {
					c.Missing++
				}
				continue
			}
			c.Known++
			net := receipt.GrossBP - receipt.CostBP
			c.NetBPSum += net
			if net > 0 {
				c.Positive++
			} else if net < 0 {
				c.Negative++
			} else {
				c.Zero++
			}
		}
	}
	alpha := new(big.Rat).SetFrac64(p.AlphaPPM, 1000000)
	for i := range r.Buckets {
		b := &r.Buckets[i]
		if b.Dev.Expected == 0 {
			b.Status = "NO_DEV_EPISODES"
			continue
		}
		if b.Dev.Known != b.Dev.Expected {
			b.Status = "UNKNOWN_DEV_INCOMPLETE"
			continue
		}
		dp := c016SignP(b.Dev)
		b.DevBonferroniP = dp.RatString()
		dir := c016Direction(b.Dev)
		if dir == 0 || dp.Cmp(alpha) > 0 {
			b.Status = "NO_DEV_SIGNAL"
			continue
		}
		if b.Holdout.Expected == 0 || b.Holdout.Known != b.Holdout.Expected {
			b.Status = "UNKNOWN_HOLDOUT_INCOMPLETE"
			continue
		}
		hp := c016SignP(b.Holdout)
		b.HoldoutBonferroniP = hp.RatString()
		b.Status = "NOT_REPLICATED_SYNTHETIC"
		if c016Direction(b.Holdout) == dir && hp.Cmp(alpha) <= 0 {
			b.Status = "REPLICATED_SYNTHETIC_IID_ONLY"
		}
	}
	return r, nil
}
