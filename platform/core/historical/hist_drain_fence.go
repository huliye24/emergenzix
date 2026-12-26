package historical

import "fmt"

type HistDrain struct {
	Owner                                                 string
	Epoch                                                 uint64
	Water                                                 uint64
	Frozen, Drained, Reconciled, Approved, ShadowVerified bool
	Keys                                                  map[string]bool
}

func (x HistDrain) Handoff(target string, expected uint64, water uint64) (HistDrain, error) {
	if !x.Frozen || !x.Drained || !x.Reconciled || !x.Approved || !x.ShadowVerified || x.Owner == target || target != "a10" && target != "cpu" || expected != x.Epoch || water != x.Water || expected == ^uint64(0) {
		return x, fmt.Errorf("hold")
	}
	x.Owner = target
	x.Epoch++
	x.Frozen = false
	x.Drained = false
	x.Approved = false
	x.ShadowVerified = false
	return x, nil
}
func (x *HistDrain) Commit(owner, key string, gen uint64) bool {
	done, known := x.Keys[key]
	if !known || done || x.Frozen || x.Owner != owner || gen != x.Epoch {
		return false
	}
	x.Keys[key] = true
	return true
}
