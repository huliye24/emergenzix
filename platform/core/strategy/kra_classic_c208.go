package strategy

import (
	"fmt"
	"math/big"
	"strings"
)

const c208MaxExpiries = 4096
const c208YearMS int64 = 365 * 24 * 60 * 60 * 1000
const c208MaxIVBP int64 = 1000000
const c208MaxPrice int64 = 1000000000000
const c208MaxSize int64 = 1000000000

// C208Config freezes one synthetic option strip, same underlying, strike,
// option type and premium tick unit, observed at an explicit point in time.
// IV is annualized basis points of decimal volatility (10000 = 100%).
// No IV estimation, pricing, actual option chain or derivative execution.
type C208Config struct {
	DatasetVersion, Partition, Underlying, OptionType, PremiumUnit, Source, Venue, StrikeUnit, SizeUnit string
	StrikeTicks, AsOf, Cutoff, MaxAgeMillis                                                             int64
	ExpectedExpiries                                                                                    []int64 // unique strictly ascending absolute UTC expiry timestamps
}
type C208Quote struct {
	DatasetVersion, Partition, Underlying, OptionType, PremiumUnit, Source, Venue, StrikeUnit, SizeUnit string
	StrikeTicks                                                                                         int64
	ExpiryAt, ObservedAt, AvailableAt                                                                   int64 // UTC Unix milliseconds
	IVKnown, LiquidityKnown                                                                             bool
	IVBP, BidTicks, AskTicks, BidSize, AskSize                                                          int64
}
type C208Expiry struct {
	ExpiryAt, TimeToExpiryMillis, ObservedAt, AvailableAt int64
	IVKnown, LiquidityKnown, TwoSided                     bool
	IVBP, SpreadTicks, TwoSidedSize                       int64
	TotalVariance                                         float64 // IV^2 * time in 365-day years, descriptive only
	Reason                                                string
}
type C208Spread struct {
	NearExpiry, FarExpiry    int64
	Known                    bool
	SignedFarMinusNearBP     int64
	SignedVarianceDifference float64
}
type C208Report struct {
	DatasetVersion, Partition, Underlying, OptionType, PremiumUnit, Source, Venue, StrikeUnit, SizeUnit, Scope string
	AsOf, Cutoff, StrikeTicks                                                                                  int64
	Expected, IVValid, IVUnknown, LiquidityValid, LiquidityUnknown, TwoSided, Missing, Late, Stale             int
	Expiries                                                                                                   []C208Expiry
	Adjacent                                                                                                   []C208Spread
	Near, Far                                                                                                  C208Spread // first and last preregistered adjacent pair, never bridged gaps
}

func c208ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c208ValidQuote(q C208Quote) bool {
	if !q.IVKnown && q.IVBP != 0 {
		return false
	}
	if q.IVKnown && (q.IVBP < 0 || q.IVBP > c208MaxIVBP) {
		return false
	}
	if !q.LiquidityKnown {
		return q.BidTicks == 0 && q.AskTicks == 0 && q.BidSize == 0 && q.AskSize == 0
	}
	return q.BidTicks >= 0 && q.AskTicks > 0 && q.AskTicks >= q.BidTicks && q.AskTicks <= c208MaxPrice && q.BidSize >= 0 && q.AskSize >= 0 && q.BidSize <= c208MaxSize && q.AskSize <= c208MaxSize && (q.BidTicks > 0 || q.BidSize == 0)
}
func c208Spread(a, b C208Expiry) C208Spread {
	r := C208Spread{NearExpiry: a.ExpiryAt, FarExpiry: b.ExpiryAt}
	if a.IVKnown && b.IVKnown {
		r.Known = true
		r.SignedFarMinusNearBP = b.IVBP - a.IVBP
		// Compute the signed difference before rounding; each exact numerator can exceed int64.
		numerator := func(v C208Expiry) *big.Int {
			return new(big.Int).Mul(big.NewInt(v.TimeToExpiryMillis), new(big.Int).Mul(big.NewInt(v.IVBP), big.NewInt(v.IVBP)))
		}
		delta := new(big.Int).Sub(numerator(b), numerator(a))
		r.SignedVarianceDifference, _ = new(big.Rat).SetFrac(delta, big.NewInt(100000000*c208YearMS)).Float64()
	}
	return r
}

// C208TermStructure is a diagnostic on caller-frozen synthetic/offline
// option metadata, not an economic return assay. Exact expiry IDs replace
// ambiguous month labels. Explicit expected expiries remain present even
// when missing, stale or late. Near/far differences are signed, and no
// missing tenor is silently bridged. Two-sided displayed size and spread are
// quote evidence only, not executable liquidity. Real chain, schema,
// provenance and evaluation gates remain external; no strategy promotion.
// Late is an independent receipt audit count (distinct matching expiry IDs
// whose observation was by AsOf and whose receipt is after AsOf but no later
// than Cutoff). It may overlap an already-visible expiry; it never changes
// decision Missing, Expiries, IV/liquidity denominators or adjacent spreads.
// Post-cutoff receipts are wholly invisible. All times are caller declarations.
func C208TermStructure(c C208Config, quotes []C208Quote) (C208Report, error) {
	fail := func() (C208Report, error) { return C208Report{}, fmt.Errorf("invalid C208 frozen option strip") }
	n := len(c.ExpectedExpiries)
	if !c208ID(c.DatasetVersion) || !c208ID(c.Source) || !c208ID(c.Venue) || !c208ID(c.StrikeUnit) || !c208ID(c.SizeUnit) || !c208ID(c.Underlying) || !c208ID(c.PremiumUnit) || (c.Partition != "SYNTHETIC" && c.Partition != "OFFLINE_DEVELOPMENT") || (c.OptionType != "CALL" && c.OptionType != "PUT") || c.StrikeTicks <= 0 || c.StrikeTicks > c208MaxPrice || c.AsOf <= 0 || c.Cutoff < c.AsOf || c.MaxAgeMillis < 0 || n < 3 || n > c208MaxExpiries || len(quotes) > c208MaxExpiries {
		return fail()
	}
	expected := make(map[int64]bool, n)
	prev := c.AsOf
	for _, v := range c.ExpectedExpiries {
		if v <= prev || v-c.AsOf > 10*c208YearMS {
			return fail()
		}
		expected[v] = true
		prev = v
	}
	by := make(map[int64]C208Quote, len(quotes))
	late := map[int64]bool{}
	for _, q := range quotes {
		if q.AvailableAt > c.Cutoff {
			continue
		}
		routingMatches := expected[q.ExpiryAt] && q.DatasetVersion == c.DatasetVersion && q.Partition == c.Partition && q.Source == c.Source && q.Venue == c.Venue && q.StrikeUnit == c.StrikeUnit && q.SizeUnit == c.SizeUnit && q.Underlying == c.Underlying && q.OptionType == c.OptionType && q.PremiumUnit == c.PremiumUnit && q.StrikeTicks == c.StrikeTicks
		if q.AvailableAt > c.AsOf {
			// Audit only: check declared routing and clocks, never late payload.
			if routingMatches && q.ObservedAt > 0 && q.ObservedAt <= c.AsOf {
				late[q.ExpiryAt] = true
			}
			continue
		}
		if !expected[q.ExpiryAt] || q.DatasetVersion != c.DatasetVersion || q.Partition != c.Partition || q.Source != c.Source || q.Venue != c.Venue || q.StrikeUnit != c.StrikeUnit || q.SizeUnit != c.SizeUnit || q.Underlying != c.Underlying || q.OptionType != c.OptionType || q.PremiumUnit != c.PremiumUnit || q.StrikeTicks != c.StrikeTicks || !c208ValidQuote(q) {
			return fail()
		}
		if _, ok := by[q.ExpiryAt]; ok {
			return fail()
		}
		if !q.IVKnown && !q.LiquidityKnown {
			if q.ObservedAt != 0 || q.AvailableAt != 0 {
				return fail()
			}
		} else if q.ObservedAt <= 0 || q.AvailableAt < q.ObservedAt || q.AvailableAt > c.Cutoff {
			return fail()
		}
		by[q.ExpiryAt] = q
	}
	r := C208Report{DatasetVersion: c.DatasetVersion, Partition: c.Partition, Source: c.Source, Venue: c.Venue, StrikeUnit: c.StrikeUnit, SizeUnit: c.SizeUnit, Underlying: c.Underlying, OptionType: c.OptionType, PremiumUnit: c.PremiumUnit, StrikeTicks: c.StrikeTicks, AsOf: c.AsOf, Cutoff: c.Cutoff, Expected: n, Late: len(late), Scope: "SYNTHETIC_OPTION_TERM_RISK_DIAGNOSTIC_NOT_EXECUTABLE_LIQUIDITY"}
	for _, expiry := range c.ExpectedExpiries {
		v := C208Expiry{ExpiryAt: expiry, TimeToExpiryMillis: expiry - c.AsOf}
		q, ok := by[expiry]
		if ok {
			v.ObservedAt = q.ObservedAt
			v.AvailableAt = q.AvailableAt
		}
		switch {
		case !ok || (!q.IVKnown && !q.LiquidityKnown):
			v.Reason = "MISSING"
			r.Missing++
		case c.AsOf-q.ObservedAt > c.MaxAgeMillis:
			v.Reason = "STALE"
			r.Stale++
		default:
			v.Reason = "AVAILABLE_COMPONENTS"
			if q.IVKnown {
				v.IVKnown = true
				v.IVBP = q.IVBP
				iv := float64(q.IVBP) / 10000
				v.TotalVariance = iv * iv * float64(v.TimeToExpiryMillis) / float64(c208YearMS)
				r.IVValid++
			}
			if q.LiquidityKnown {
				v.LiquidityKnown = true
				v.SpreadTicks = q.AskTicks - q.BidTicks
				v.TwoSided = q.BidTicks > 0 && q.BidSize > 0 && q.AskSize > 0
				if v.TwoSided {
					v.TwoSidedSize = q.BidSize
					if q.AskSize < v.TwoSidedSize {
						v.TwoSidedSize = q.AskSize
					}
					r.TwoSided++
				}
				r.LiquidityValid++
			}
		}
		r.Expiries = append(r.Expiries, v)
	}
	r.IVUnknown = n - r.IVValid
	r.LiquidityUnknown = n - r.LiquidityValid
	for i := 1; i < n; i++ {
		r.Adjacent = append(r.Adjacent, c208Spread(r.Expiries[i-1], r.Expiries[i]))
	}
	r.Near = r.Adjacent[0]
	r.Far = r.Adjacent[n-2]
	return r, nil
}
