package kilne

import "testing"

func TestApplyMutationAllKindsAreDeterministicAndImmutable(t *testing.T) {
	parent := sampleGenome()
	ph, _ := parent.Hash()
	cfg := DefaultOperatorConfig()
	for _, kind := range AllMutationKinds {
		t.Run(string(kind), func(t *testing.T) {
			c1, err := ApplyMutation(parent, kind, 42, cfg)
			if err != nil {
				t.Fatalf("apply %s: %v", kind, err)
			}
			if err := c1.Validate(); err != nil {
				t.Fatalf("child invalid: %v", err)
			}
			c2, err := ApplyMutation(parent, kind, 42, cfg)
			if err != nil {
				t.Fatal(err)
			}
			h1, _ := c1.Hash()
			h2, _ := c2.Hash()
			if h1 != h2 {
				t.Fatalf("same seed/operator not deterministic: %s vs %s", h1, h2)
			}
			if h1 == ph {
				t.Fatal("mutation returned parent hash")
			}
			if len(c1.ParentIDs) != 1 || c1.ParentIDs[0] != parent.GenomeID {
				t.Fatalf("bad parent lineage: %+v", c1.ParentIDs)
			}
			if c1.Generation != parent.Generation+1 {
				t.Fatalf("bad generation: %d", c1.Generation)
			}
		})
	}
	parentAfter, _ := parent.Hash()
	if parentAfter != ph {
		t.Fatal("parent genome changed")
	}
}

func TestMutateChoosesBoundedOperatorAndSimplify(t *testing.T) {
	parent := sampleGenome()
	cfg := DefaultOperatorConfig()
	c1, k1, err := Mutate(parent, 99, cfg)
	if err != nil {
		t.Fatal(err)
	}
	c2, k2, err := Mutate(parent, 99, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if k1 != k2 {
		t.Fatalf("Mutate non-deterministic kind: %s vs %s", k1, k2)
	}
	h1, _ := c1.Hash()
	h2, _ := c2.Hash()
	if h1 != h2 {
		t.Fatal("Mutate non-deterministic child")
	}
	simplified, err := Simplify(parent, 7, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(simplified.Nodes) != len(parent.Nodes)-1 {
		t.Fatalf("simplify did not remove activation: %d -> %d", len(parent.Nodes), len(simplified.Nodes))
	}
	if err := simplified.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestCrossoverHomologousAndRejectsIncompatible(t *testing.T) {
	a := sampleGenome()
	b := sampleGenome()
	b.GenomeID = "g-b"
	for i := range b.Edges {
		if b.Edges[i].ID == "e1" {
			b.Edges[i].Weight = 0.25
		}
	}
	cfg := DefaultOperatorConfig()
	c1, err := Crossover(a, b, 5, cfg)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := Crossover(a, b, 5, cfg)
	if err != nil {
		t.Fatal(err)
	}
	h1, _ := c1.Hash()
	h2, _ := c2.Hash()
	if h1 != h2 {
		t.Fatal("crossover nondeterministic")
	}
	if len(c1.ParentIDs) != 2 || c1.ParentIDs[0] == c1.ParentIDs[1] {
		t.Fatalf("bad crossover lineage: %+v", c1.ParentIDs)
	}
	bad := b.Clone()
	bad.Features = append(bad.Features, FeatureRef{ID: "extra"})
	if _, err := Crossover(a, bad, 5, cfg); err == nil {
		t.Fatal("incompatible crossover accepted")
	}
}

func TestInvalidOperatorConfigAndBounds(t *testing.T) {
	parent := sampleGenome()
	cfg := DefaultOperatorConfig()
	cfg.MaxNodes = 2
	if _, err := ApplyMutation(parent, MutateAddActivation, 1, cfg); err == nil {
		t.Fatal("invalid config accepted")
	}
	if _, err := ApplyMutation(parent, "not-a-kind", 1, DefaultOperatorConfig()); err == nil {
		t.Fatal("unknown kind accepted")
	}
	limit := sampleGenome()
	limit.Generation = MaxGeneration
	limit.GenomeID = "g-limit"
	if _, err := ApplyMutation(limit, MutateWeight, 1, DefaultOperatorConfig()); err == nil {
		t.Fatal("generation limit accepted")
	}
}
