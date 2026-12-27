package strategy

import (
	"testing"
)

func TestKILFE23CrossoverCompatible(t *testing.T) {
	// Build two compatible trees.
	left := KILFE23BuildBinary("+", KILFE23BuildLeaf("x"), KILFE23BuildLeaf("y"))
	right := KILFE23BuildBinary("+", KILFE23BuildLeaf("a"), KILFE23BuildLeaf("b"))
	child, err := KILFE23Crossover2(left, right, 10, 10)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if KILFE23equalTree(child, left) || KILFE23equalTree(child, right) {
		t.Fatalf("child should differ from both parents")
	}
}

func TestKILFE23CrossoverIncompatible(t *testing.T) {
	left := KILFE23BuildBinary("+", KILFE23BuildLeaf("x"), KILFE23BuildLeaf("y"))
	right := KILFE23BuildBinary("*", KILFE23BuildLeaf("a"), KILFE23BuildLeaf("b"))
	_, err := KILFE23Crossover2(left, right, 10, 10)
	if err == nil {
		t.Fatalf("expected failure due to incompatible roots")
	}
}

func TestKILFE23CrossoverDepthLimit(t *testing.T) {
	// Parent1: a deep chain that will exceed depth limit when spliced into shallow.
	leaf := KILFE23BuildLeaf("x")
	deep := leaf
	for i := 0; i < 5; i++ {
		deep = KILFE23BuildUnary("-", deep)
	}
	shallow := KILFE23BuildUnary("+", leaf)
	// The splice will replace shallow's child with deep, exceeding depth limit 3.
	_, err := KILFE23Crossover2(deep, shallow, 3, 20)
	if err != KILFE23ErrDepthExceeded {
		t.Fatalf("expected depth limit error, got %v", err)
	}
}

func TestKILFE23CrossoverTokenLimit(t *testing.T) {
	// Create a tree with many tokens.
	deep := KILFE23BuildLeaf("x")
	for i := 0; i < 10; i++ {
		deep = KILFE23BuildUnary("-", deep)
	}
	other := KILFE23BuildUnary("+", deep)
	_, err := KILFE23Crossover2(deep, other, 20, 5)
	if err != KILFE23ErrTokenExceeded {
		t.Fatalf("expected token limit error, got %v", err)
	}
}
