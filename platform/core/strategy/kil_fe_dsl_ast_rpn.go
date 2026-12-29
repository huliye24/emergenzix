package strategy

import (
	"errors"
	"math"
)

// KILFEDSLNodeV0 and KILFEDSLTokenV0 are portable expression shapes. Although
// their public fields preserve the historical fixture API, callers must treat
// inputs as frozen throughout a conversion. Successful outputs have no
// mutable reference to their input. Operator Value must be nil, terminals
// contain exactly one allowlisted scalar/typed value and no children.
type KILFEDSLNodeV0 struct {
	Op       string
	Value    interface{}
	Children []*KILFEDSLNodeV0
}

type KILFEDSLTokenV0 struct {
	Op    string
	Value interface{}
}

// Legacy limits are kept for old unframed helpers. Canonical token streams
// consume two additional slots for BEGIN and END.
const (
	MaxDepthV0              = 1000
	MaxTokensV0             = 1000
	KILFEDSL02Begin         = "BEGIN"
	KILFEDSL02End           = "END"
	KILFEDSL02MaxIdentifier = 64
)

type KILFEDSL02Unit string

const (
	KILFEDSL02Dimensionless KILFEDSL02Unit = "dimensionless"
	KILFEDSL02Price         KILFEDSL02Unit = "price"
	KILFEDSL02Volume        KILFEDSL02Unit = "volume"
	KILFEDSL02Series        KILFEDSL02Unit = "series"
	KILFEDSL02Boolean       KILFEDSL02Unit = "boolean"
)

// Distinct Go terminal types preserve exact literal identity. Numeric
// quantities cannot carry series/boolean units. A feature reference carries
// its declared unit, but this structural converter cannot establish whether
// the feature is actually available at an evaluation time.
type KILFEDSL02Quantity struct {
	Value float64
	Unit  KILFEDSL02Unit
}

type KILFEDSL02Feature struct {
	ID   string
	Unit KILFEDSL02Unit
}

type KILFEDSL02WindowUnit string

const (
	KILFEDSL02Bars         KILFEDSL02WindowUnit = "bars"
	KILFEDSL02Milliseconds KILFEDSL02WindowUnit = "ms"
	KILFEDSL02Seconds      KILFEDSL02WindowUnit = "s"
	KILFEDSL02Minutes      KILFEDSL02WindowUnit = "m"
	KILFEDSL02Hours        KILFEDSL02WindowUnit = "h"
	KILFEDSL02Days         KILFEDSL02WindowUnit = "d"
)

// A window is a positive trailing-lookback quantity; its original count and
// unit are retained, never replaced with an assumed number of bars. Semantic
// operator signature, feature availability and grid alignment remain
// responsibilities of the later FE01/DSL adapters, not this converter.
type KILFEDSL02Window struct {
	Count int64
	Unit  KILFEDSL02WindowUnit
}

// Root depth is one, node count excludes markers, and MaxTokens includes
// both markers. Each limit must be positive and within the legacy hard cap.
type KILFEDSL02Limits struct {
	MaxDepth  int
	MaxNodes  int
	MaxTokens int
}

// KILFEDSL02Codec owns a private copy of the caller's frozen arity table.
// It has no evaluator, external access or mutable per-call global state.
// A zero value is invalid; use KILFEDSL02NewCodec.
type KILFEDSL02Codec struct {
	KILFEDSL02arity  map[string]int
	KILFEDSL02limits KILFEDSL02Limits
}

func KILFEDSL02Identifier(s string) bool {
	if len(s) == 0 || len(s) > KILFEDSL02MaxIdentifier {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			continue
		}
		if i > 0 && ((c >= '0' && c <= '9') || c == '_' || c == '.' || c == ':' || c == '-') {
			continue
		}
		return false
	}
	return true
}

func KILFEDSL02NewCodec(arity map[string]int, limits KILFEDSL02Limits) (*KILFEDSL02Codec, error) {
	if limits.MaxDepth <= 0 || limits.MaxDepth > MaxDepthV0 ||
		limits.MaxNodes <= 0 || limits.MaxNodes > MaxTokensV0 ||
		limits.MaxTokens < 3 || limits.MaxTokens > MaxTokensV0+2 {
		return nil, errors.New("invalid AST/RPN limits")
	}
	// A non-nil empty table is a valid terminal-only grammar: absence of
	// a table is not an implicit grant of authority to use default opcodes.
	if arity == nil || len(arity) > MaxTokensV0 {
		return nil, errors.New("missing or oversized opcode arity table")
	}
	frozen := make(map[string]int, len(arity))
	for op, n := range arity {
		if !KILFEDSL02Identifier(op) || op == KILFEDSL02Begin || op == KILFEDSL02End ||
			n <= 0 || n >= MaxTokensV0 {
			return nil, errors.New("invalid opcode arity entry")
		}
		frozen[op] = n
	}
	return &KILFEDSL02Codec{KILFEDSL02arity: frozen, KILFEDSL02limits: limits}, nil
}

func KILFEDSL02FeatureUnit(unit KILFEDSL02Unit) bool {
	switch unit {
	case KILFEDSL02Dimensionless, KILFEDSL02Price, KILFEDSL02Volume, KILFEDSL02Series, KILFEDSL02Boolean:
		return true
	}
	return false
}

func KILFEDSL02ValidateWindow(w KILFEDSL02Window) bool {
	if w.Count <= 0 {
		return false
	}
	// Guard the representation boundary without translating the value.
	// Physical units must fit in signed int64 nanoseconds; a bar count
	// stays a positive int64 (a grid is not supplied to this converter).
	const KILFEDSL02MaxInt64 = int64(1<<63 - 1)
	var multiplier int64
	switch w.Unit {
	case KILFEDSL02Bars:
		multiplier = 1
	case KILFEDSL02Milliseconds:
		multiplier = 1_000_000
	case KILFEDSL02Seconds:
		multiplier = 1_000_000_000
	case KILFEDSL02Minutes:
		multiplier = 60_000_000_000
	case KILFEDSL02Hours:
		multiplier = 3_600_000_000_000
	case KILFEDSL02Days:
		multiplier = 86_400_000_000_000
	default:
		return false
	}
	return w.Count <= KILFEDSL02MaxInt64/multiplier
}

// Reject arbitrary interface values (maps, slices, pointers, callbacks,
// untyped strings, aliases and nil). Nil/missing is an error, never zero.
// Built-in int/int64/float64/bool are retained as distinct legacy scalars;
// typed feature/quantity/window values are copied by value.
func KILFEDSL02Terminal(v interface{}) bool {
	switch x := v.(type) {
	case int, int64, bool:
		return true
	case float64:
		return !math.IsNaN(x) && !math.IsInf(x, 0)
	case KILFEDSL02Quantity:
		return !math.IsNaN(x.Value) && !math.IsInf(x.Value, 0) &&
			(x.Unit == KILFEDSL02Dimensionless || x.Unit == KILFEDSL02Price || x.Unit == KILFEDSL02Volume)
	case KILFEDSL02Feature:
		return KILFEDSL02Identifier(x.ID) && KILFEDSL02FeatureUnit(x.Unit)
	case KILFEDSL02Window:
		return KILFEDSL02ValidateWindow(x)
	default:
		return false
	}
}

// KILFEDSL02ASTToRPN validates and emits canonical BEGIN/postorder/END
// framing. A repeated pointer (including a shared DAG subtree) is illegal:
// this task handles trees, not DAG interning. Budgets are checked before
// visiting children or appending tokens, and failures return nil.
func (c *KILFEDSL02Codec) KILFEDSL02ASTToRPN(root *KILFEDSLNodeV0) ([]KILFEDSLTokenV0, error) {
	if c == nil || c.KILFEDSL02arity == nil {
		return nil, errors.New("invalid AST/RPN codec")
	}
	limits := c.KILFEDSL02limits
	seen := make(map[*KILFEDSLNodeV0]bool)
	out := []KILFEDSLTokenV0{{Op: KILFEDSL02Begin}}
	var walk func(*KILFEDSLNodeV0, int) error
	walk = func(node *KILFEDSLNodeV0, depth int) error {
		if node == nil {
			return errors.New("missing AST node")
		}
		if depth > limits.MaxDepth {
			return errors.New("AST depth limit exceeded")
		}
		if seen[node] {
			return errors.New("cycle or shared AST node")
		}
		// Every visited node emits exactly one interior token. Reserve
		// both markers before visiting this node, including an ancestor
		// whose postorder token has not yet been appended.
		if len(seen) >= limits.MaxNodes || len(seen) >= limits.MaxTokens-2 {
			return errors.New("AST node or token limit exceeded")
		}
		seen[node] = true
		if node.Op == "" {
			if len(node.Children) != 0 || !KILFEDSL02Terminal(node.Value) {
				return errors.New("invalid AST terminal")
			}
		} else {
			if !KILFEDSL02Identifier(node.Op) || node.Value != nil {
				return errors.New("invalid AST opcode or payload")
			}
			arity, ok := c.KILFEDSL02arity[node.Op]
			if !ok || len(node.Children) != arity {
				return errors.New("unknown opcode or wrong AST arity")
			}
			for _, child := range node.Children {
				if err := walk(child, depth+1); err != nil {
					return err
				}
			}
		}
		out = append(out, KILFEDSLTokenV0{Op: node.Op, Value: node.Value})
		return nil
	}
	if err := walk(root, 1); err != nil {
		return nil, err
	}
	out = append(out, KILFEDSLTokenV0{Op: KILFEDSL02End})
	return out, nil
}

type KILFEDSL02StackEntry struct {
	KILFEDSL02node  *KILFEDSLNodeV0
	KILFEDSL02depth int
}

// KILFEDSL02RPNToAST reconstructs a fresh tree by popping operands as an
// ordered suffix, preserving left/right order for noncommutative operators.
// It admits exactly one leading BEGIN and one trailing END with no payloads;
// embedded/extra markers, oversized input, empty expressions and malformed
// values are rejected before a result can escape.
func (c *KILFEDSL02Codec) KILFEDSL02RPNToAST(tokens []KILFEDSLTokenV0) (*KILFEDSLNodeV0, error) {
	if c == nil || c.KILFEDSL02arity == nil {
		return nil, errors.New("invalid AST/RPN codec")
	}
	limits := c.KILFEDSL02limits
	if len(tokens) < 3 || len(tokens) > limits.MaxTokens || len(tokens)-2 > limits.MaxNodes {
		return nil, errors.New("RPN token or node limit/framing violation")
	}
	if tokens[0].Op != KILFEDSL02Begin || tokens[0].Value != nil ||
		tokens[len(tokens)-1].Op != KILFEDSL02End || tokens[len(tokens)-1].Value != nil {
		return nil, errors.New("invalid RPN marker sequence")
	}
	stack := make([]KILFEDSL02StackEntry, 0, len(tokens)-2)
	for _, tok := range tokens[1 : len(tokens)-1] {
		if tok.Op == "" {
			if !KILFEDSL02Terminal(tok.Value) {
				return nil, errors.New("invalid RPN terminal")
			}
			stack = append(stack, KILFEDSL02StackEntry{&KILFEDSLNodeV0{Value: tok.Value}, 1})
			continue
		}
		if !KILFEDSL02Identifier(tok.Op) || tok.Value != nil {
			return nil, errors.New("invalid RPN opcode or payload")
		}
		arity, ok := c.KILFEDSL02arity[tok.Op]
		if !ok {
			return nil, errors.New("unknown RPN opcode or interior marker")
		}
		if len(stack) < arity {
			return nil, errors.New("RPN stack underflow")
		}
		start := len(stack) - arity
		depth := 0
		for _, child := range stack[start:] {
			if child.KILFEDSL02depth > depth {
				depth = child.KILFEDSL02depth
			}
		}
		// Check before allocating any children for this operator.
		if depth >= limits.MaxDepth {
			return nil, errors.New("RPN AST depth limit exceeded")
		}
		children := make([]*KILFEDSLNodeV0, arity)
		for i := range children {
			children[i] = stack[start+i].KILFEDSL02node
		}
		stack = stack[:start]
		stack = append(stack, KILFEDSL02StackEntry{
			&KILFEDSLNodeV0{Op: tok.Op, Children: children}, depth + 1,
		})
	}
	if len(stack) != 1 {
		return nil, errors.New("RPN expression does not have exactly one root")
	}
	return stack[0].KILFEDSL02node, nil
}

// The old unframed Add/Sub helpers are retained only as compatibility
// wrappers for existing callers. New users must supply their frozen table
// and use the framed methods above. There is no global mutable opcode map.
func KILFEDSL02LegacyCodec() *KILFEDSL02Codec {
	c, _ := KILFEDSL02NewCodec(map[string]int{"Add": 2, "Sub": 2}, KILFEDSL02Limits{
		MaxDepth: MaxDepthV0, MaxNodes: MaxTokensV0, MaxTokens: MaxTokensV0 + 2,
	})
	return c
}

func astToRPNV0(root *KILFEDSLNodeV0) ([]KILFEDSLTokenV0, error) {
	framed, err := KILFEDSL02LegacyCodec().KILFEDSL02ASTToRPN(root)
	if err != nil {
		return nil, err
	}
	return append([]KILFEDSLTokenV0(nil), framed[1:len(framed)-1]...), nil
}

func rpnToASTV0(tokens []KILFEDSLTokenV0) (*KILFEDSLNodeV0, error) {
	if len(tokens) == 0 || len(tokens) > MaxTokensV0 {
		return nil, errors.New("legacy RPN token limit")
	}
	framed := make([]KILFEDSLTokenV0, 0, len(tokens)+2)
	framed = append(framed, KILFEDSLTokenV0{Op: KILFEDSL02Begin})
	framed = append(framed, tokens...)
	framed = append(framed, KILFEDSLTokenV0{Op: KILFEDSL02End})
	return KILFEDSL02LegacyCodec().KILFEDSL02RPNToAST(framed)
}

// Compare canonical typed values bit-exactly (including signed zero) rather
// than using an unsafe interface comparison across arbitrary caller values.
func KILFEDSL02EqualValue(a, b interface{}) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if !KILFEDSL02Terminal(a) || !KILFEDSL02Terminal(b) {
		return false
	}
	switch x := a.(type) {
	case float64:
		y, ok := b.(float64)
		return ok && math.Float64bits(x) == math.Float64bits(y)
	case KILFEDSL02Quantity:
		y, ok := b.(KILFEDSL02Quantity)
		return ok && x.Unit == y.Unit && math.Float64bits(x.Value) == math.Float64bits(y.Value)
	default:
		// Both values have been validated as comparable immutable types.
		return a == b
	}
}

func (c *KILFEDSL02Codec) KILFEDSL02EqualAST(a, b *KILFEDSLNodeV0) bool {
	left, err := c.KILFEDSL02ASTToRPN(a)
	if err != nil {
		return false
	}
	right, err := c.KILFEDSL02ASTToRPN(b)
	if err != nil || len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i].Op != right[i].Op || !KILFEDSL02EqualValue(left[i].Value, right[i].Value) {
			return false
		}
	}
	return true
}

func equalASTV0(a, b *KILFEDSLNodeV0) bool {
	return KILFEDSL02LegacyCodec().KILFEDSL02EqualAST(a, b)
}
