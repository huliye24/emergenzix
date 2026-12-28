package strategy

import (
	"errors"
	"strings"
)

const KILCO02MaxNodes = 4096
const KILCO02MaxDefinitions = 8192
const KILCO02MaxUses = 65536

type KILCO02ValueID struct {
	Register string
	Version  uint64
}
type KILCO02Definition struct {
	ID        KILCO02ValueID
	Ownership string
}
type KILCO02Node struct {
	ID      string
	Defines []KILCO02Definition
	Uses    []KILCO02ValueID
}
type KILCO02Pin struct {
	ID, Kind string
	Value    KILCO02ValueID
}
type KILCO02Plan struct {
	Scope, PlanID string
	Inputs        []KILCO02Definition
	Nodes         []KILCO02Node
	Pins          []KILCO02Pin
}
type KILCO02Interval struct {
	Definition                                KILCO02Definition
	DefineIndex, FirstUse, LastUse, LiveUntil int
	UsePositions                              []int
	Pins                                      []KILCO02Pin
}
type KILCO02Report struct {
	Scope, PlanID, Status                                                     string
	TerminalIndex, UseCount, PeakOwned, PeakBorrowed, PeakPersistent, PeakAll int
	Intervals                                                                 []KILCO02Interval
}

func kilCO02ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func kilCO02value(v KILCO02ValueID) bool { return kilCO02ID(v.Register) && v.Version > 0 }

// Frozen topo order; SSA identity is register plus explicit version, not latest
// name. Each operand occurrence is counted, including repeated reads and same
// instruction old-version read/new-version write. Intervals inclusive at
// read/write step. Borrowed/persistent protected to terminal; pins extend
// owned intervals. This is metadata only, not allocation or evaluation.
func KILCO02Analyze(p KILCO02Plan) (KILCO02Report, error) {
	bad := func() (KILCO02Report, error) { return KILCO02Report{}, errors.New("invalid frozen KILCO02 SSA plan") }
	if p.Scope != "SYNTHETIC_OFFLINE" || !kilCO02ID(p.PlanID) || len(p.Nodes) < 1 || len(p.Nodes) > KILCO02MaxNodes || len(p.Inputs) > KILCO02MaxDefinitions || len(p.Pins) > KILCO02MaxUses {
		return bad()
	}
	defs, uses := len(p.Inputs), 0
	for _, n := range p.Nodes {
		if len(n.Defines) > KILCO02MaxDefinitions-defs || len(n.Uses) > KILCO02MaxUses-uses {
			return bad()
		}
		defs += len(n.Defines)
		uses += len(n.Uses)
	}
	if defs == 0 || len(p.Pins) > KILCO02MaxUses-uses {
		return bad()
	}
	r := KILCO02Report{Scope: p.Scope, PlanID: p.PlanID, TerminalIndex: len(p.Nodes), Status: "SYNTHETIC_LIFETIME_ONLY", UseCount: uses, Intervals: make([]KILCO02Interval, 0, defs)}
	by := map[KILCO02ValueID]int{}
	lastVersion := map[string]uint64{}
	nodes := map[string]bool{}
	define := func(v KILCO02Definition, at int) bool {
		if !kilCO02value(v.ID) || v.ID.Version <= lastVersion[v.ID.Register] {
			return false
		}
		if _, ok := by[v.ID]; ok {
			return false
		}
		if at == -1 {
			if v.Ownership != "BORROWED_INPUT" && v.Ownership != "PERSISTENT" {
				return false
			}
		} else if v.Ownership != "OWNED_TEMP" && v.Ownership != "PERSISTENT" {
			return false
		}
		lastVersion[v.ID.Register] = v.ID.Version
		by[v.ID] = len(r.Intervals)
		r.Intervals = append(r.Intervals, KILCO02Interval{Definition: v, DefineIndex: at, FirstUse: -1, LastUse: -1, LiveUntil: at})
		return true
	}
	for _, v := range p.Inputs {
		if !define(v, -1) {
			return bad()
		}
	}
	for at, n := range p.Nodes {
		if !kilCO02ID(n.ID) || nodes[n.ID] || len(n.Defines)+len(n.Uses) == 0 {
			return bad()
		}
		nodes[n.ID] = true
		for _, v := range n.Uses {
			if !kilCO02value(v) {
				return bad()
			}
			i, ok := by[v]
			if !ok {
				return bad()
			}
			a := &r.Intervals[i]
			if a.FirstUse < 0 {
				a.FirstUse = at
			}
			a.LastUse = at
			a.UsePositions = append(a.UsePositions, at)
		}
		regs := map[string]bool{}
		for _, v := range n.Defines {
			if !kilCO02value(v.ID) || regs[v.ID.Register] || !define(v, at) {
				return bad()
			}
			regs[v.ID.Register] = true
		}
	}
	seenPin := map[string]bool{}
	for _, v := range p.Pins {
		if !kilCO02value(v.Value) || !kilCO02ID(v.ID) || (v.Kind != "OUTPUT" && v.Kind != "EVIDENCE") {
			return bad()
		}
		i, ok := by[v.Value]
		if !ok || seenPin[v.ID] {
			return bad()
		}
		seenPin[v.ID] = true
		r.Intervals[i].Pins = append(r.Intervals[i].Pins, v)
	}
	// Difference arrays cover preexisting step -1, every instruction, terminal.
	owned, borrowed, persistent := make([]int, len(p.Nodes)+3), make([]int, len(p.Nodes)+3), make([]int, len(p.Nodes)+3)
	for i := range r.Intervals {
		a := &r.Intervals[i]
		if len(a.UsePositions) == 0 && len(a.Pins) == 0 {
			return bad()
		} // deliberate orphan rejection
		if a.LastUse > a.LiveUntil {
			a.LiveUntil = a.LastUse
		}
		if len(a.Pins) > 0 || a.Definition.Ownership != "OWNED_TEMP" {
			a.LiveUntil = r.TerminalIndex
		}
		d := owned
		if a.Definition.Ownership == "BORROWED_INPUT" {
			d = borrowed
		} else if a.Definition.Ownership == "PERSISTENT" {
			d = persistent
		}
		d[a.DefineIndex+1]++
		d[a.LiveUntil+2]--
	}
	a, b, c := 0, 0, 0
	for j := 0; j <= r.TerminalIndex+1; j++ {
		a += owned[j]
		b += borrowed[j]
		c += persistent[j]
		if a > r.PeakOwned {
			r.PeakOwned = a
		}
		if b > r.PeakBorrowed {
			r.PeakBorrowed = b
		}
		if c > r.PeakPersistent {
			r.PeakPersistent = c
		}
		if a+b+c > r.PeakAll {
			r.PeakAll = a + b + c
		}
	}
	return r, nil
}
