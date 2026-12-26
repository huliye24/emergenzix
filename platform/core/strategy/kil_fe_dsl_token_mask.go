package strategy

import "sort"

// TokenID represents a unique identifier for a token in the KIL-FE DSL.
// The identifiers are intentionally simple and incremental.  They
// correspond one‑to‑one with the token strings that the GPT‑OSS
// decoder would emit.
//
// In a full implementation the tokens would be defined elsewhere
// and imported.  For the purposes of this kata we keep them in the
// same file to satisfy the test harness.
//
// The value 0 is reserved for an invalid or uninitialised token.

type TokenID int

const (
	// TokenNone is a sentinel value meaning "no token".
	TokenNone TokenID = iota
	// TokenPushInt pushes an integer literal onto the stack.
	TokenPushInt
	// TokenPushMoney pushes a money (before conversion) literal onto the stack.
	TokenPushMoney
	// TokenAdd adds the top two integer values.
	TokenAdd
	// TokenSub subtracts the top two integer values.
	TokenSub
	// TokenMul multiplies the top two integer values.
	TokenMul
	// TokenDiv divides the top two integer values.
	TokenDiv
	// TokenEnd terminates the program.
	TokenEnd
	// TokenUnknown represents an unknown or unrecognised token.
	TokenUnknown
)

// ValueType represents the type of a value that lives on the stack.
// In a real KIL‑FE DSL there could be many more types (price, size,
// volatility, ...).  For deterministic mask logic we only need two
// illustrative types.

type ValueType int

const (
	// ValueInt represents an integer value.
	ValueInt ValueType = iota
	// ValueMoney represents a monetary value.
	ValueMoney
)

// opSpec defines the signature of a binary operator: the concrete
// operand types, the return type and the number of operands.
// Additional information such as look‑ahead etc. is unnecessary for
// our deterministic mask.

type opSpec struct {
	// Return type of the operator.
	RetValue ValueType
	// Operand types expected from the stack, in order starting from the
	// position immediately below the operator.  For binary ops Position 0
	// refers to the 2nd item from top, Position 1 refers to the top
	// element.
	Ops []ValueType
}

// opSpecs maps a token to its operator specification.  Unary operators
// such as PushInt do not appear here.
var opSpecs = map[TokenID]opSpec{
	TokenAdd: {RetValue: ValueInt, Ops: []ValueType{ValueInt, ValueInt}},
	TokenSub: {RetValue: ValueInt, Ops: []ValueType{ValueInt, ValueInt}},
	TokenMul: {RetValue: ValueInt, Ops: []ValueType{ValueInt, ValueInt}},
	TokenDiv: {RetValue: ValueInt, Ops: []ValueType{ValueInt, ValueInt}},
}

// DSLState represents a snapshot of the program under construction.
// It contains the current value stack and the remaining budgetal
// constraints.  The model is deliberately minimal.

type DSLState struct {
	// Stack holds the value types of the partially constructed
	// postfix program.
	Stack []ValueType
	// RemainingTokens is the number of tokens still available to
	// append to the program.  The GPT‑OSS decoder will only request
	// a token when this number is positive.
	RemainingTokens int
	// RemainingBudget is a floating point budget that decreases with
	// each token.  The tests rarely touch this field but it is kept
	// to reflect the specified interface.
	RemainingBudget float64
}

// MaxDepth defines the maximum depth of the stack for a program.  In
// an actual implementation this would be derived from the frozen
// grammar and problem definition.  Here we use a small constant just
// to test depth enforcement.
const MaxDepth = 10

// NextTokenMask returns a slice of TokenIDs that are allowed given the
// current DSLState.  The slice is deterministic and sorted by token
// value so that tests can perform exact comparisons.
//
// The function never mutates the state.
func NextTokenMask(s DSLState) []TokenID {
	if s.RemainingBudget <= 0.0 {
		// No budget left: no more tokens are allowed.
		return nil
	}
	if s.RemainingTokens <= 0 {
		return nil
	}

	allowed := make([]TokenID, 0)
	stackSize := len(s.Stack)

	// Push operators are always available as long as we do not exceed
	// MaxDepth.
	if stackSize < MaxDepth {
		allowed = append(allowed, TokenPushInt, TokenPushMoney)
	}

	// Binary operators.  They may be applied only when the stack has
	// enough operands.
	for t, spec := range opSpecs {
		if stackSize < len(spec.Ops) {
			// Not enough operands.
			continue
		}
		// Check operand types match (top of stack is last element).
		match := true
		for i, typ := range spec.Ops {
			if s.Stack[stackSize-1-i] != typ {
				match = false
				break
			}
		}
		if match {
			allowed = append(allowed, t)
		}
	}

	// END is allowed only when the program is in a terminal state:
	// exactly one value on the stack and this is the last token.
	if stackSize == 1 && s.RemainingTokens == 1 {
		allowed = append(allowed, TokenEnd)
	}

	// Ensure deterministic order.
	sort.Slice(allowed, func(i, j int) bool { return allowed[i] < allowed[j] })

	return allowed
}
