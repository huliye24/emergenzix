package strategy

import (
	"reflect"
	"testing"
)

func TestKILFE17SearchTypedBounded(t *testing.T) {
	opts := KILFE17GrammarSearchOptions{
		Terminals: []KILFE17TypedTerminal{{Name: "x", Type: "num"}, {Name: "y", Type: "num"}, {Name: "s", Type: "str"}},
		Operators: []KILFE17TypedOperator{{Name: "add", InputTypes: []string{"num", "num"}, ResultType: "num"}},
		MaxDepth:  1,
	}
	got := KILFE17Search(opts)
	want := []string{"add(x,x)", "add(x,y)", "add(y,x)", "add(y,y)", "s", "x", "y"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("typed search mismatch: %v want %v", got, want)
	}
}

func TestKILFE17SearchDepthTokenBounds(t *testing.T) {
	opts := KILFE17GrammarSearchOptions{
		Terminals: []KILFE17TypedTerminal{{Name: "x", Type: "num"}},
		Operators: []KILFE17TypedOperator{{Name: "neg", InputTypes: []string{"num"}, ResultType: "num"}},
		MaxDepth:  0,
	}
	if got := KILFE17Search(opts); len(got) != 0 {
		t.Fatalf("zero depth must return empty, got %v", got)
	}
	opts.MaxDepth = 3
	opts.MaxTokens = 4
	if got := KILFE17Search(opts); len(got) != 1 || got[0] != "x" {
		t.Fatalf("token bound must prune compositions, got %v", got)
	}
}
