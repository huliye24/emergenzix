package strategy

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Formula represents a parsed formula AST.
// Only literals (numeric or duration) and function calls are supported.
// The grammar is intentionally minimal for safety and deterministic.
//
// Formula ::= Literal | Function
//
// Literal   ::= Number | Duration
// Number    ::= [0-9]+[.[0-9]+]?  (no exponent allowed)
// Duration  ::= Integer Unit          (e.g. 2d, 15h, 30m, 45s)
//
// Whitespace is ignored.  Semicolons, comments, URLs, or any other
// characters are rejected.
// Depth and kildsl04Token limits are enforced during parsing.
// The canonical printer outputs the formula with no stray whitespace.
//
// The implementation intentionally avoids any evaluation logic.

type KILDSL04Expr interface{}

// LiteralNum represents a numeric literal.
type KILDSL04LiteralNum struct{ Value float64 }

// LiteralDur represents a duration literal.
type KILDSL04LiteralDur struct{ Value string }

// FuncCall represents a function call.
type KILDSL04FuncCall struct {
	Name string
	Args []KILDSL04Expr
}

var KILDSL04errInvalidSyntax = errors.New("invalid syntax")
var KILDSL04errUnknownFunc = errors.New("unknown function")
var KILDSL04errDepthExceed = errors.New("depth exceeded")

const (
	KILDSL04maxDepth  = 10
	KILDSL04maxTokens = 1000
	KILDSL04maxBytes  = 1000
)

var KILDSL04allowlistedFuncs = map[string]bool{ // kept minimal for this task
	"sum": true,
	"mul": true,
	"max": true,
	"min": true,
	"abs": true,
	"add": true,
	"sub": true,
}

// ParseFormula parses a formula string into an Expr AST.
func KILDSL04ParseFormula(s string) (KILDSL04Expr, error) {
	if len(s) > KILDSL04maxBytes {
		return nil, fmt.Errorf("input exceeds byte limit: %d", len(s))
	}
	KILDSL04lexer := KILDSL04newLexer(s)
	tokens, err := KILDSL04lexer.tokenize()
	if err != nil {
		return nil, err
	}
	if len(tokens) > KILDSL04maxTokens {
		return nil, fmt.Errorf("kildsl04Token count %d exceeds limit %d", len(tokens), KILDSL04maxTokens)
	}
	p := KILDSL04newParser(tokens)
	expr, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	// After top-level parse, next kildsl04Token should be EOF
	if p.pos < len(p.tokens) && p.tokens[p.pos].typ != KILDSL04tokEOF {
		return nil, fmt.Errorf("unexpected kildsl04Token %v", p.tokens[p.pos])
	}
	return expr, nil
}

// Canonical prints the expression in a deterministic format.
func KILDSL04Canonical(e KILDSL04Expr) string {
	var sb strings.Builder
	KILDSL04writeExpr(&sb, e)
	return sb.String()
}

func KILDSL04writeExpr(sb *strings.Builder, e KILDSL04Expr) {
	switch v := e.(type) {
	case KILDSL04LiteralNum:
		sb.WriteString(fmt.Sprintf("%g", v.Value))
	case KILDSL04LiteralDur:
		sb.WriteString(v.Value)
	case KILDSL04FuncCall:
		sb.WriteString(v.Name)
		sb.WriteByte('(')
		for i, a := range v.Args {
			if i > 0 {
				sb.WriteByte(',')
			}
			KILDSL04writeExpr(sb, a)
		}
		sb.WriteByte(')')
	}
}

//--- lexer --------------------------------------------------------------

type KILDSL04tokenType int

const (
	KILDSL04tokEOF KILDSL04tokenType = iota
	KILDSL04tokNumber
	KILDSL04tokDuration
	KILDSL04tokIdent
	KILDSL04tokLParen
	KILDSL04tokRParen
	KILDSL04tokComma
	KILDSL04tokBad
)

type kildsl04Token struct {
	typ KILDSL04tokenType
	val string
}

func KILDSL04newLexer(input string) *KILDSL04lexer { return &KILDSL04lexer{raw: input} }

type KILDSL04lexer struct {
	raw string
	pos int
}

func (l *KILDSL04lexer) tokenize() ([]kildsl04Token, error) {
	var toks []kildsl04Token
	for l.pos < len(l.raw) {
		rch := rune(l.raw[l.pos])
		if unicode.IsSpace(rch) {
			l.pos++
			continue
		}
		switch rch {
		case '(':
			toks = append(toks, kildsl04Token{KILDSL04tokLParen, "("})
			l.pos++
		case ')':
			toks = append(toks, kildsl04Token{KILDSL04tokRParen, ")"})
			l.pos++
		case ',':
			toks = append(toks, kildsl04Token{KILDSL04tokComma, ","})
			l.pos++
		case ';':
			return nil, KILDSL04errInvalidSyntax
		default:
			if unicode.IsLetter(rch) || rch == '_' {
				start := l.pos
				for l.pos < len(l.raw) {
					ch := rune(l.raw[l.pos])
					if unicode.IsLetter(ch) || unicode.IsDigit(ch) || l.raw[l.pos] == '_' {
						l.pos++
					} else {
						break
					}
				}
				toks = append(toks, kildsl04Token{KILDSL04tokIdent, l.raw[start:l.pos]})
			} else if unicode.IsDigit(rch) {
				start := l.pos
				hasDot := false
				for l.pos < len(l.raw) {
					ch := rune(l.raw[l.pos])
					if unicode.IsDigit(ch) {
						l.pos++
					} else if ch == '.' {
						hasDot = true
						l.pos++
					} else {
						break
					}
				}
				if l.pos < len(l.raw) && !hasDot && KILDSL04isUnitLetter(l.raw[l.pos]) {
					l.pos++
					toks = append(toks, kildsl04Token{KILDSL04tokDuration, l.raw[start:l.pos]})
				} else if hasDot {
					toks = append(toks, kildsl04Token{KILDSL04tokNumber, l.raw[start:l.pos]})
				} else {
					toks = append(toks, kildsl04Token{KILDSL04tokNumber, l.raw[start:l.pos]})
				}
			} else {
				return nil, KILDSL04errInvalidSyntax
			}
		}
	}
	toks = append(toks, kildsl04Token{KILDSL04tokEOF, ""})
	return toks, nil
}

func KILDSL04isUnitLetter(r byte) bool {
	return r == 'd' || r == 'h' || r == 'm' || r == 's'
}

//--- kildsl04Parser --------------------------------------------------------------

func KILDSL04newParser(tokens []kildsl04Token) *kildsl04Parser {
	return &kildsl04Parser{tokens: tokens}
}

type kildsl04Parser struct {
	tokens []kildsl04Token
	pos    int
}

func (p *kildsl04Parser) parseExpr(depth int) (KILDSL04Expr, error) {
	if depth > KILDSL04maxDepth {
		return nil, KILDSL04errDepthExceed
	}
	if p.pos >= len(p.tokens) {
		return nil, KILDSL04errInvalidSyntax
	}
	cur := p.tokens[p.pos]
	switch cur.typ {
	case KILDSL04tokNumber:
		p.pos++
		val, err := strconv.ParseFloat(cur.val, 64)
		if err != nil {
			return nil, KILDSL04errInvalidSyntax
		}
		return KILDSL04LiteralNum{Value: val}, nil
	case KILDSL04tokDuration:
		p.pos++
		numPart := cur.val[:len(cur.val)-1]
		if _, err := strconv.ParseInt(numPart, 10, 64); err != nil {
			return nil, KILDSL04errInvalidSyntax
		}
		return KILDSL04LiteralDur{Value: cur.val}, nil
	case KILDSL04tokIdent:
		name := cur.val
		p.pos++
		if !KILDSL04allowlistedFuncs[name] {
			return nil, fmt.Errorf("%w: %s", KILDSL04errUnknownFunc, name)
		}
		if p.pos >= len(p.tokens) || p.tokens[p.pos].typ != KILDSL04tokLParen {
			return nil, KILDSL04errInvalidSyntax
		}
		p.pos++
		args, err := p.parseArgs(depth + 1)
		if err != nil {
			return nil, err
		}
		if p.pos >= len(p.tokens) || p.tokens[p.pos].typ != KILDSL04tokRParen {
			return nil, KILDSL04errInvalidSyntax
		}
		p.pos++
		return KILDSL04FuncCall{Name: name, Args: args}, nil
	default:
		return nil, KILDSL04errInvalidSyntax
	}
}

func (p *kildsl04Parser) parseArgs(depth int) ([]KILDSL04Expr, error) {
	var args []KILDSL04Expr
	if p.pos < len(p.tokens) && p.tokens[p.pos].typ == KILDSL04tokRParen {
		return args, nil
	}
	for {
		e, err := p.parseExpr(depth)
		if err != nil {
			return nil, err
		}
		args = append(args, e)
		if p.pos >= len(p.tokens) {
			return nil, KILDSL04errInvalidSyntax
		}
		if p.tokens[p.pos].typ == KILDSL04tokComma {
			p.pos++
			continue
		}
		break
	}
	return args, nil
}
