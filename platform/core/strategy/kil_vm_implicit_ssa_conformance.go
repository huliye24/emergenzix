package strategy

import (
	"fmt"
	"strings"
)

// KILVM06SSAOp represents an SSA operation.
// Only a minimal subset is defined for the k4vm tests.
// It can be extended if needed.

type KILVM06SSAOp string

const (
	SSAAdd KILVM06SSAOp = "add"
	SSASub KILVM06SSAOp = "sub"
	SSADiv KILVM06SSAOp = "div"
	SSALit KILVM06SSAOp = "lit"
)

// KILVM06SSAEntry describes a single node in the SSA graph.
// Dest must be unique; Src must refer to previously defined dests.
// Op indicates the operation type.
// For literal values, Op should be SSALit and Src is empty.
// This struct mirrors the structure used in the tests.

type KILVM06SSAEntry struct {
	Dest string
	Op   KILVM06SSAOp
	Src  []string
}

// KILVM06VerifySSA validates KILVM06SSAEntry slices against SSA constraints.
// It checks for unique dest definitions, forward references, and basic
// structural validity. It does not enforce semantics of individual ops.
func KILVM06VerifySSA(entries []KILVM06SSAEntry) error {
	defined := make(map[string]bool)

	for i, e := range entries {
		if e.Dest == "" {
			return fmt.Errorf("entry %d has empty dest", i)
		}
		if e.Op == "" {
			return fmt.Errorf("entry %d has empty op", i)
		}
		if len(e.Src) == 0 && e.Op != SSALit {
			return fmt.Errorf("entry %d op %s expects src operands", i, e.Op)
		}
		if e.Op == SSALit && len(e.Src) != 0 {
			return fmt.Errorf("entry %d lit op should not have src operands", i)
		}
		// check for forward reference or redefinition
		if defined[e.Dest] {
			return fmt.Errorf("destination %s redefined at entry %d", e.Dest, i)
		}
		// Sources must have been defined already.
		for _, s := range e.Src {
			if s == "" {
				return fmt.Errorf("entry %d has empty src operand", i)
			}
			if !defined[s] {
				return fmt.Errorf("forward reference to %s in entry %d", s, i)
			}
		}
		defined[e.Dest] = true
	}
	return nil
}

// KILVM06ParseSSA is an optional helper that can parse a string representation of
// SSA entries. It follows the format:
//
//	dest = op src1 src2 ...
//
// Lines starting with # are comments and ignored.
// This function is not used by the current tests but may be useful for
// debugging or fixtures.
func KILVM06ParseSSA(s string) ([]KILVM06SSAEntry, error) {
	var res []KILVM06SSAEntry
	lines := strings.Split(s, "\n")
	for idx, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.Fields(l)
		if len(parts) < 3 {
			return nil, fmt.Errorf("invalid line %d: %s", idx+1, l)
		}
		if parts[1] != "=" {
			return nil, fmt.Errorf("expected '=' at line %d: %s", idx+1, l)
		}
		dest := parts[0]
		op := KILVM06SSAOp(parts[2])
		src := parts[3:]
		res = append(res, KILVM06SSAEntry{Dest: dest, Op: op, Src: src})
	}
	return res, nil
}

// KILVM06SSAString returns a string representation of entries.
func KILVM06SSAString(entries []KILVM06SSAEntry) string {
	var sb strings.Builder
	for _, e := range entries {
		sb.WriteString(fmt.Sprintf("%s = %s", e.Dest, e.Op))
		for _, s := range e.Src {
			sb.WriteString(" ")
			sb.WriteString(s)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// This file demonstrates an SSA graph example:
//   reg0 = lit
//   reg1 = lit
//   a = sub reg0 reg1
//   b = div a reg1
// KILVM06VerifySSA will accept this graph.
