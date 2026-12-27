package strategy

import "testing"

func TestKILRL07KilRLEnvState_Valid(t *testing.T) {
	state, err := KILRL07NewKilRLEnvState("ep1", []string{"token1", "token2"}, "summary", "v0", 5, 10, "hash123", "splitA", "generating")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if state.EpisodeID != "ep1" || state.Phase != "generating" {
		t.Fatalf("state fields not set correctly: %+v", state)
	}
}

func TestKILRL07KilRLEnvState_EmptyPrefix(t *testing.T) {
	_, err := KILRL07NewKilRLEnvState("ep1", []string{}, "summary", "v0", 5, 10, "hash123", "splitA", "generating")
	if err == nil {
		t.Fatalf("expected error for empty prefix")
	}
}

func TestKILRL07KilRLEnvState_DuplicateTokens(t *testing.T) {
	_, err := KILRL07NewKilRLEnvState("ep1", []string{"t", "t"}, "summary", "v0", 5, 10, "hash123", "splitA", "generating")
	if err == nil {
		t.Fatalf("expected error for duplicate token")
	}
}

func TestKILRL07KilRLEnvState_PhaseConstraints(t *testing.T) {
	// Generating with zero steps should error
	_, err := KILRL07NewKilRLEnvState("ep1", []string{"t"}, "summary", "v0", 0, 10, "hash123", "splitA", "generating")
	if err == nil {
		t.Fatalf("expected error for generating phase with zero steps")
	}
	// Terminal with steps remaining should error
	_, err = KILRL07NewKilRLEnvState("ep1", []string{"t"}, "summary", "v0", 1, 10, "hash123", "splitA", "terminal")
	if err == nil {
		t.Fatalf("expected error for terminal phase with steps remaining")
	}
}

func TestKILRL07KilRLEnvState_Immutability(t *testing.T) {
	prefix := []string{"a", "b"}
	state, _ := KILRL07NewKilRLEnvState("ep1", prefix, "summary", "v0", 5, 10, "hash123", "splitA", "generating")
	// mutate original slice
	prefix[0] = "changed"
	if state.Prefix[0] == "changed" {
		t.Fatalf("state prefix was mutated via external slice")
	}
}

func TestKILRL07KilRLEnvState_HashConsistency(t *testing.T) {
	state, _ := KILRL07NewKilRLEnvState("ep1", []string{"t1"}, "summary", "v0", 5, 10, "hash123", "splitA", "generating")
	hash1 := state.Hash()
	hash2 := state.Hash()
	if hash1 != hash2 {
		t.Fatalf("hashes differ: %s vs %s", hash1, hash2)
	}
}
