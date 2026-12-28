package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"strconv"
)

const KILFE01Version = "v0"
const KILFE01MaxTokens = 64
const KILFE01MaxLookback = 64
const KILFE01MaxFeatures = 256

type KILFE01Type uint8

const (
	KILFE01Invalid KILFE01Type = iota
	KILFE01Series              // generic numeric scalar-series unit; distinct from price/volume
	KILFE01Price
	KILFE01Volume
	KILFE01Dimensionless
	KILFE01Boolean
)

type KILFE01Opcode uint8

const (
	KILFE01Operand KILFE01Opcode = iota
	KILFE01Add
	KILFE01Sub
	KILFE01Mul
	KILFE01Div
	KILFE01Eq
	KILFE01Neq
	KILFE01Lt
	KILFE01Le
	KILFE01Gt
	KILFE01Ge
	KILFE01Lag
	KILFE01LagFuture // reserved and always rejected in this causal grammar
	KILFE01TrailingSum
	KILFE01TrailingMean
)

type KILFE01Feature struct {
	ID   string
	Type KILFE01Type
}

// Operand: exactly one of FeatureID or Literal, Type required, Param zero.
// Operator: Type invalid/zero, no FeatureID/Literal; Param only for causal
// lag/trailing operations. Explicit schema prohibits unused field aliases.
type KILFE01Token struct {
	Type               KILFE01Type
	FeatureID, Literal string
	Op                 KILFE01Opcode
	Param              int
}
type KILFE01StackItem struct {
	Type     KILFE01Type
	Series   bool
	Lookback int // oldest referenced lag in samples, bounded including composition
}
type KILFE01Expression struct {
	tokens []KILFE01Token
	result KILFE01StackItem
	id     string
}

func (e *KILFE01Expression) KILFE01ID() string {
	if e == nil {
		return ""
	}
	return e.id
}
func (e *KILFE01Expression) KILFE01Tokens() []KILFE01Token {
	if e == nil {
		return nil
	}
	return append([]KILFE01Token(nil), e.tokens...)
}
func (e *KILFE01Expression) KILFE01Result() KILFE01StackItem {
	if e == nil {
		return KILFE01StackItem{}
	}
	return e.result
}

func KILFE01ValidType(t KILFE01Type) bool { return t >= KILFE01Series && t <= KILFE01Boolean }
func KILFE01FeatureID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for i, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
			continue
		}
		if i > 0 && (c >= '0' && c <= '9' || c == '_' || c == '.' || c == ':' || c == '-') {
			continue
		}
		return false
	}
	return true
}
func KILFE01Binary(op KILFE01Opcode, a, b KILFE01StackItem) (KILFE01StackItem, bool) {
	t := KILFE01Invalid
	switch op {
	case KILFE01Add, KILFE01Sub:
		if a.Type == b.Type && a.Type != KILFE01Boolean {
			t = a.Type
		}
	case KILFE01Mul:
		if a.Type != KILFE01Boolean && b.Type != KILFE01Boolean {
			if a.Type == KILFE01Dimensionless {
				t = b.Type
			} else if b.Type == KILFE01Dimensionless {
				t = a.Type
			}
		}
	case KILFE01Div:
		if a.Type != KILFE01Boolean && b.Type != KILFE01Boolean {
			if b.Type == KILFE01Dimensionless {
				t = a.Type
			} else if a.Type == b.Type {
				t = KILFE01Dimensionless
			}
		}
	case KILFE01Eq, KILFE01Neq:
		if a.Type == b.Type {
			t = KILFE01Boolean
		}
	case KILFE01Lt, KILFE01Le, KILFE01Gt, KILFE01Ge:
		if a.Type == b.Type && a.Type != KILFE01Boolean {
			t = KILFE01Boolean
		}
	}
	if t == KILFE01Invalid {
		return KILFE01StackItem{}, false
	}
	depth := a.Lookback
	if b.Lookback > depth {
		depth = b.Lookback
	}
	return KILFE01StackItem{t, a.Series || b.Series, depth}, true
}
func KILFE01EncodeString(b []byte, s string) []byte {
	b = binary.BigEndian.AppendUint16(b, uint16(len(s)))
	return append(b, s...)
}

// KILFE01Compile validates and hashes typed RPN grammar only. It does not
// evaluate market data, invoke a model, produce a strategy, or execute code.
// Fixed types/opcodes and caller-declared feature schema; semantic operand
// identity uses exact binary64 bits (not ambiguous delimiter formatting).
func KILFE01Compile(version string, features []KILFE01Feature, tokens []KILFE01Token) (*KILFE01Expression, error) {
	bad := func() (*KILFE01Expression, error) { return nil, errors.New("invalid KILFE01 causal typed expression") }
	if version != KILFE01Version || len(tokens) == 0 || len(tokens) > KILFE01MaxTokens || len(features) > KILFE01MaxFeatures {
		return bad()
	}
	schema := map[string]KILFE01Type{}
	for _, f := range features {
		if !KILFE01FeatureID(f.ID) || !KILFE01ValidType(f.Type) {
			return bad()
		}
		if _, ok := schema[f.ID]; ok {
			return bad()
		}
		schema[f.ID] = f.Type
	}
	stack := make([]KILFE01StackItem, 0, len(tokens))
	canonical := KILFE01EncodeString(nil, "KILFE01/typed-RPN")
	canonical = KILFE01EncodeString(canonical, version)
	canonical = binary.BigEndian.AppendUint16(canonical, uint16(len(tokens)))
	for _, t := range tokens {
		canonical = append(canonical, byte(t.Op), byte(t.Type))
		if t.Op == KILFE01Operand {
			if !KILFE01ValidType(t.Type) || t.Param != 0 || (t.FeatureID == "") == (t.Literal == "") {
				return bad()
			}
			if t.FeatureID != "" {
				if !KILFE01FeatureID(t.FeatureID) || schema[t.FeatureID] != t.Type {
					return bad()
				}
				canonical = append(canonical, 1)
				canonical = KILFE01EncodeString(canonical, t.FeatureID)
				stack = append(stack, KILFE01StackItem{Type: t.Type, Series: true})
			} else {
				if len(t.Literal) > 64 || t.Type == KILFE01Series {
					return bad()
				}
				canonical = append(canonical, 2)
				if t.Type == KILFE01Boolean {
					if t.Literal == "true" {
						canonical = append(canonical, 1)
					} else if t.Literal == "false" {
						canonical = append(canonical, 0)
					} else {
						return bad()
					}
				} else {
					v, e := strconv.ParseFloat(t.Literal, 64)
					if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
						return bad()
					}
					// Version v0 accepts decimal binary64 literals only, and rejects
					// nonzero mantissas silently underflowing to zero.
					mantissaNonzero, inExponent := false, false
					for _, c := range []byte(t.Literal) {
						if c == 'e' || c == 'E' {
							inExponent = true
							continue
						}
						if c >= '0' && c <= '9' {
							if !inExponent && c != '0' {
								mantissaNonzero = true
							}
							continue
						}
						if c != '+' && c != '-' && c != '.' {
							return bad()
						}
					}
					if v == 0 && mantissaNonzero {
						return bad()
					}
					canonical = binary.BigEndian.AppendUint64(canonical, math.Float64bits(v))
				}
				stack = append(stack, KILFE01StackItem{Type: t.Type})
			}
			continue
		}
		if t.Type != KILFE01Invalid || t.FeatureID != "" || t.Literal != "" {
			return bad()
		}
		switch t.Op {
		case KILFE01Lag, KILFE01TrailingMean, KILFE01TrailingSum:
			if t.Param <= 0 || t.Param > KILFE01MaxLookback || len(stack) < 1 {
				return bad()
			}
			a := stack[len(stack)-1]
			if !a.Series || a.Type == KILFE01Boolean && t.Op != KILFE01Lag {
				return bad()
			}
			extra := t.Param
			if t.Op != KILFE01Lag {
				extra--
			}
			if a.Lookback > KILFE01MaxLookback-extra {
				return bad()
			}
			a.Lookback += extra
			stack[len(stack)-1] = a
			canonical = binary.BigEndian.AppendUint16(canonical, uint16(t.Param))
		case KILFE01Add, KILFE01Sub, KILFE01Mul, KILFE01Div, KILFE01Eq, KILFE01Neq, KILFE01Lt, KILFE01Le, KILFE01Gt, KILFE01Ge:
			if t.Param != 0 || len(stack) < 2 {
				return bad()
			}
			c, ok := KILFE01Binary(t.Op, stack[len(stack)-2], stack[len(stack)-1])
			if !ok {
				return bad()
			}
			stack = stack[:len(stack)-2]
			stack = append(stack, c)
		default:
			return bad()
		}
	}
	if len(stack) != 1 {
		return bad()
	}
	result := stack[0]
	canonical = append(canonical, byte(result.Type))
	if result.Series {
		canonical = append(canonical, 1)
	} else {
		canonical = append(canonical, 0)
	}
	canonical = binary.BigEndian.AppendUint16(canonical, uint16(result.Lookback))
	sum := sha256.Sum256(canonical)
	return &KILFE01Expression{tokens: append([]KILFE01Token(nil), tokens...), result: result, id: version + ":" + hex.EncodeToString(sum[:])}, nil
}
