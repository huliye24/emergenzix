package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// KILPV01RegisterProgramContext holds the minimal state needed to encode a register program
// search observation. It mimics the fields referred to in the task description.
// The fields are deliberately simple and immutable.
type KILPV01RegisterProgramContext struct {
	Opcode       string   // e.g. "ADD", "MUL"
	OperandKinds []string // e.g. ["INT", "REG"]
	OperandIDs   []int    // numeric identifiers of operands
	Reg0Occupied bool     // true if Reg0 holds a value
	Reg0Def      int      // definition id assigned to Reg0 when occupied
	Reg1Occupied bool     // true if Reg1 holds a value
	Reg1Def      int      // definition id assigned to Reg1 when occupied
	Units        []string // unit/dimension tags, e.g. ["USD", "BTC"]
	Budget       int      // remaining instruction/work budget
	CallerPool   string   // frozen development pool / context identifier
}

// KILPV01Encode serialises a KILPV01RegisterProgramContext into a deterministic, bounded byte
// representation. The encoding uses explicit PAD or MISSING markers to
// differentiate between unset values and zero values. The output is a
// human‑readable string but could be used as a key or hashed.
func KILPV01Encode(ctx KILPV01RegisterProgramContext) string {
	var parts []string
	// Opcode is mandatory.
	parts = append(parts, ctx.Opcode)

	// Operand kinds.
	if len(ctx.OperandKinds) > 0 {
		parts = append(parts, "K:"+strings.Join(ctx.OperandKinds, ","))
	} else {
		parts = append(parts, "K:PAD")
	}

	// Operand ids.
	if len(ctx.OperandIDs) > 0 {
		var idStrs []string
		for _, id := range ctx.OperandIDs {
			idStrs = append(idStrs, fmt.Sprintf("%d", id))
		}
		parts = append(parts, "I:"+strings.Join(idStrs, ","))
	} else {
		parts = append(parts, "I:PAD")
	}

	// Reg0.
	if ctx.Reg0Occupied {
		parts = append(parts, fmt.Sprintf("R0:%d", ctx.Reg0Def))
	} else {
		parts = append(parts, "R0:MISSING")
	}

	// Reg1.
	if ctx.Reg1Occupied {
		parts = append(parts, fmt.Sprintf("R1:%d", ctx.Reg1Def))
	} else {
		parts = append(parts, "R1:MISSING")
	}

	// Units.
	if len(ctx.Units) > 0 {
		parts = append(parts, "U:"+strings.Join(ctx.Units, ","))
	} else {
		parts = append(parts, "U:PAD")
	}

	// Budget.
	parts = append(parts, fmt.Sprintf("B:%d", ctx.Budget))

	// CallerPool.
	if ctx.CallerPool != "" {
		parts = append(parts, "P:"+ctx.CallerPool)
	} else {
		parts = append(parts, "P:PAD")
	}

	return strings.Join(parts, "|")
}

// KILPV01StateHash returns a SHA256 hex representation of the encoding of a context.
func KILPV01StateHash(ctx KILPV01RegisterProgramContext) string {
	h := sha256.Sum256([]byte(KILPV01Encode(ctx)))
	return hex.EncodeToString(h[:])
}

// KILPV01Equal compares two contexts for all fields. It is useful in tests.
func KILPV01Equal(a, b KILPV01RegisterProgramContext) bool {
	if a.Opcode != b.Opcode {
		return false
	}
	if !kilpv01EqualStringSlices(a.OperandKinds, b.OperandKinds) {
		return false
	}
	if !kilpv01EqualIntSlices(a.OperandIDs, b.OperandIDs) {
		return false
	}
	if a.Reg0Occupied != b.Reg0Occupied || a.Reg0Def != b.Reg0Def {
		return false
	}
	if a.Reg1Occupied != b.Reg1Occupied || a.Reg1Def != b.Reg1Def {
		return false
	}
	if !kilpv01EqualStringSlices(a.Units, b.Units) {
		return false
	}
	if a.Budget != b.Budget {
		return false
	}
	if a.CallerPool != b.CallerPool {
		return false
	}
	return true
}

func kilpv01EqualStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func kilpv01EqualIntSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
