package strategy

import (
	"errors"
	"math"
	"sort"
	"strings"
)

const KILCO03MaxValues = 4096
const KILCO03MaxRank = 8
const KILCO03MaxStep = 1000000

type KILCO03Value struct {
	ID, Owner, DType string
	Shape            []uint64
	Alignment        uint64
	Define, LastRead int
	Pinned           bool
}
type KILCO03Plan struct {
	Scope, PlanID string
	Terminal      int
	ResidentCap   uint64
	Values        []KILCO03Value
}
type KILCO03Assignment struct {
	ID, Owner         string
	Slot              int
	Define, LiveUntil int
	Bytes             uint64
}
type KILCO03Slot struct {
	ID                       int
	DType                    string
	Shape                    []uint64
	Alignment, Bytes, Offset uint64
}
type KILCO03Report struct {
	Scope, PlanID, Status, Interpretation                              string
	ResidentCap, ExternalBytes, ScratchBytes, PlannedPeakResidentBytes uint64
	Assignments                                                        []KILCO03Assignment
	Slots                                                              []KILCO03Slot
}

func kilCO03id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func kilCO03align(n, a uint64) (uint64, bool) {
	if a == 0 || a > 4096 || a&(a-1) != 0 || n > math.MaxUint64-(a-1) {
		return 0, false
	}
	return (n + a - 1) &^ (a - 1), true
}
func kilCO03size(v KILCO03Value) (uint64, bool) {
	n := uint64(0)
	switch v.DType {
	case "F64", "I64":
		n = 8
	case "F32", "I32":
		n = 4
	case "BOOL":
		n = 1
	default:
		return 0, false
	}
	if v.Alignment < n || len(v.Shape) < 1 || len(v.Shape) > KILCO03MaxRank {
		return 0, false
	}
	for _, x := range v.Shape {
		if x == 0 || n > math.MaxUint64/x {
			return 0, false
		}
		n *= x
	}
	return kilCO03align(n, v.Alignment)
}
func kilCO03compatible(s KILCO03Slot, v KILCO03Value, b uint64) bool {
	if s.DType != v.DType || s.Alignment != v.Alignment || s.Bytes != b || len(s.Shape) != len(v.Shape) {
		return false
	}
	for i, x := range s.Shape {
		if x != v.Shape[i] {
			return false
		}
	}
	return true
}

// Metadata-only conservative scratch arena plan. No byte data slices or
// mutable handles. External borrowed/cache values never get scratch slots;
// their padded reservation is conservatively charged separately. Scratch
// slots remain resident for plan duration, reused only after strict last-read
// step (same-step read/write is overlap, no in-place exception). Every pinned
// output extends to terminal. Exact same shape/type/alignment only.
func KILCO03PlanScratch(p KILCO03Plan) (KILCO03Report, error) {
	bad := func() (KILCO03Report, error) {
		return KILCO03Report{}, errors.New("invalid frozen KILCO03 scratch metadata")
	}
	if p.Scope != "SYNTHETIC_OFFLINE" || !kilCO03id(p.PlanID) || p.Terminal < 0 || p.Terminal > KILCO03MaxStep || p.ResidentCap == 0 || len(p.Values) < 1 || len(p.Values) > KILCO03MaxValues {
		return bad()
	}
	type item struct {
		v   KILCO03Value
		b   uint64
		end int
	}
	a := make([]item, 0, len(p.Values))
	seen := map[string]bool{}
	out := KILCO03Report{Scope: p.Scope, PlanID: p.PlanID, Status: "SYNTHETIC_PLAN_ONLY", Interpretation: "PLANNED_RESIDENT_UPPER_BOUND_NOT_MEASURED_MEMORY", ResidentCap: p.ResidentCap}
	external := uint64(0)
	for _, v := range p.Values {
		b, ok := kilCO03size(v)
		if !ok || !kilCO03id(v.ID) || seen[v.ID] || v.LastRead > p.Terminal || v.LastRead < -1 || (!v.Pinned && v.LastRead < 0) {
			return bad()
		}
		seen[v.ID] = true
		end := v.LastRead
		switch v.Owner {
		case "OWNED_TEMP":
			if v.Define < 0 || v.Define > p.Terminal || (v.LastRead >= 0 && v.LastRead < v.Define) {
				return bad()
			}
			if v.Pinned {
				end = p.Terminal
			}
		case "BORROWED_INPUT", "SHARED_READ_ONLY_CACHE":
			if v.Define != -1 {
				return bad()
			}
			end = p.Terminal
			if b > math.MaxUint64-external {
				return bad()
			}
			external += b
		default:
			return bad()
		}
		a = append(a, item{v, b, end})
	}
	if external > p.ResidentCap {
		return KILCO03Report{Scope: p.Scope, PlanID: p.PlanID, Status: "HOLD_RESIDENT_CAP", Interpretation: out.Interpretation, ResidentCap: p.ResidentCap}, nil
	}
	out.ExternalBytes = external
	sort.Slice(a, func(i, j int) bool {
		if a[i].v.Define != a[j].v.Define {
			return a[i].v.Define < a[j].v.Define
		}
		return a[i].v.ID < a[j].v.ID
	})
	ends := []int{}
	hold := func() (KILCO03Report, error) {
		return KILCO03Report{Scope: p.Scope, PlanID: p.PlanID, Status: "HOLD_RESIDENT_CAP", Interpretation: out.Interpretation, ResidentCap: p.ResidentCap}, nil
	}
	for _, x := range a {
		v := x.v
		slot := -1
		if v.Owner == "OWNED_TEMP" {
			for i, s := range out.Slots {
				if ends[i] < v.Define && kilCO03compatible(s, v, x.b) {
					slot = i
					break
				}
			}
			if slot < 0 {
				offset, ok := kilCO03align(out.ScratchBytes, v.Alignment)
				if !ok || offset > p.ResidentCap-external || x.b > p.ResidentCap-external-offset {
					return hold()
				}
				slot = len(out.Slots)
				out.Slots = append(out.Slots, KILCO03Slot{slot, v.DType, append([]uint64(nil), v.Shape...), v.Alignment, x.b, offset})
				ends = append(ends, x.end)
				out.ScratchBytes = offset + x.b
			} else {
				ends[slot] = x.end
			}
		}
		out.Assignments = append(out.Assignments, KILCO03Assignment{v.ID, v.Owner, slot, v.Define, x.end, x.b})
	}
	out.PlannedPeakResidentBytes = out.ExternalBytes + out.ScratchBytes
	return out, nil
}
