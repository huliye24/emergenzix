package strategy

import "testing"

func kilsr03Node(id, expr, split string) KILSR03Node {
	return KILSR03Node{ID: id, Family: "fam", Template: "tpl", Expression: expr, CanonicalVersion: "v1", Split: split, Domain: "nonzero"}
}

func TestKILSR03CommutativeRenameCrossSplit(t *testing.T) {
	res, err := KILSR03Audit([]KILSR03Node{
		kilsr03Node("a", "x+y", "train"),
		kilsr03Node("b", "y+x", "sealed"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != KILSR03StatusConflict || len(res.Conflicts) == 0 {
		t.Fatalf("commutative equivalent across splits must conflict: %+v", res)
	}
}

func TestKILSR03TemplateAndFamilyGroups(t *testing.T) {
	n1 := kilsr03Node("a", "x+y", "train")
	n2 := kilsr03Node("b", "x+z", "train")
	n2.Template = "tpl2"
	n2.Family = "fam2"
	res, _ := KILSR03Audit([]KILSR03Node{n1, n2})
	if res.Status != KILSR03StatusOK || len(res.Groups) != 2 {
		t.Fatalf("independent families should stay distinct: %+v", res)
	}
}

func TestKILSR03ProbeCollisionIsSuspectNotProof(t *testing.T) {
	n := kilsr03Node("a", "x/x", "train")
	n.ProbeCollision = true
	res, _ := KILSR03Audit([]KILSR03Node{n})
	if res.Status == KILSR03StatusOK || len(res.Conflicts) == 0 {
		t.Fatalf("probe collision must remain suspect: %+v", res)
	}
}

func TestKILSR03CyclesUnknownParentsAndDuplicates(t *testing.T) {
	a := kilsr03Node("a", "x+1", "train")
	a.Parent = "b"
	b := kilsr03Node("b", "x+2", "train")
	b.Parent = "a"
	if res, _ := KILSR03Audit([]KILSR03Node{a, b}); res.Status != KILSR03StatusInvalid {
		t.Fatalf("cycle must be invalid: %+v", res)
	}
	u := kilsr03Node("u", "x+3", "train")
	u.Parent = "missing"
	if res, _ := KILSR03Audit([]KILSR03Node{u}); res.Status != KILSR03StatusInvalid {
		t.Fatalf("unknown parent must be invalid: %+v", res)
	}
	if res, _ := KILSR03Audit([]KILSR03Node{kilsr03Node("d", "x+y", "train"), kilsr03Node("d", "x+z", "train")}); res.Status != KILSR03StatusInvalid {
		t.Fatalf("duplicate ID must be invalid: %+v", res)
	}
}
