// Package integration wires a deliberately bounded synthetic VI02 fixture.
// It is not a market evaluator, optimizer, scheduler, or deployment entrypoint.
package integration

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"time"

	h "github.com/huliye24/emergenzix/platform/core/historical"
	s "github.com/huliye24/emergenzix/platform/core/strategy"
)

const vi02Schema = "VI02/synthetic-OHLC/v1"
const vi02Norm = "per-date-centered-unit-L2/v1"
const vi02Lambda = 0.25
const vi02ArmActions = 6

var vi02Names = [4]string{"C", "O", "H", "L"}

// VI02Row represents one genuinely distinct synthetic asset and its matured
// synthetic target. Order of OHLC is C,O,H,L. No market data is admitted by
// this fixture: asset identity is fixed by the protocol, and times are frozen.
type VI02Row struct {
	Asset           string
	OHLC            [4]float64
	Present         [4]bool
	Available       [4]time.Time
	Target          float64
	TargetPresent   bool
	TargetAvailable time.Time
}
type VI02Day struct {
	Event, Cutoff time.Time
	Rows          []VI02Row
}
type VI02Fixture struct {
	// Exactly two TRAIN and two DEV dates; no sealed test or Paper input.
	Train, Dev                     []VI02Day
	TrainFreeze, DevFreeze, Review time.Time
}
type VI02Factor struct {
	ExpressionID, RPNSHA, NativeProgramSHA, DAGSHA string
	Known                                          bool
	Value                                          float64
	Reason                                         string
	StackKnown, RegisterKnown, DAGKnown            bool
	StackValue, RegisterValue, DAGValue            float64
	VM07                                           string
}
type VI02RowReceipt struct {
	Asset, Split string
	Event        time.Time
	PIT          []h.KHSEx679Result
	Factors      [2]VI02Factor
	TargetKnown  bool
	Reason       string
}
type VI02DayReceipt struct {
	Event            time.Time
	TensorSHA        string
	Rows             []VI02RowReceipt
	NormalizationSHA [2]string
}
type VI02Arm struct {
	Fit         s.KILNE18Solution
	PoolSHA     string
	Loss        s.KILLC02Result
	Pearson     []s.KILCG02Result
	Combined    []s.KILCG03Result
	EvidenceSHA string
}
type VI02Report struct {
	Status, Reason, DataSHA, TrainSHA, DevSHA, ReceiptSHA string
	Days                                                  []VI02DayReceipt
	Baseline, Candidate                                   VI02Arm
	RL                                                    s.KILRL14Report
	// The restricted C/O trace maps leaf reads to normalized VM07 definitions;
	// the native four-input body formula has no VM07 register-leaf trace.
	FullNativeVM07            string
	RLTracePolicy, RLWorkUnit string
	TrainNonRedundant         bool
}

func vi02Hash(domain string, v any) (string, error) {
	b, e := json.Marshal(v)
	if e != nil {
		return "", e
	}
	x := sha256.New()
	x.Write([]byte(domain))
	x.Write([]byte{0})
	x.Write(b)
	return hex.EncodeToString(x.Sum(nil)), nil
}
func vi02Finite(x float64) bool          { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func vi02Time(t time.Time) bool          { return h.KHSEx679Time(t) && t.Nanosecond() == 0 }
func vi02Unit(p int8) s.KILFEDSLVMV0Unit { return s.KILFEDSLVMV0Unit{Price: p} }
func vi02Num(p int8, known bool, value float64) s.KILFEDSLVMV0Value {
	return s.KILFEDSLVMV0Value{Kind: s.KILFEDSLVMV0Numeric, Unit: vi02Unit(p), Known: known, Number: value}
}
func vi02Fail(r VI02Report, reason string, err error) (VI02Report, error) {
	r.Status = "HOLD"
	r.Reason = reason
	r.ReceiptSHA, _ = vi02Hash("VI02/report/v1", r)
	return r, err
}
func vi02SchemaSHA() string { v, _ := vi02Hash("VI02/schema", vi02Schema); return v }
func vi02Assets() []string  { return []string{"SYN-A", "SYN-B", "SYN-C", "SYN-D"} }

// Raw fixture identity includes exact bits even for missing/late payloads;
// the frozen PIT evaluator never interprets those quarantined values.
type vi02FrozenRow struct {
	Asset           string
	OHLCBits        [4]uint64
	Present         [4]bool
	Available       [4]time.Time
	TargetBits      uint64
	TargetPresent   bool
	TargetAvailable time.Time
}
type vi02FrozenDay struct {
	Event, Cutoff time.Time
	Rows          []vi02FrozenRow
}

func vi02FrozenDays(days []VI02Day) []vi02FrozenDay {
	out := make([]vi02FrozenDay, 0, len(days))
	for _, d := range days {
		x := vi02FrozenDay{Event: d.Event, Cutoff: d.Cutoff}
		for _, r := range d.Rows {
			f := vi02FrozenRow{Asset: r.Asset, Present: r.Present, Available: r.Available, TargetBits: math.Float64bits(r.Target), TargetPresent: r.TargetPresent, TargetAvailable: r.TargetAvailable}
			for i, v := range r.OHLC {
				f.OHLCBits[i] = math.Float64bits(v)
			}
			x.Rows = append(x.Rows, f)
		}
		out = append(out, x)
	}
	return out
}
func vi02Validate(f VI02Fixture) error {
	if len(f.Train) != 2 || len(f.Dev) != 2 || !vi02Time(f.TrainFreeze) || !vi02Time(f.DevFreeze) || !vi02Time(f.Review) ||
		!f.TrainFreeze.Before(f.DevFreeze) || f.Review.Before(f.DevFreeze) {
		return fmt.Errorf("invalid frozen VI02 window")
	}
	var prev time.Time
	for i, d := range append(append([]VI02Day(nil), f.Train...), f.Dev...) {
		freeze := f.TrainFreeze
		if i >= 2 {
			freeze = f.DevFreeze
		}
		if !vi02Time(d.Event) || !vi02Time(d.Cutoff) || d.Event.Unix()%86400 != 0 || d.Cutoff.Before(d.Event) || !d.Cutoff.Before(freeze) ||
			(!prev.IsZero() && !d.Event.Equal(prev.Add(24*time.Hour))) || len(d.Rows) != 4 || i >= 2 && !f.TrainFreeze.Before(d.Event) {
			return fmt.Errorf("invalid date/cohort support")
		}
		prev = d.Event
		for j, row := range d.Rows {
			if row.Asset != vi02Assets()[j] || !vi02Time(row.TargetAvailable) || !row.TargetAvailable.After(d.Cutoff) || (row.TargetPresent && !row.TargetAvailable.After(freeze) && !vi02Finite(row.Target)) {
				return fmt.Errorf("invalid synthetic row/target")
			}
			allVisible := true
			for k, v := range row.OHLC {
				visible := row.Present[k] && !row.Available[k].After(d.Cutoff)
				allVisible = allVisible && visible
				if !vi02Time(row.Available[k]) || row.Available[k].Before(d.Event) || (visible && (!vi02Finite(v) || v < 0)) {
					return fmt.Errorf("invalid OHLC evidence")
				}
			}
			if allVisible && (row.OHLC[2] < row.OHLC[3] || row.OHLC[2] < row.OHLC[0] || row.OHLC[2] < row.OHLC[1] || row.OHLC[3] > row.OHLC[0] || row.OHLC[3] > row.OHLC[1]) {
				return fmt.Errorf("invalid OHLC envelope")
			}
		}
	}
	return nil
}

// Both original factor expressions are fixed by the fixture protocol, not
// selected on DEV. Body=(C-O)/(H-L), independent relative close level=C/O.
func vi02AST(second bool) *s.KILFEDSLNodeV0 {
	leaf := func(id string) *s.KILFEDSLNodeV0 {
		return &s.KILFEDSLNodeV0{Value: s.KILFEDSL02Feature{ID: id, Unit: s.KILFEDSL02Price}}
	}
	bin := func(op string, a, b *s.KILFEDSLNodeV0) *s.KILFEDSLNodeV0 {
		return &s.KILFEDSLNodeV0{Op: op, Children: []*s.KILFEDSLNodeV0{a, b}}
	}
	if second {
		return bin("div", leaf("C"), leaf("O"))
	}
	return bin("div", bin("sub", leaf("C"), leaf("O")), bin("sub", leaf("H"), leaf("L")))
}

type vi02Program struct {
	exprSHA string
	rpn     []s.KILFEDSLTokenV0
	stack   []s.KILFEDSLVMV0Instruction
	native  []s.KILVM04Instruction
}

func vi02Compile(second bool) (vi02Program, error) {
	var out vi02Program
	c, e := s.KILFEDSL02NewCodec(map[string]int{"sub": 2, "div": 2}, s.KILFEDSL02Limits{MaxDepth: 4, MaxNodes: 8, MaxTokens: 10})
	if e != nil {
		return out, e
	}
	ast := vi02AST(second)
	out.rpn, e = c.KILFEDSL02ASTToRPN(ast)
	if e != nil {
		return out, e
	}
	copyAST, e := c.KILFEDSL02RPNToAST(out.rpn)
	if e != nil || !c.KILFEDSL02EqualAST(ast, copyAST) {
		return out, fmt.Errorf("AST/RPN mismatch: %v", e)
	}
	out.stack = []s.KILFEDSLVMV0Instruction{{Op: "start"}}
	var tokens []s.KILFE01Token
	var feats []s.KILFE01Feature
	for _, id := range vi02Names {
		feats = append(feats, s.KILFE01Feature{ID: id, Type: s.KILFE01Price})
	}
	for _, r := range out.rpn[1 : len(out.rpn)-1] {
		if r.Op == "" {
			v, ok := r.Value.(s.KILFEDSL02Feature)
			if !ok || v.Unit != s.KILFEDSL02Price {
				return out, fmt.Errorf("unsupported terminal")
			}
			tokens = append(tokens, s.KILFE01Token{Type: s.KILFE01Price, FeatureID: v.ID})
			out.stack = append(out.stack, s.KILFEDSLVMV0Instruction{Op: "read", Input: v.ID, Value: vi02Num(1, false, 0)})
		} else {
			op := s.KILFE01Sub
			if r.Op == "div" {
				op = s.KILFE01Div
			} else if r.Op != "sub" {
				return out, fmt.Errorf("unsupported op")
			}
			tokens = append(tokens, s.KILFE01Token{Op: op})
			out.stack = append(out.stack, s.KILFEDSLVMV0Instruction{Op: r.Op})
		}
	}
	out.stack = append(out.stack, s.KILFEDSLVMV0Instruction{Op: "end"})
	expr, e := s.KILFE01Compile(s.KILFE01Version, feats, tokens)
	if e != nil {
		return out, e
	}
	if expr.KILFE01Result().Type != s.KILFE01Dimensionless {
		return out, fmt.Errorf("wrong result unit")
	}
	out.exprSHA = expr.KILFE01ID()
	input := func(i int) s.KILVM04Operand { return s.KILVM04Operand{Kind: s.KILVM04OperandInput, Index: i} }
	reg := func(i int, v uint64) s.KILVM04Operand {
		return s.KILVM04Operand{Kind: s.KILVM04OperandRegister, Index: i, Version: v}
	}
	out.native = []s.KILVM04Instruction{{Op: s.KILVM04OpStart}}
	if second {
		out.native = append(out.native, s.KILVM04Instruction{Op: s.KILVM04OpDiv, S0: input(0), S1: input(1)})
	} else {
		out.native = append(out.native, s.KILVM04Instruction{Op: s.KILVM04OpSub, Dst: 0, S0: input(0), S1: input(1), Unit: s.KILVM04Unit{Price: 1}},
			s.KILVM04Instruction{Op: s.KILVM04OpSub, Dst: 1, S0: input(2), S1: input(3), Unit: s.KILVM04Unit{Price: 1}},
			s.KILVM04Instruction{Op: s.KILVM04OpDiv, S0: reg(0, 1), S1: reg(1, 2)})
	}
	out.native = append(out.native, s.KILVM04Instruction{Op: s.KILVM04OpEnd})
	return out, nil
}

type vi02Inputs struct {
	vm       []s.KILVM04Input
	obs      map[string][]s.KILFEDSLVMV0Observation
	features []s.KILMT04Feature
}

func vi02Eval(p vi02Program, in vi02Inputs, cut time.Time, second bool) (VI02Factor, error) {
	f := VI02Factor{ExpressionID: p.exprSHA, VM07: "NOT_APPLICABLE_FULL_NATIVE_TRACE"}
	f.RPNSHA, _ = vi02Hash("VI02/marked-RPN", p.rpn)
	f.NativeProgramSHA, _ = vi02Hash("VI02/native-program", p.native)
	c := s.KILFEDSLVMV0Config{MaxSteps: 12, MaxStack: 8, MaxVector: 4, Decision: cut.UnixMilli()}
	stack, e := s.KILFEDSLVMV0Evaluate(c, p.stack, in.obs, nil)
	if e != nil {
		return f, e
	}
	native, e := s.KILVM04Execute(s.KILVM04Plan{Program: p.native, Inputs: in.vm, Cutoff: cut, MaxSteps: 12, MaxInputs: 4})
	if e != nil {
		return f, e
	}
	r := native.Slots[0]
	f.StackKnown = stack.Known
	f.RegisterKnown = r.Known
	if stack.Known {
		f.StackValue = stack.Number
	}
	if r.Known {
		f.RegisterValue = r.Value
	}
	var defs []s.KILMT04Ref
	var ins []s.KILMT04RegisterInstruction
	var types []s.KILMT04Type
	for _, t := range p.rpn[1 : len(p.rpn)-1] {
		dst := fmt.Sprintf("d%d", len(ins)+1)
		ref := s.KILMT04Ref{Register: dst, Version: len(ins) + 1}
		n := s.KILMT04RegisterInstruction{Dest: dst, Op: t.Op, OpVersion: 1}
		if t.Op == "" {
			x := t.Value.(s.KILFEDSL02Feature)
			n.Op = "feature"
			n.FeatureID = x.ID
			n.FeatureSchema = vi02Schema
			n.FeatureVersion = "v1"
			n.Type = s.KILMT04Type{Kind: "number", Unit: [3]int8{1, 0, 0}}
		} else {
			k := len(defs)
			n.Srcs = append([]s.KILMT04Ref(nil), defs[k-2:]...)
			a, b := types[k-2], types[k-1]
			defs = defs[:k-2]
			types = types[:k-2]
			n.Type = a
			if t.Op == "div" {
				for j := range a.Unit {
					n.Type.Unit[j] -= b.Unit[j]
				}
			}
		}
		ins = append(ins, n)
		defs = append(defs, ref)
		types = append(types, n.Type)
	}
	dag, e := s.KILMT04LowerRegisterProgram(s.KILMT04RegisterProgram{Instructions: ins, Features: in.features, Cutoff: cut, Output: defs[0], MaxNodes: 8, MaxEdges: 8, MaxWarmup: 1})
	if e != nil {
		if e != s.KILMT04Unknown || stack.Known || r.Known {
			return f, fmt.Errorf("DAG/VM status disagreement: %v", e)
		}
		f.Reason = "PIT_UNKNOWN"
		return f, nil
	}
	receipt := dag.KILMT04Receipt()
	f.DAGSHA = dag.KILMT04Digest()
	vals := make([]s.KILFEDSLVMV0Value, len(receipt.Nodes))
	for i, n := range receipt.Nodes {
		if n.Feature != nil {
			vals[i], e = s.KILFEDSLVMV0Observe(in.obs[n.Feature.ID][0], cut.UnixMilli(), vi02Num(1, false, 0))
		} else {
			vals[i], e = s.KILFEDSLVMV0Binary(n.Op, vals[n.Srcs[0]], vals[n.Srcs[1]])
		}
		if e != nil {
			return f, e
		}
	}
	dv := vals[receipt.Output]
	f.DAGKnown = dv.Known
	if dv.Known {
		f.DAGValue = dv.Number
	}
	if dv.Known != stack.Known || dv.Known != r.Known || dv.Known && (math.Float64bits(dv.Number) != math.Float64bits(stack.Number) || math.Float64bits(dv.Number) != math.Float64bits(r.Value)) {
		return f, fmt.Errorf("actual DAG/stack/register disagreement")
	}
	f.Known = dv.Known
	if !dv.Known {
		f.Reason = "DOMAIN_UNKNOWN"
		return f, nil
	}
	f.Value = dv.Number
	if second {
		// Restricted 2-leaf logical VM07 normalization. Three distinct evaluation
		// outputs come from native execution, lowered DAG, and actual RPN stack.
		// Native VM04 reads inputs directly; leaf placement below is the declared
		// normalized trace mapping, not a claim of native FEATURE instructions.
		f.VM07, e = vi02RestrictedVM07(c, in, cut, vals, stack, r)
		if e != nil {
			return f, e
		}
	}
	return f, nil
}
func vi02RestrictedVM07(c s.KILFEDSLVMV0Config, in vi02Inputs, cut time.Time, dag []s.KILFEDSLVMV0Value, stack s.KILFEDSLVMV0Value, native s.KILVM04Slot) (string, error) {
	frozen := s.KILVM07Frozen{DecisionAt: cut, Steps: []s.KILVM07Step{{ID: 1, Op: "FEATURE", Feature: 1}, {ID: 2, Op: "FEATURE", Feature: 2}, {ID: 3, Op: "DIV", Operands: [2]int{1, 2}}}}
	for _, v := range in.vm[:2] {
		frozen.Features = append(frozen.Features, s.KILVM07Feature{Name: v.ID, EventAt: v.EventAt, AvailableAt: v.AvailableAt, Present: v.Present, Bits: math.Float64bits(v.Value)})
	}
	id, rep := s.KILVM07Identities(frozen)
	if rep.Status != "PASS" {
		return "", fmt.Errorf("restricted VM07 identity %s", rep.Reason)
	}
	known := func(v float64) s.KILVM07Value {
		return s.KILVM07Value{Status: s.KILVM07Known, Bits: math.Float64bits(v)}
	}
	rv := []s.KILVM07Value{known(in.vm[0].Value), known(in.vm[1].Value), known(native.Value)}
	av := []s.KILVM07Value{known(dag[0].Number), known(dag[1].Number), known(dag[2].Number)}
	sv := []s.KILVM07Value{}
	for _, v := range vi02Names[:2] {
		x, e := s.KILFEDSLVMV0Evaluate(c, []s.KILFEDSLVMV0Instruction{{Op: "start"}, {Op: "read", Input: v, Value: vi02Num(1, false, 0)}, {Op: "end"}}, in.obs, nil)
		if e != nil || !x.Known {
			return "", fmt.Errorf("restricted stack input %v", e)
		}
		sv = append(sv, known(x.Number))
	}
	sv = append(sv, known(stack.Number))
	var runs []s.KILVM07Run
	bindings := [3][2]int{{1, 0}, {1, 2}, {3, 0}}
	for i, view := range []string{s.KILVM07RegisterView, s.KILVM07ASTView, s.KILVM07RPNView} {
		v := [][]s.KILVM07Value{rv, av, sv}[i]
		run := s.KILVM07Run{View: view, ProgramHash: id.ProgramHash, FeatureHash: id.FeatureHash, AvailabilityHash: id.AvailabilityHash, FinalID: 3, Final: v[2]}
		for j, step := range frozen.Steps {
			tr := s.KILVM07TraceStep{Step: step, Value: v[j]}
			if i == 0 {
				tr.After = bindings[j]
				if j > 0 {
					tr.Before = bindings[j-1]
				}
			}
			run.Trace = append(run.Trace, tr)
		}
		runs = append(runs, run)
	}
	rep = s.KILVM07Audit(frozen, runs)
	if rep.Status != "PASS" {
		return "", fmt.Errorf("restricted VM07 %s/%s", rep.View, rep.Reason)
	}
	return "PASS_RESTRICTED_NORMALIZED_C_OVER_O", nil
}

type vi02Normalized struct {
	date      int64
	available int64
	ids       []string
	columns   [2][]float64
	target    []float64
}

func vi02Day(d VI02Day, freeze time.Time, split string, programs [2]vi02Program) (VI02DayReceipt, vi02Normalized, error) {
	dr := VI02DayReceipt{Event: d.Event}
	norm := vi02Normalized{date: d.Event.Unix(), available: d.Cutoff.Unix()}
	var qs []h.KHSEx679Query
	var records []h.KHSEx679Observation
	for _, row := range d.Rows {
		for j, id := range vi02Names {
			q := h.KHSEx679Query{ID: row.Asset + "-" + id, Instrument: row.Asset, Feature: id, Source: "VI02-frozen-synthetic", SchemaSHA: vi02SchemaSHA(), Unit: "price", Kind: "BAR", Resolution: time.Hour, MaxAge: time.Hour, Cutoff: d.Cutoff}
			q.ExpectedSHA = h.KHSEx679QuerySHA(q)
			qs = append(qs, q)
			rec := h.KHSEx679Observation{ID: q.ID, Instrument: q.Instrument, Feature: q.Feature, Source: q.Source, SchemaSHA: q.SchemaSHA, Unit: q.Unit, Kind: q.Kind, EventAt: d.Event.Add(-time.Hour), CloseAt: d.Event, AvailableAt: row.Available[j], Known: row.Present[j]}
			if rec.Known {
				rec.Value = row.OHLC[j]
				identity := rec
				identity.Value = 0
				rec.EvidenceSHA, _ = vi02Hash("VI02/synthetic-observation", struct {
					Metadata  h.KHSEx679Observation
					ValueBits uint64
				}{identity, math.Float64bits(rec.Value)})
			}
			records = append(records, rec)
		}
	}
	results, e := h.KHSEx679Join(qs, records)
	if e != nil {
		return dr, norm, e
	}
	data := make([]float64, len(results))
	mask := make([]bool, len(results))
	availability := make([]time.Time, len(results))
	for i, r := range results {
		if r.Status == "OK" {
			data[i] = r.Observation.Value
			mask[i] = true
			availability[i] = r.Observation.AvailableAt
		}
	}
	sourceSHA, _ := vi02Hash("VI02/PIT-visible-receipts", results)
	spec := h.KHSEx678TensorSpec{UniverseID: "VI02-four-synthetic-assets", SchemaSHA: vi02SchemaSHA(), SourceSHA: sourceSHA, Cutoff: d.Cutoff}
	for _, id := range vi02Names {
		spec.Features = append(spec.Features, h.KHSEx678FeatureSpec{ID: id, Unit: "price", Resolution: time.Hour, Lookback: 1})
	}
	tensor, e := h.KHSEx678NewFrozenTensor(spec, vi02Assets(), []time.Time{d.Event}, data, mask, availability)
	if e != nil {
		return dr, norm, e
	}
	_, frozenAvailable, tsha, ok := tensor.KHSEx678FrozenDescriptor()
	if !ok || tsha == "" {
		return dr, norm, fmt.Errorf("no frozen tensor descriptor")
	}
	dr.TensorSHA = tsha
	// Actual caller-mask/data/availability isolation probe before reading tensor.
	for i := range data {
		data[i] = -123
		mask[i] = !mask[i]
		availability[i] = time.Time{}
	}
	allKnown := true
	var firstErr error
	for i, row := range d.Rows {
		rr := VI02RowReceipt{Asset: row.Asset, Split: split, Event: d.Event, PIT: append([]h.KHSEx679Result(nil), results[i*4:i*4+4]...), TargetKnown: row.TargetPresent && !row.TargetAvailable.After(freeze)}
		in := vi02Inputs{obs: map[string][]s.KILFEDSLVMV0Observation{}}
		for j, id := range vi02Names {
			k := i*4 + j
			v, present, er := tensor.GetByIDs(row.Asset, id, 0)
			if er != nil {
				return dr, norm, er
			}
			result := results[k]
			expected := result.Status == "OK"
			if present != expected || present && (v != result.Observation.Value || !frozenAvailable[k].Equal(result.Observation.AvailableAt)) {
				return dr, norm, fmt.Errorf("tensor alias/PIT mismatch")
			}
			at := frozenAvailable[k]
			if !present {
				at = d.Event
				// A missing tensor slot carries no value. Preserve the actual source
				// arrival only to classify unknown; never consume its unavailable value.
				if row.Available[j].After(d.Cutoff) {
					at = row.Available[j]
				}
				v = 0
			}
			in.vm = append(in.vm, s.KILVM04Input{ID: id, Kind: s.KILVM04SourceObservation, EventAt: d.Event, AvailableAt: at, Unit: s.KILVM04Unit{Price: 1}, Present: present, Value: v})
			in.obs[id] = []s.KILFEDSLVMV0Observation{{Event: d.Event.UnixMilli(), Available: at.UnixMilli(), Value: vi02Num(1, present, v)}}
			bars := 0
			if present {
				bars = 1
			}
			in.features = append(in.features, s.KILMT04Feature{ID: id, Schema: vi02Schema, Version: "v1", Type: s.KILMT04Type{Kind: "number", Unit: [3]int8{1, 0, 0}}, EventAt: d.Event, AvailableAt: at, AvailableBars: bars})
		}
		for j, p := range programs {
			x, er := vi02Eval(p, in, d.Cutoff, j == 1)
			rr.Factors[j] = x
			if er != nil {
				allKnown = false
				rr.Reason = "EVALUATOR_ERROR"
				if firstErr == nil {
					firstErr = er
				}
			} else if !x.Known {
				allKnown = false
				rr.Reason = "FACTOR_UNKNOWN"
			}
			norm.columns[j] = append(norm.columns[j], x.Value)
		}
		if !rr.TargetKnown {
			allKnown = false
			rr.Reason = "TARGET_UNKNOWN"
		}
		if row.TargetAvailable.Unix() > norm.available {
			norm.available = row.TargetAvailable.Unix()
		}
		norm.ids = append(norm.ids, fmt.Sprintf("%s-%d", row.Asset, d.Event.Unix()))
		norm.target = append(norm.target, row.Target)
		dr.Rows = append(dr.Rows, rr)
	}
	if !allKnown {
		return dr, vi02Normalized{}, firstErr
	}
	varied := false
	for _, v := range norm.target[1:] {
		if v != norm.target[0] {
			varied = true
		}
	}
	if !varied {
		for i := range dr.Rows {
			dr.Rows[i].Reason = "CONSTANT_TARGET_UNKNOWN"
		}
		return dr, vi02Normalized{}, nil
	}
	for j, p := range programs {
		req := s.KILCG01Request{CohortID: fmt.Sprintf("VI02-%s-%d", split, norm.date), DatasetVersion: tsha, EvaluatorID: "VI02-factor-" + p.exprSHA, EvaluatorVersion: vi02Norm}
		// The evaluator ID must fit CG01's cap (SHA and prefix).
		for i, id := range norm.ids {
			req.Rows = append(req.Rows, s.KILCG01Row{ID: id, Present: true, Value: norm.columns[j][i]})
		}
		result, er := s.KILCG01NormalizeCohort(req)
		if er != nil {
			if er == s.KILCG01ErrUnknown {
				for i := range dr.Rows {
					dr.Rows[i].Reason = "DEGENERATE_NORMALIZATION_UNKNOWN"
				}
				return dr, vi02Normalized{}, nil
			}
			return dr, vi02Normalized{}, er
		}
		norm.columns[j] = result.Unit
		dr.NormalizationSHA[j] = result.ReceiptSHA256
	}
	return dr, norm, nil
}

func vi02Fit(train []vi02Normalized, freeze time.Time, trainSHA string, programs [2]vi02Program, n int) (s.KILNE18Solution, s.KILAP01KILPoolAP01Snapshot, error) {
	var z s.KILAP01KILPoolAP01Snapshot
	m := s.KILNE18Matrix{Source: trainSHA, AvailableAtUTC: freeze}
	var factors []s.KILAP01KILPoolAP01Factor
	for j := 0; j < n; j++ {
		m.Features = append(m.Features, programs[j].exprSHA)
		digest, err := vi02Hash("VI02/frozen-factor-definition", struct {
			ID     string
			RPN    []s.KILFEDSLTokenV0
			Native []s.KILVM04Instruction
		}{programs[j].exprSHA, programs[j].rpn, programs[j].native})
		if err != nil {
			return s.KILNE18Solution{}, z, err
		}
		factors = append(factors, s.KILAP01KILPoolAP01Factor{FactorID: programs[j].exprSHA, Digest: digest})
	}
	for _, d := range train {
		for i, id := range d.ids {
			var row []float64
			for j := 0; j < n; j++ {
				row = append(row, d.columns[j][i])
			}
			m.Rows = append(m.Rows, row)
			m.RowIDs = append(m.RowIDs, id)
			m.Targets = append(m.Targets, d.target[i])
		}
	}
	// Actual direct solve only. Frozen TRAIN rows/cutoff and fixed lambda.
	fit, status, reason := s.KILNE18FitDirect(m, vi02Lambda, s.KILNE18Limits{MaxRows: 8, MaxFeatures: 2, MaxWork: 512, MaxCondition: 1e6})
	if status != s.KILNE18StatusOK {
		return fit, z, fmt.Errorf("fit %s: %s", status, reason)
	}
	fitID, e := vi02Hash("VI02/train-fit", struct {
		Train    string
		Solution s.KILNE18Solution
	}{trainSHA, fit})
	if e != nil {
		return fit, z, e
	}
	pool, e := s.KILAP01KILPoolAP01NewSnapshot(factors, fit.Beta, s.KILAP01KILPoolAP01SchemaV0, 2, s.KILAP01KILPoolAP01Identity{ScalerID: vi02Norm, FitID: fitID, CohortID: trainSHA, CostID: "synthetic-loss-no-cost", EvaluatorID: "LC02-v1"}, 1)
	return fit, pool, e
}
func vi02CG02(cohort string, ids []string, a, b []float64) (s.KILCG02Result, error) {
	r := s.KILCG02PearsonUnitDot(s.KILCG02Input{CohortID: cohort, Normalization: s.KILCG02NormalizationCenteredUnitL2, RowIDs: ids, Left: a, Right: b})
	if r.Status != s.KILCG02StatusKnown {
		return r, fmt.Errorf("CG02 UNKNOWN: %s", r.Reason)
	}
	return r, nil
}
func vi02Normalize(ids []string, values []float64, cohort, dataset, purpose string) ([]float64, error) {
	req := s.KILCG01Request{CohortID: cohort, DatasetVersion: dataset, EvaluatorID: purpose, EvaluatorVersion: vi02Norm}
	for i, id := range ids {
		req.Rows = append(req.Rows, s.KILCG01Row{ID: id, Present: true, Value: values[i]})
	}
	r, e := s.KILCG01NormalizeCohort(req)
	return r.Unit, e
}
func vi02Evaluate(dev []vi02Normalized, freeze time.Time, devSHA string, fit s.KILNE18Solution, pool s.KILAP01KILPoolAP01Snapshot) (VI02Arm, error) {
	arm := VI02Arm{Fit: fit, PoolSHA: s.KILAP01KILPoolAP01Digest(pool)}
	factors := s.KILAP01KILPoolAP01Factors(pool)
	w := s.KILAP01KILPoolAP01Coefficients(pool)
	n := len(factors)
	if n != len(w) || n < 1 || n > 2 || !reflect.DeepEqual(w, fit.Beta) {
		return arm, fmt.Errorf("pool/fit mismatch")
	}
	var ids, vals []string
	for _, f := range factors {
		ids = append(ids, f.FactorID)
		v, e := vi02Hash("VI02/normalized-factor", struct{ Factor, Data, Norm string }{f.Digest, devSHA, vi02Norm})
		if e != nil {
			return arm, e
		}
		vals = append(vals, v)
	}
	p := s.KILLC02Plan{KILLC02LC01Plan: s.KILLC01Plan{KILLC01CohortID: devSHA, KILLC01FactorIDs: ids, KILLC01AsOfDate: freeze.Unix(), KILLC01Purpose: s.KILLC01PurposeEvaluation, KILLC01WeightsMode: s.KILLC01WeightsEqualDate}, KILLC02NormalizationID: vi02Norm, KILLC02FactorValueIDs: vals, KILLC02TargetID: "synthetic-matured-target-v1", KILLC02TargetNormalizationID: "raw-target-v1"}
	var days []s.KILLC02Day
	for _, d := range dev {
		p.KILLC02LC01Plan.KILLC01EligibleDates = append(p.KILLC02LC01Plan.KILLC01EligibleDates, d.date)
		p.KILLC02Support = append(p.KILLC02Support, s.KILLC02DateSupport{KILLC02Date: d.date, KILLC02RowIDs: d.ids})
		var rows [][]float64
		prediction := make([]float64, len(d.ids))
		for i := range d.ids {
			var row []float64
			for j := 0; j < n; j++ {
				row = append(row, d.columns[j][i])
				prediction[i] += w[j] * d.columns[j][i]
			}
			rows = append(rows, row)
		}
		days = append(days, s.KILLC02Day{KILLC02LC01Day: s.KILLC01Day{KILLC01CohortID: devSHA, KILLC01Date: d.date, KILLC01FactorIDs: ids, KILLC01Rows: rows, KILLC01Target: d.target}, KILLC02AvailableAt: d.available, KILLC02NormalizationID: vi02Norm, KILLC02FactorValueIDs: vals, KILLC02TargetID: p.KILLC02TargetID, KILLC02TargetNormalizationID: p.KILLC02TargetNormalizationID, KILLC02RowIDs: d.ids})
		// Diagnostics only: normalize the observed target and actual frozen-weight
		// prediction on this DEV cross-section. Never use these diagnostics to fit.
		cohort := fmt.Sprintf("VI02-dev-%d", d.date)
		target, e := vi02Normalize(d.ids, d.target, cohort, devSHA, "CG-target")
		if e != nil {
			return arm, e
		}
		pred, e := vi02Normalize(d.ids, prediction, cohort, devSHA, "CG-prediction")
		if e != nil {
			return arm, e
		}
		pear, e := vi02CG02(cohort, d.ids, pred, target)
		if e != nil {
			return arm, e
		}
		arm.Pearson = append(arm.Pearson, pear)
		cols := d.columns[:n]
		corr := make([][]float64, n)
		cross := make([]float64, n)
		for j := 0; j < n; j++ {
			corr[j] = make([]float64, n)
			x, err := vi02CG02(cohort, d.ids, cols[j], target)
			if err != nil {
				return arm, err
			}
			cross[j] = x.Correlation
			for k := 0; k < n; k++ {
				x, err := vi02CG02(cohort, d.ids, cols[j], cols[k])
				if err != nil {
					return arm, err
				}
				corr[j][k] = x.Correlation
			}
		}
		combo := s.KILCG03CombinationIC(s.KILCG03Input{CohortID: cohort, Normalization: s.KILCG03NormalizationCenteredUnitL2, RowIDs: d.ids, Columns: cols, Target: target, Correlation: corr, CrossCorr: cross, Weights: w})
		if combo.Status != s.KILCG03StatusKnown || math.Abs(combo.CombinedIC-pear.Correlation) > 1e-8 {
			return arm, fmt.Errorf("CG03 vs actual prediction diagnostic mismatch: %s", combo.Reason)
		}
		arm.Combined = append(arm.Combined, combo)
	}
	weight := s.KILLC02Weights{KILLC02FactorIDs: ids, KILLC02FactorValueIDs: vals, KILLC02NormalizationID: vi02Norm, KILLC02TargetID: p.KILLC02TargetID, KILLC02TargetNormalizationID: p.KILLC02TargetNormalizationID, KILLC02Values: w}
	matrix, e := s.KILLC02BuildMatrix(p, days)
	if e != nil {
		return arm, e
	}
	arm.Loss, e = s.KILLC02Reconcile(p, days, weight, matrix, s.KILLC02Tolerance{KILLC02Absolute: 1e-12, KILLC02Relative: 1e-10})
	if e != nil {
		return arm, e
	}
	arm.EvidenceSHA, e = vi02Hash("VI02/actual-dev-evaluation", arm)
	return arm, e
}

func vi02RL(r VI02Report, f VI02Fixture, dev []vi02Normalized, pool s.KILAP01KILPoolAP01Snapshot, program vi02Program) (s.KILRL14Report, error) {
	var zero s.KILRL14Report
	evalSHA, _ := vi02Hash("VI02/eval", struct {
		Objective, Normalization string
		Lambda                   float64
	}{"negative-date-weighted-row-SSE", vi02Norm, vi02Lambda})
	costSHA, _ := vi02Hash("VI02/cost", "synthetic objective; no execution costs or fills")
	plan := s.KILRL14Plan{Version: s.KILRL14Version, ExperimentID: "VI02-frozen-conformance", Purpose: "DEVELOPMENT", Synthetic: true, DataSHA: r.DataSHA, SchemaSHA: vi02SchemaSHA(), EvaluatorSHA: evalSHA, CostSHA: costSHA, BaselinePoolSHA: r.Baseline.PoolSHA, BaselineEvidenceSHA: r.Baseline.EvidenceSHA, BaselineScore: -r.Baseline.Loss.KILLC02DirectSSE, DevelopmentCutoff: f.DevFreeze.UnixMilli(), ReviewCutoff: f.Review.UnixMilli(), Seed: 41, TrialsPerArm: 1, MaxActions: vi02ArmActions, MaxEvaluationWork: 8, MaxWorkPerArm: vi02ArmActions + 8, Vocabulary: []s.KILRL14Operand{{Token: "C", Kind: "FEATURE", Unit: "PRICE", FeatureID: "C"}, {Token: "O", Kind: "FEATURE", Unit: "PRICE", FeatureID: "O"}}}
	ph, e := s.KILRL14PlanSHA(plan)
	if e != nil {
		return zero, e
	}
	var arms []s.KILRL14Arm
	if len(r.Candidate.Fit.Features) != 2 || r.Candidate.Fit.Features[1] != program.exprSHA {
		return zero, fmt.Errorf("RL candidate program not fitted")
	}
	trace := []s.KILRL14Token{s.KILRL14TokenBegin}
	for _, token := range program.rpn[1 : len(program.rpn)-1] {
		if token.Op == "" {
			v, ok := token.Value.(s.KILFEDSL02Feature)
			if !ok || (v.ID != "C" && v.ID != "O") {
				return zero, fmt.Errorf("unexpected RL terminal")
			}
			trace = append(trace, s.KILRL14Token(v.ID))
		} else if token.Op == "div" {
			trace = append(trace, s.KILRL14TokenDiv)
		} else {
			return zero, fmt.Errorf("unexpected RL operation")
		}
	}
	trace = append(trace, s.KILRL14TokenSEP, s.KILRL14TokenEND)
	if len(trace) != vi02ArmActions {
		return zero, fmt.Errorf("RL action count mismatch")
	}
	// All 3 labels are fixed trace conformance only, not competing policies:
	// singleton legal masks constrain the same predeclared C/O candidate.
	// Actual DEV evaluation is replayed separately for each terminal receipt.
	for _, kind := range []string{s.KILRL14Random, s.KILRL14Proposal, s.KILRL14Toy} {
		var actions []s.KILRL14Action
		for j, t := range trace {
			mask := []s.KILRL14Token{t}
			if kind == s.KILRL14Random {
				choice, err := s.KILRL14RandomChoice(ph, plan.Seed, 1, j+1, mask)
				if err != nil || choice != t {
					return zero, fmt.Errorf("seeded singleton mask: %v", err)
				}
			}
			actions = append(actions, s.KILRL14Action{Token: t, Mask: mask})
		}
		th, err := s.KILRL14TraceSHA(plan, kind, 1, actions)
		if err != nil {
			return zero, err
		}
		pr, err := s.KILRL14ProgramSHA(plan, actions)
		if err != nil {
			return zero, err
		}
		actual, err := vi02Evaluate(dev, f.DevFreeze, r.DevSHA, r.Candidate.Fit, pool)
		if err != nil {
			return zero, err
		}
		if actual.EvidenceSHA != r.Candidate.EvidenceSHA || !reflect.DeepEqual(actual, r.Candidate) {
			return zero, fmt.Errorf("deterministic actual evaluation disagreed")
		}
		receipt := s.KILRL14Receipt{ID: kind + "-1", PlanSHA: ph, TraceSHA: th, ProgramSHA: pr, DataSHA: plan.DataSHA, SchemaSHA: plan.SchemaSHA, EvaluatorSHA: plan.EvaluatorSHA, CostSHA: plan.CostSHA, BaselinePoolSHA: plan.BaselinePoolSHA, BaselineEvidenceSHA: plan.BaselineEvidenceSHA, CandidatePoolSHA: actual.PoolSHA, EvidenceSHA: actual.EvidenceSHA, Outcome: s.KILRL14Evaluated, BaselineScore: plan.BaselineScore, CandidateScore: -actual.Loss.KILLC02DirectSSE, DevelopmentCutoff: plan.DevelopmentCutoff, EvaluatedAt: f.Review.UnixMilli(), WorkUnits: actual.Loss.KILLC02TotalRows}
		receipt.ReceiptSHA = s.KILRL14ReceiptSHA(receipt)
		arms = append(arms, s.KILRL14Arm{Kind: kind, Trials: []s.KILRL14Trial{{Actions: actions, Receipt: &receipt}}})
	}
	return s.KILRL14Audit(plan, ph, arms)
}

// RunVI02 is a deterministic, synthetic-only adapter. Every planned row is
// archived on UNKNOWN; incomplete support rejects the entire comparison,
// rather than filtering rows or changing train/development denominators.
func RunVI02(f VI02Fixture) (VI02Report, error) {
	r := VI02Report{Status: "HOLD", FullNativeVM07: "UNSUPPORTED_FOUR_FEATURE_NATIVE_TRACE", RLTracePolicy: "FIXED_SINGLETON_TRACE_CONFORMANCE_NOT_POLICY_COMPARISON", RLWorkUnit: "one DEV row residual evaluated per replay, not total operations or measured runtime"}
	if e := vi02Validate(f); e != nil {
		return vi02Fail(r, "INVALID_FIXTURE", e)
	}
	var e error
	r.DataSHA, e = vi02Hash("VI02/frozen-input", struct {
		Train, Dev                     []vi02FrozenDay
		TrainFreeze, DevFreeze, Review time.Time
	}{vi02FrozenDays(f.Train), vi02FrozenDays(f.Dev), f.TrainFreeze, f.DevFreeze, f.Review})
	if e != nil {
		return vi02Fail(r, "INPUT_HASH", e)
	}
	r.TrainSHA, e = vi02Hash("VI02/train-only", struct {
		Days   []vi02FrozenDay
		Freeze time.Time
	}{vi02FrozenDays(f.Train), f.TrainFreeze})
	if e != nil {
		return vi02Fail(r, "TRAIN_HASH", e)
	}
	r.DevSHA, e = vi02Hash("VI02/development-only", struct {
		Days   []vi02FrozenDay
		Freeze time.Time
	}{vi02FrozenDays(f.Dev), f.DevFreeze})
	if e != nil {
		return vi02Fail(r, "DEV_HASH", e)
	}
	var programs [2]vi02Program
	for i := range programs {
		programs[i], e = vi02Compile(i == 1)
		if e != nil {
			return vi02Fail(r, "COMPILE", e)
		}
	}
	var train, dev []vi02Normalized
	var failure error
	for i, d := range append(append([]VI02Day(nil), f.Train...), f.Dev...) {
		split, freeze := "TRAIN", f.TrainFreeze
		if i >= 2 {
			split, freeze = "DEV", f.DevFreeze
		}
		dr, n, err := vi02Day(d, freeze, split, programs)
		r.Days = append(r.Days, dr)
		if err != nil && failure == nil {
			failure = err
		}
		if len(n.ids) == 0 {
			continue
		}
		if i < 2 {
			train = append(train, n)
		} else {
			dev = append(dev, n)
		}
	}
	if failure != nil {
		return vi02Fail(r, "STAGE_FAILURE", failure)
	}
	if len(train) != 2 || len(dev) != 2 {
		return vi02Fail(r, "UNKNOWN_INCOMPLETE_COHORT", nil)
	}
	// Nonredundancy is established on frozen TRAIN normalized columns only.
	for _, d := range train {
		c, err := vi02CG02(fmt.Sprintf("VI02-train-%d", d.date), d.ids, d.columns[0], d.columns[1])
		if err != nil {
			return vi02Fail(r, "TRAIN_NONREDUNDANCY_UNKNOWN", err)
		}
		if math.Abs(c.Correlation) < 1-1e-8 {
			r.TrainNonRedundant = true
		}
	}
	if !r.TrainNonRedundant {
		return vi02Fail(r, "UNKNOWN_REDUNDANT_TRAIN_FACTORS", nil)
	}
	bf, bp, e := vi02Fit(train, f.TrainFreeze, r.TrainSHA, programs, 1)
	if e != nil {
		return vi02Fail(r, "BASELINE_FIT", e)
	}
	cf, cp, e := vi02Fit(train, f.TrainFreeze, r.TrainSHA, programs, 2)
	if e != nil {
		return vi02Fail(r, "CANDIDATE_FIT", e)
	}
	r.Baseline, e = vi02Evaluate(dev, f.DevFreeze, r.DevSHA, bf, bp)
	if e != nil {
		return vi02Fail(r, "BASELINE_EVAL", e)
	}
	r.Candidate, e = vi02Evaluate(dev, f.DevFreeze, r.DevSHA, cf, cp)
	if e != nil {
		return vi02Fail(r, "CANDIDATE_EVAL", e)
	}
	r.RL, e = vi02RL(r, f, dev, cp, programs[1])
	if e != nil {
		return vi02Fail(r, "RL14", e)
	}
	if r.RL.Status != s.KILRL14FixtureOnly {
		return vi02Fail(r, "RL14_HOLD", nil)
	}
	r.Status = "SYNTHETIC_FIXTURE_ONLY"
	r.ReceiptSHA, e = vi02Hash("VI02/report/v1", r)
	return r, e
}
