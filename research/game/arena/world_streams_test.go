package arena

import "testing"

func TestArenaDeterminism(t *testing.T) {
    stream := NewArenaStream(12345)
    v1, err := stream.ArenaDraw("SYM", "A1", "exo", 0, 0)
    if err != nil { t.Fatalf("unexpected error: %v", err) }
    v2, err := stream.ArenaDraw("SYM", "A1", "exo", 0, 0)
    if err != nil { t.Fatalf("unexpected error: %v", err) }
    if v1 != v2 { t.Fatalf("deterministic draw mismatch: %d vs %d", v1, v2) }
    v3, _ := stream.ArenaDraw("SYM", "A1", "exo", 1, 0)
    if v1 == v3 { t.Fatalf("different tick produced same value") }
}

func TestArenaPrivateExclusion(t *testing.T) {
    stream := NewArenaStream(12345)
    p, err := stream.ArenaDraw("SYM", "A1", "private_A1", 0, 0)
    if err != nil { t.Fatalf("unexpected error: %v", err) }
    e, err := stream.ArenaDraw("SYM", "A1", "exo", 0, 0)
    if err != nil { t.Fatalf("unexpected error: %v", err) }
    if p == e { t.Fatalf("private and exogenous draws should differ") }
}

func TestArenaActorOrder(t *testing.T) {
    stream := NewArenaStream(12345)
    r1, _ := stream.ArenaDraw("SYM", "A1", "exo", 0, 0)
    r2, _ := stream.ArenaDraw("SYM", "A2", "exo", 0, 0)
    // Order independent: same results regardless of call sequence
    stream2 := NewArenaStream(12345)
    r2b, _ := stream2.ArenaDraw("SYM", "A2", "exo", 0, 0)
    r1b, _ := stream2.ArenaDraw("SYM", "A1", "exo", 0, 0)
    if r1 != r1b || r2 != r2b { t.Fatalf("actor order affected results") }
}

func TestArenaInvalidName(t *testing.T) {
    stream := NewArenaStream(12345)
    _, err := stream.ArenaDraw("SYM", "A1", "invalid#name", 0, 0)
    if err == nil { t.Fatalf("expected error on invalid channel name") }
}
