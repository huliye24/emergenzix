package strategy

import (
	"fmt"
	"sort"
)

// TypedTerminal represents a terminal item with a string representation and a type.
// The Token property is the string that will be used in expressions.
// For simplicity we only store the name and the associated type.

type KILFE17TypedTerminal struct {
	Name string
	Type string
}

// TypedOperator represents an operator with a name, input types, and a result type.
// The order of InputTypes matters and must match the order of arguments when composing.
// The arity is inferred from the length of InputTypes.

type KILFE17TypedOperator struct {
	Name       string
	InputTypes []string
	ResultType string
}

// GrammarSearchOptions defines configurable parameters for the search.
// MaxDepth limits the maximum nesting depth of composed expressions.
// MaxTokens limits the total length (in runes) of an expression string; 0 means no limit.
// Seed is provided for interface compatibility but currently has no effect.
// Terminals and Operators are required input sets.

type KILFE17GrammarSearchOptions struct {
	Terminals []KILFE17TypedTerminal
	Operators []KILFE17TypedOperator
	MaxDepth  int
	MaxTokens int
	Seed      int
}

// expressionContainer holds an expression string, its type and minimal depth.
// tokens count is derived from len(exp) when needed.
type KILFE17expressionContainer struct {
	exp   string
	typ   string
	depth int
}

// Search enumerates all valid expressions under the given options.
// Expressions are returned as sorted, unique strings.
func KILFE17Search(opts KILFE17GrammarSearchOptions) []string {
	if opts.MaxDepth < 1 {
		return []string{}
	}
	// allExpr holds every expression discovered, key is expression string.
	exprMap := make(map[string]KILFE17expressionContainer)
	// initial terminals
	for _, t := range opts.Terminals {
		e := KILFE17expressionContainer{exp: t.Name, typ: t.Type, depth: 0}
		if opts.MaxTokens == 0 || len(e.exp) <= opts.MaxTokens {
			exprMap[e.exp] = e
		}
	}
	// list of expressions for recursive building
	allExprs := []KILFE17expressionContainer{}
	for _, e := range exprMap {
		allExprs = append(allExprs, e)
	}
	// build up to MaxDepth
	for currentDepth := 1; currentDepth <= opts.MaxDepth; currentDepth++ {
		newExprs := []KILFE17expressionContainer{}
		for _, op := range opts.Operators {
			arity := len(op.InputTypes)
			if arity == 0 {
				continue
			}
			switch arity {
			case 1:
				for _, a := range allExprs {
					if a.typ != op.InputTypes[0] {
						continue
					}
					depth := a.depth + 1
					if depth > opts.MaxDepth {
						continue
					}
					exprStr := fmt.Sprintf("%s(%s)", op.Name, a.exp)
					if opts.MaxTokens > 0 && len(exprStr) > opts.MaxTokens {
						continue
					}
					if _, exists := exprMap[exprStr]; !exists {
						ec := KILFE17expressionContainer{exp: exprStr, typ: op.ResultType, depth: depth}
						newExprs = append(newExprs, ec)
						exprMap[exprStr] = ec
					}
				}
			case 2:
				for _, a := range allExprs {
					if a.typ != op.InputTypes[0] {
						continue
					}
					for _, b := range allExprs {
						if b.typ != op.InputTypes[1] {
							continue
						}
						depth := KILFE17maxInt(a.depth, b.depth) + 1
						if depth > opts.MaxDepth {
							continue
						}
						exprStr := fmt.Sprintf("%s(%s,%s)", op.Name, a.exp, b.exp)
						if opts.MaxTokens > 0 && len(exprStr) > opts.MaxTokens {
							continue
						}
						if _, exists := exprMap[exprStr]; !exists {
							ec := KILFE17expressionContainer{exp: exprStr, typ: op.ResultType, depth: depth}
							newExprs = append(newExprs, ec)
							exprMap[exprStr] = ec
						}
					}
				}
			default:
				// support up to arity 3 if needed in future
				for _, comb := range KILFE17cartesian(allExprs, arity) {
					// comb is slice of expressionContainer
					match := true
					for i, ex := range comb {
						if ex.typ != op.InputTypes[i] {
							match = false
							break
						}
					}
					if !match {
						continue
					}
					depth := 0
					for _, ex := range comb {
						if ex.depth > depth {
							depth = ex.depth
						}
					}
					depth++
					if depth > opts.MaxDepth {
						continue
					}
					// build expression string
					argStrs := []string{}
					for _, ex := range comb {
						argStrs = append(argStrs, ex.exp)
					}
					exprStr := fmt.Sprintf("%s(%s)", op.Name, KILFE17joinStrings(argStrs, ","))
					if opts.MaxTokens > 0 && len(exprStr) > opts.MaxTokens {
						continue
					}
					if _, exists := exprMap[exprStr]; !exists {
						ec := KILFE17expressionContainer{exp: exprStr, typ: op.ResultType, depth: depth}
						newExprs = append(newExprs, ec)
						exprMap[exprStr] = ec
					}
				}
			}
		}
		allExprs = append(allExprs, newExprs...)
	}
	// collect results
	result := []string{}
	for _, ec := range exprMap {
		// only include those with depth <= MaxDepth
		if ec.depth <= opts.MaxDepth {
			result = append(result, ec.exp)
		}
	}
	sort.Strings(result)
	return result
}

func KILFE17maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// cartesian generates all combinations of length n from exprs.
// It is used for arity >2, not currently required for tests.
func KILFE17cartesian(exprs []KILFE17expressionContainer, n int) [][]KILFE17expressionContainer {
	if n <= 0 {
		return [][]KILFE17expressionContainer{{}}
	}
	res := [][]KILFE17expressionContainer{}
	for _, e := range exprs {
		sub := KILFE17cartesian(exprs, n-1)
		for _, s := range sub {
			res = append(res, append([]KILFE17expressionContainer{e}, s...))
		}
	}
	return res
}

func KILFE17joinStrings(arr []string, sep string) string {
	if len(arr) == 0 {
		return ""
	}
	result := arr[0]
	for _, s := range arr[1:] {
		result += sep + s
	}
	return result
}
