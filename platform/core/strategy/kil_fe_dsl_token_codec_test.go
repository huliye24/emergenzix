package strategy

import "testing"

func TestValidRoundtrip(t *testing.T) {
	codec := NewTokenCodec()
	src := "BEGIN 5(volume-unit) volume Add 2d Sum END"
	tokens, err := codec.Parse(src)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	encoded := codec.Encode(tokens)
	if encoded != src {
		t.Fatalf("roundtrip mismatch: got %q want %q", encoded, src)
	}
}

func TestMissingEnd(t *testing.T) {
	codec := NewTokenCodec()
	src := "BEGIN 5(volume-unit) volume Add 2d Sum"
	if _, err := codec.Parse(src); err == nil {
		t.Fatalf("expected error for missing END")
	}
}

func TestMarkerCollision(t *testing.T) {
	codec := NewTokenCodec()
	src := "BEGIN BEGIN 5(volume-unit) volume Add 2d Sum END"
	if _, err := codec.Parse(src); err == nil {
		t.Fatalf("expected error for duplicate BEGIN")
	}
}

func TestTrailingPayload(t *testing.T) {
	codec := NewTokenCodec()
	src := "BEGIN 5(volume-unit) volume Add 2d Sum END 0"
	if _, err := codec.Parse(src); err == nil {
		t.Fatalf("expected error for trailing payload")
	}
}

func TestDigest(t *testing.T) {
	codec := NewTokenCodec()
	src := "BEGIN 5(volume-unit) volume Add 2d Sum END"
	tokens, err := codec.Parse(src)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	expected := codec.Hash(tokens)
	recomputed := codec.Hash(tokens)
	if expected != recomputed {
		t.Fatalf("hash mismatch: %s vs %s", expected, recomputed)
	}
}
