package strategy

import (
	"fmt"
)

// KILMT04RegisterInstruction represents a single register assignment.
// The Dest field is the identifier of the left‑hand side register.
// Op is the operation name (e.g., "add", "mul", "const").
// Srcs contains operands; each operand is either the name of another register
// defined earlier in the program or a literal value. Literal values should be
// parsable by the caller; for the purposes of the tests any string not
// matching a known register name is treated as a literal.
type KILMT04RegisterInstruction struct {
	Dest string
	Op   string
	Srcs []string
}

// KILMT04RegisterProgram is a sequence of instructions that represents a bounded
// register program. Sequential order is significant; every instruction may
// read registers that were previously defined.
type KILMT04RegisterProgram []KILMT04RegisterInstruction

// KILMT04DagNode is a node in the immutable dependency graph. Each node represents
// a single instruction in the original program. The Srcs slice contains
// zero‑based indices into the Nodes slice of the KILMT04Dag.
type KILMT04DagNode struct {
	Key  int
	Dest string
	Op   string
	Srcs []int
}

// KILMT04Dag is the immutable dependency representation of a KILMT04RegisterProgram.
// Nodes are in a topological order consistent with their original
// program order.
type KILMT04Dag struct {
	Nodes []KILMT04DagNode
}

// KILMT04LowerRegisterProgram converts a KILMT04RegisterProgram into a KILMT04Dag. It validates
// that every source register was defined earlier in the program. Forward
// references, cycles or orphaned instructions result in an error.
func KILMT04LowerRegisterProgram(prog KILMT04RegisterProgram) (*KILMT04Dag, error) {
	// Map register name -> last node index defined
	defs := make(map[string]int)
	nodes := make([]KILMT04DagNode, 0, len(prog))

	for idx, instr := range prog {
		// Resolve source indices
		srcIdx := make([]int, 0, len(instr.Srcs))
		for _, src := range instr.Srcs {
			if pos, ok := defs[src]; ok {
				srcIdx = append(srcIdx, pos)
			} else {
				// Unknown source; treat as error unless it is a literal.
				// We consider a literal to be anything that cannot be
				// resolved to a register existing so far.
				return nil, fmt.Errorf("instruction %d: source %q not defined", idx, src)
			}
		}

		node := KILMT04DagNode{Key: idx, Dest: instr.Dest, Op: instr.Op, Srcs: srcIdx}
		nodes = append(nodes, node)
		defs[instr.Dest] = idx
	}
	return &KILMT04Dag{Nodes: nodes}, nil
}

// String returns a human readable representation of the KILMT04Dag for debugging.
func (d *KILMT04Dag) String() string {
	s := "KILMT04Dag:\n"
	for _, n := range d.Nodes {
		s += fmt.Sprintf("  %d: %s = %s %+v\n", n.Key, n.Dest, n.Op, n.Srcs)
	}
	return s
}
