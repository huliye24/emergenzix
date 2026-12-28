package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

const ME277MaxSnapshots = 4096
const ME277MaxTickLot int64 = 1000000000

type ME277Identity struct{ Scope, Dataset, Version, Source, Instrument, Venue, PriceUnit, QuantityUnit, TimeUnit string }
type ME277Slot struct {
	At       int64
	Sequence uint64
}
type ME277Plan struct {
	Identity                       ME277Identity
	FrozenAt, Cutoff, NominalScale int64
	Slots                          []ME277Slot
}
type ME277Quote struct {
	Identity                           ME277Identity
	PlanSHA                            string
	At, AvailableAt                    int64
	Sequence                           uint64
	Known, Complete                    bool
	BidTick, AskTick, BidLots, AskLots int64
}
type ME277Row struct {
	From, To, AvailableAt    int64
	Sequence                 uint64
	Status                   string
	Known                    bool
	OFILots, NominalTickLots int64
	NormalizedNominal        string
}
type ME277Report struct {
	Identity                                                                                                                                 ME277Identity
	PlanSHA                                                                                                                                  string
	Cutoff                                                                                                                                   int64
	ExpectedSnapshots, DueSnapshots, KnownSnapshots, UnknownSnapshots, NotDueSnapshots, ExpectedPairs, KnownPairs, UnknownPairs, NotDuePairs int
	Rows                                                                                                                                     []ME277Row
	ObservedOFILots, ObservedNominalTickLots, ObservedNormalizedNominal, Status                                                              string
	ActualVerified, TradingPermitted                                                                                                         bool
}

func me277Token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func ME277PlanSHA(p ME277Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.PriceUnit != "PRICE_TICKS" || id.QuantityUnit != "BASE_LOTS" || id.TimeUnit != "UTC_UNIX_MS" || !me277Token(id.Dataset) || !me277Token(id.Version) || !me277Token(id.Source) || !me277Token(id.Instrument) || !me277Token(id.Venue) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.NominalScale <= 0 || len(p.Slots) < 2 || len(p.Slots) > ME277MaxSnapshots {
		return ""
	}
	prev := p.FrozenAt
	var seq uint64
	for i, s := range p.Slots {
		if s.At <= prev || s.Sequence == 0 || (i > 0 && (seq == math.MaxUint64 || s.Sequence != seq+1)) {
			return ""
		}
		prev = s.At
		seq = s.Sequence
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("ME277-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// ME277Flow computes CKS visible best-queue OFI. Sign positive is displayed
// bid-side pressure. Not trades, cancellations, net capital, or signal.
// Nominal uses each signed contribution's own quote tick * lots, then a
// frozen positive tick-lot divisor; it is not converted fiat notional.
func ME277Flow(p ME277Plan, rows []ME277Quote) (ME277Report, error) {
	var z ME277Report
	bad := func() (ME277Report, error) { return z, fmt.Errorf("invalid ME277 synthetic best-quote evidence") }
	sha := ME277PlanSHA(p)
	if sha == "" || len(rows) > 2*ME277MaxSnapshots {
		return bad()
	}
	slot := map[uint64]int64{}
	for _, s := range p.Slots {
		slot[s.Sequence] = s.At
	}
	by := map[uint64]ME277Quote{}
	var prevAt int64
	var prevSeq uint64
	for _, x := range rows {
		// An unreceived placeholder for a future event is not as-of evidence.
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.At > p.Cutoff) {
			continue
		}
		at, ok := slot[x.Sequence]
		if !ok || x.At != at || x.Identity != p.Identity || x.PlanSHA != sha {
			return bad()
		}
		if x.At > p.Cutoff {
			return bad()
		}
		if prevAt != 0 && (x.At <= prevAt || x.Sequence <= prevSeq) {
			return bad()
		}
		prevAt = x.At
		prevSeq = x.Sequence
		if _, ok := by[x.Sequence]; ok {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.Complete || x.BidTick != 0 || x.AskTick != 0 || x.BidLots != 0 || x.AskLots != 0 {
				return bad()
			}
		} else {
			if x.AvailableAt < x.At {
				return bad()
			}
			if !x.Complete {
				if x.BidTick != 0 || x.AskTick != 0 || x.BidLots != 0 || x.AskLots != 0 {
					return bad()
				}
			} else if x.BidTick <= 0 || x.AskTick <= x.BidTick || x.AskTick > ME277MaxTickLot || x.BidLots <= 0 || x.BidLots > ME277MaxTickLot || x.AskLots <= 0 || x.AskLots > ME277MaxTickLot {
				return bad()
			}
		}
		by[x.Sequence] = x
	}
	r := ME277Report{Identity: p.Identity, PlanSHA: sha, Cutoff: p.Cutoff, ExpectedSnapshots: len(p.Slots), ExpectedPairs: len(p.Slots) - 1, Status: "SYNTHETIC_VISIBLE_OFI_ONLY"}
	lots, nom := new(big.Int), new(big.Int)
	for i, s := range p.Slots {
		b, ok := by[s.Sequence]
		known := ok && b.Known && b.Complete
		if s.At > p.Cutoff {
			r.NotDueSnapshots++
		} else {
			r.DueSnapshots++
			if known {
				r.KnownSnapshots++
			} else {
				r.UnknownSnapshots++
			}
		}
		if i == 0 {
			continue
		}
		a, prevKnown := by[p.Slots[i-1].Sequence]
		q := ME277Row{From: p.Slots[i-1].At, To: s.At, Sequence: s.Sequence, Status: "NOT_DUE"}
		if s.At > p.Cutoff {
			r.NotDuePairs++
		} else if !known || !prevKnown || !a.Known || !a.Complete {
			q.Status = "UNKNOWN_SEQUENCE_BREAK"
			r.UnknownPairs++
		} else {
			q.Known = true
			q.Status = "KNOWN_VISIBLE_OFI"
			q.AvailableAt = b.AvailableAt
			if a.AvailableAt > q.AvailableAt {
				q.AvailableAt = a.AvailableAt
			}
			add := func(sign, price, qty int64) { q.OFILots += sign * qty; q.NominalTickLots += sign * price * qty }
			if b.BidTick >= a.BidTick {
				add(1, b.BidTick, b.BidLots)
			}
			if b.BidTick <= a.BidTick {
				add(-1, a.BidTick, a.BidLots)
			}
			if b.AskTick <= a.AskTick {
				add(-1, b.AskTick, b.AskLots)
			}
			if b.AskTick >= a.AskTick {
				add(1, a.AskTick, a.AskLots)
			}
			q.NormalizedNominal = big.NewRat(q.NominalTickLots, p.NominalScale).RatString()
			lots.Add(lots, big.NewInt(q.OFILots))
			nom.Add(nom, big.NewInt(q.NominalTickLots))
			r.KnownPairs++
		}
		r.Rows = append(r.Rows, q)
	}
	if r.KnownPairs > 0 {
		r.ObservedOFILots = lots.String()
		r.ObservedNominalTickLots = nom.String()
		r.ObservedNormalizedNominal = new(big.Rat).SetFrac(nom, big.NewInt(p.NominalScale)).RatString()
	}
	if r.UnknownPairs > 0 || r.NotDuePairs > 0 {
		r.Status = "PARTIAL_OR_UNKNOWN_SYNTHETIC_OFI"
	}
	return r, nil
}
