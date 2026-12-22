package strategy

import (
	"strings"
	"testing"
	"time"
)

func TestArenaWorkerClaimHeartbeatComplete(t *testing.T) {
	reg := NewEvidenceRegistry()
	if err := reg.Register("camp1", 1); err != nil {
		t.Fatal(err)
	}
	w := NewArenaWorker("w1", "ARENA_CPU", reg)
	other := NewArenaWorker("w2", "ARENA_CPU", reg)
	lease := &Lease{ID: "camp1", HostRole: "ARENA_CPU", TTL: time.Second}
	if err := w.Claim(lease); err != nil {
		t.Fatal(err)
	}
	if err := other.Claim(lease); err == nil {
		t.Fatal("second active worker must not claim lease")
	}
	if err := other.Heartbeat(lease); err == nil {
		t.Fatal("non-owner heartbeat must fail")
	}
	if err := w.Heartbeat(lease); err != nil {
		t.Fatal(err)
	}
	rec := EvidenceRecord{Kind: EvidenceGame, RunID: "r1", ArtifactPath: "game.json", Hash: strings.Repeat("a", 64)}
	if err := w.Complete(lease, rec); err != nil {
		t.Fatal(err)
	}
	if err := w.Complete(lease, rec); err == nil {
		t.Fatal("duplicate completion must fail")
	}
}

func TestArenaWorkerRejectsWrongHostAndExpired(t *testing.T) {
	reg := NewEvidenceRegistry()
	_ = reg.Register("camp1", 1)
	w := NewArenaWorker("w1", "ARENA_CPU", reg)
	if err := w.Claim(&Lease{ID: "camp1", HostRole: "KTB_CPU"}); err == nil {
		t.Fatal("non-ARENA host must be rejected")
	}
	lease := &Lease{ID: "camp1", HostRole: "ARENA_CPU", TTL: time.Second}
	if err := w.Claim(lease); err != nil {
		t.Fatal(err)
	}
	lease.LastHeartbeat = time.Now().Add(-2 * time.Second)
	if err := w.Complete(lease, EvidenceRecord{}); err == nil {
		t.Fatal("expired lease must not complete")
	}
	if err := w.Fail(lease, "expired"); err == nil {
		t.Fatal("expired lease must not fail")
	}
}
