package strategy

import "testing"

func TestRoundtripV0(t *testing.T) {
	// Build AST: Add(1,2) then Sub(Add(1,2),3)
	add := &KILFEDSLNodeV0{Op: "Add", Children: []*KILFEDSLNodeV0{&KILFEDSLNodeV0{Value: 1}, &KILFEDSLNodeV0{Value: 2}}}
	root := &KILFEDSLNodeV0{Op: "Sub", Children: []*KILFEDSLNodeV0{add, &KILFEDSLNodeV0{Value: 3}}}
	tokens, err := astToRPNV0(root)
	if err != nil {
		t.Fatalf("AST to RPN failed: %v", err)
	}
	recon, err := rpnToASTV0(tokens)
	if err != nil {
		t.Fatalf("RPN to AST failed: %v", err)
	}
	if !equalASTV0(root, recon) {
		t.Fatalf("reconstructed AST differs from original")
	}
}

func TestInvalidRPN(t *testing.T) {
	// RPN missing operator for a binary operation leads to underflow
	tokens := []KILFEDSLTokenV0{{Value: 1}, {Value: 2}}
	if _, err := rpnToASTV0(tokens); err == nil {
		t.Errorf("expected error for stack underflow, got nil")
	}
}

func TestCycleDetection(t *testing.T) {
	// Create a node that contains itself as a child
	cycle := &KILFEDSLNodeV0{Op: "Add"}
	cycle.Children = []*KILFEDSLNodeV0{cycle}
	if _, err := astToRPNV0(cycle); err == nil {
		t.Errorf("expected cycle error, got nil")
	}
}

func TestUnknownOpcode(t *testing.T) {
	// Token with unknown opcode
	tokens := []KILFEDSLTokenV0{{Op: "Mul"}}
	if _, err := rpnToASTV0(tokens); err == nil {
		t.Errorf("expected unknown opcode error, got nil")
	}
}

func TestZeroDepth(t *testing.T) {
	if _, err := astToRPNV0(nil); err == nil {
		t.Errorf("expected error on empty AST, got nil")
	}
}
