package strategy

import "testing"

func TestKILVM01OccupancyPatterns(t *testing.T) {
	cases := []struct {
		name     string
		occupied [2]bool
		opcode   string
		operands []int
		result   KILVM01Register
		wantErr  bool
	}{
		{"none-empty", [2]bool{false, false}, "const", nil, KILVM01Reg0, false},
		{"none-reg0", [2]bool{true, false}, "const", nil, KILVM01Reg1, false},
		{"none-reg1", [2]bool{false, true}, "const", nil, KILVM01Reg0, false},
		{"none-full", [2]bool{true, true}, "const", nil, 0, true},
		{"one-reg0", [2]bool{true, false}, "unary", []int{0, 0}, KILVM01Reg0, false},
		{"one-reg1", [2]bool{false, true}, "unary", []int{1, 1}, KILVM01Reg1, false},
		{"empty-source", [2]bool{false, false}, "add", []int{0}, 0, true},
		{"both-reversed", [2]bool{true, true}, "add", []int{1, 0}, KILVM01Reg0, false},
		{"bad-opcode", [2]bool{true, false}, "pow", []int{0}, 0, true},
		{"bad-register", [2]bool{true, false}, "unary", []int{2}, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := KILVM01Allocate(tc.occupied, tc.opcode, "implicit", tc.operands)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", plan)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if plan.Result != tc.result {
				t.Fatalf("result %v, want %v", plan.Result, tc.result)
			}
		})
	}
}

func TestKILVM01BothRegistersReadOrderAndClear(t *testing.T) {
	plan, err := KILVM01Allocate([2]bool{true, true}, "sub", "implicit", []int{1, 0})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Reads) != 2 || plan.Reads[0] != KILVM01Reg1 || plan.Reads[1] != KILVM01Reg0 {
		t.Fatalf("ordered reads wrong: %+v", plan.Reads)
	}
	if len(plan.Writes) != 1 || plan.Writes[0] != KILVM01Reg0 || len(plan.Clears) != 1 || plan.Clears[0] != KILVM01Reg1 {
		t.Fatalf("write/clear wrong: %+v", plan)
	}
	occupied := [2]bool{true, true}
	next, err := KILVM01ExecutePlan(occupied, plan)
	if err != nil || next != ([2]bool{true, false}) || occupied != ([2]bool{true, true}) {
		t.Fatalf("plan mutation/isolation wrong: next=%v orig=%v err=%v", next, occupied, err)
	}
}

func TestKILVM01NoFreeAndInvalidMarker(t *testing.T) {
	if _, err := KILVM01Allocate([2]bool{true, true}, "const", "implicit", nil); err == nil {
		t.Fatal("full registers must reject")
	}
	if _, err := KILVM01Allocate([2]bool{true, false}, "add", "ambiguous", []int{0}); err == nil {
		t.Fatal("ambiguous marker must reject")
	}
}
