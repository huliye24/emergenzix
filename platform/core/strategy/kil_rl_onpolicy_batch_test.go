package strategy

import "testing"

func kilrl15NewEpisode(id string) KILRL15Episode {
	return KILRL15Episode{
		ID:               id,
		PolicyHash:       "hash123",
		Grammar:          "v1",
		RewardProtocol:   "prot1",
		DevelopmentSplit: "train",
		PoolSnapshot:     "snapA",
		IsFailure:        false,
	}
}

func TestKILRL15ValidateSuccess(t *testing.T) {
	batch := KILRL15PolicyBatch{Episodes: []KILRL15Episode{kilrl15NewEpisode("ep1"), kilrl15NewEpisode("ep2"), kilrl15NewEpisode("ep3")}}
	if err := batch.Validate(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestKILRL15ValidateDifferentPolicy(t *testing.T) {
	batch := KILRL15PolicyBatch{Episodes: []KILRL15Episode{
		kilrl15NewEpisode("ep1"),
		{ID: "ep2", PolicyHash: "different", Grammar: "v1", RewardProtocol: "prot1", DevelopmentSplit: "train", PoolSnapshot: "snapA", IsFailure: false},
	}}
	if err := batch.Validate(); err == nil {
		t.Fatal("expected error due to differing PolicyHash, got nil")
	}
}

func TestKILRL15ValidateDuplicateID(t *testing.T) {
	batch := KILRL15PolicyBatch{Episodes: []KILRL15Episode{kilrl15NewEpisode("DUP"), kilrl15NewEpisode("DUP")}}
	if err := batch.Validate(); err == nil {
		t.Fatal("expected error due to duplicate episode ID, got nil")
	}
}

func TestKILRL15ValidateEmptyBatch(t *testing.T) {
	batch := KILRL15PolicyBatch{Episodes: []KILRL15Episode{}}
	if err := batch.Validate(); err == nil {
		t.Fatal("expected error due to empty batch, got nil")
	}
}

func TestKILRL15ValidateEmptyField(t *testing.T) {
	batch := KILRL15PolicyBatch{Episodes: []KILRL15Episode{kilrl15NewEpisode("ep1"), {ID: "ep2", PolicyHash: "", Grammar: "v1", RewardProtocol: "prot1", DevelopmentSplit: "train", PoolSnapshot: "snapA", IsFailure: false}}}
	if err := batch.Validate(); err == nil {
		t.Fatal("expected error due to empty PolicyHash, got nil")
	}
}
