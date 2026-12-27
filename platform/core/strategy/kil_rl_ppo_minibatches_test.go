package strategy

import "testing"

func kilrl20Samples() []KILRL20Sample {
	return []KILRL20Sample{{ID: "a", LogProb: -0.1, Advantage: 1}, {ID: "b", LogProb: -0.2, Advantage: -1}, {ID: "c", LogProb: -0.3, Advantage: 0.5}}
}

func TestKILRL20NonDivisibleFrozenEpochs(t *testing.T) {
	s, err := KILRL20Build("digest1", 7, 2, 2, 0, kilrl20Samples())
	if err != nil {
		t.Fatal(err)
	}
	if s.TotalUpdates != 4 || len(s.Batches) != 4 {
		t.Fatalf("expected 4 updates (2+1 per epoch), got %+v", s.Batches)
	}
	for epoch := 0; epoch < 2; epoch++ {
		seen := map[string]bool{}
		for _, b := range s.Batches {
			if b.Epoch != epoch {
				continue
			}
			for _, id := range b.SampleIDs {
				if seen[id] {
					t.Fatalf("sample %s repeated in epoch %d", id, epoch)
				}
				seen[id] = true
			}
		}
		if len(seen) != 3 {
			t.Fatalf("epoch %d lost samples: %v", epoch, seen)
		}
	}
}

func TestKILRL20DeterministicSeedAndResume(t *testing.T) {
	s1, _ := KILRL20Build("d", 7, 2, 2, 0, kilrl20Samples())
	s2, _ := KILRL20Build("d", 7, 2, 2, 0, kilrl20Samples())
	for i := range s1.Batches {
		if len(s1.Batches[i].SampleIDs) != len(s2.Batches[i].SampleIDs) {
			t.Fatal("size mismatch")
		}
		for j := range s1.Batches[i].SampleIDs {
			if s1.Batches[i].SampleIDs[j] != s2.Batches[i].SampleIDs[j] {
				t.Fatal("seed did not produce deterministic order")
			}
		}
	}
	rest, err := KILRL20Resume(s1, 1)
	if err != nil || len(rest.Batches) != len(s1.Batches)-1 || rest.TotalUpdates != len(rest.Batches) {
		t.Fatalf("resume changed remaining work: %+v err=%v", rest, err)
	}
	if _, err := KILRL20Resume(s1, 99); err == nil {
		t.Fatal("invalid resume count must error")
	}
}

func TestKILRL20BoundsDuplicateAndBudget(t *testing.T) {
	s := kilrl20Samples()
	s[1].ID = "a"
	if _, err := KILRL20Build("d", 1, 1, 1, 0, s); err == nil {
		t.Fatal("duplicate IDs must reject")
	}
	if _, err := KILRL20Build("d", 1, 0, 1, 0, kilrl20Samples()); err == nil {
		t.Fatal("zero epochs must reject")
	}
	if _, err := KILRL20Build("d", 1, 1, 1, 0, kilrl20Samples()); err != nil {
		t.Fatal(err)
	}
	capped, err := KILRL20Build("d", 1, 2, 1, 2, kilrl20Samples())
	if err != nil || capped.TotalUpdates != 2 || len(capped.Batches) != 2 {
		t.Fatalf("max updates not enforced: %+v err=%v", capped, err)
	}
}
