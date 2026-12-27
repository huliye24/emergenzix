package strategy

import "errors"

type KILVM01Register int

const (
	KILVM01Reg0 KILVM01Register = iota
	KILVM01Reg1
)

type KILVM01Allocation struct {
	Reads  []KILVM01Register
	Writes []KILVM01Register
	Clears []KILVM01Register
	Result KILVM01Register
	Opcode string
	Marker string
}

var kilvm01Opcodes = map[string]bool{
	"const": true, "unary": true, "add": true, "sub": true, "mul": true, "div": true,
}

// KILVM01Allocate is a pure implicit-register allocation plan. It does not
// evaluate numbers or mutate the input occupancy array.
func KILVM01Allocate(occupied [2]bool, opcode, marker string, operands []int) (KILVM01Allocation, error) {
	out := KILVM01Allocation{Opcode: opcode, Marker: marker}
	if !kilvm01Opcodes[opcode] || (marker != "" && marker != "implicit") {
		return out, errors.New("invalid or ambiguous opcode/marker")
	}
	if len(operands) > 3 {
		return out, errors.New("too many operands")
	}
	distinct := make([]KILVM01Register, 0, 2)
	seen := map[KILVM01Register]bool{}
	readSet := map[KILVM01Register]bool{}
	for _, raw := range operands {
		if raw != 0 && raw != 1 {
			return out, errors.New("invalid register")
		}
		r := KILVM01Register(raw)
		if !occupied[r] {
			return out, errors.New("read of empty register")
		}
		if !seen[r] {
			seen[r] = true
			distinct = append(distinct, r)
		}
		if !readSet[r] {
			readSet[r] = true
			out.Reads = append(out.Reads, r)
		}
	}
	switch len(distinct) {
	case 0:
		if !occupied[0] {
			out.Result = KILVM01Reg0
		} else if !occupied[1] {
			out.Result = KILVM01Reg1
		} else {
			return out, errors.New("no free register")
		}
	case 1:
		out.Result = distinct[0]
	case 2:
		// Read both old values, then write Reg0 and clear Reg1.
		out.Result = KILVM01Reg0
		if distinct[0] == KILVM01Reg1 {
			out.Reads = []KILVM01Register{KILVM01Reg1, KILVM01Reg0}
		}
		out.Clears = append(out.Clears, KILVM01Reg1)
	default:
		return out, errors.New("ambiguous source registers")
	}
	out.Writes = append(out.Writes, out.Result)
	if out.Result == KILVM01Reg1 && occupied[1] && len(distinct) == 0 {
		return out, errors.New("no free register")
	}
	return out, nil
}

// KILVM01ExecutePlan returns the occupancy after applying a previously
// validated allocation; caller supplies old values only for read evidence.
func KILVM01ExecutePlan(occupied [2]bool, plan KILVM01Allocation) ([2]bool, error) {
	next := occupied
	for _, r := range plan.Clears {
		if r < 0 || r > 1 {
			return next, errors.New("invalid clear")
		}
		next[r] = false
	}
	for _, r := range plan.Writes {
		if r < 0 || r > 1 {
			return next, errors.New("invalid write")
		}
		next[r] = true
	}
	return next, nil
}
