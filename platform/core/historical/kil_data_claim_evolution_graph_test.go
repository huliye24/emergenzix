package historical

import "testing"

func TestKILDA22ClaimCreationValid(t *testing.T) {
	c, err := KILDA22NewClaim("c1", "desc", "market", "24h", "regimen", "prereg1", []string{"ev1"}, KILDA22StatusProposed)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if c.ID != "c1" || c.KILDA22Status != KILDA22StatusProposed {
		t.Fatalf("claim mismatch: %+v", c)
	}
}

func TestKILDA22ClaimCreationInvalidEmptyID(t *testing.T) {
	if _, err := KILDA22NewClaim("", "desc", "", "", "", "", nil, KILDA22StatusProposed); err == nil {
		t.Fatalf("expected error for empty ID")
	}
}

func TestKILDA22AddDuplicateEvidence(t *testing.T) {
	c, _ := KILDA22NewClaim("c2", "", "", "", "", "", []string{"e1"}, KILDA22StatusProposed)
	if _, err := c.KILDA22AddEvidence("e1"); err == nil {
		t.Fatalf("expected duplicate evidence error")
	}
}

func TestKILDA22GraphAddAndRetrieve(t *testing.T) {
	g := KILDA22NewGraph()
	c, _ := KILDA22NewClaim("c3", "", "", "", "", "", nil, KILDA22StatusProposed)
	if err := g.KILDA22AddClaim(c); err != nil {
		t.Fatalf("add claim error: %v", err)
	}
	if _, ok := g.KILDA22GetClaim("c3"); !ok {
		t.Fatalf("claim not found")
	}
	if err := g.KILDA22AddClaim(c); err == nil {
		t.Fatalf("expected error on duplicate add")
	}
}

func TestKILDA22StatusUpdate(t *testing.T) {
	g := KILDA22NewGraph()
	c, _ := KILDA22NewClaim("c4", "", "", "", "", "", nil, KILDA22StatusProposed)
	g.KILDA22AddClaim(c)
	if err := g.KILDA22UpdateClaimStatus("c4", KILDA22StatusSupported); err != nil {
		t.Fatalf("status update error: %v", err)
	}
	upd, _ := g.KILDA22GetClaim("c4")
	if upd.KILDA22Status != KILDA22StatusSupported {
		t.Fatalf("status not updated: %v", upd.KILDA22Status)
	}
}

func TestKILDA22TransformAncestry(t *testing.T) {
	base, _ := KILDA22NewClaim("base", "", "", "", "", "", nil, KILDA22StatusProposed)
	trans, err := KILDA22TransformClaim(base.ID, "trans", KILDA22StatusSupported, []string{"ev1"})
	if err != nil {
		t.Fatalf("transform error: %v", err)
	}
	if trans.ParentID != "base" {
		t.Fatalf("parent ID mismatch: %s", trans.ParentID)
	}
}
