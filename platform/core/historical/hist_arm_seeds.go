package historical

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
)

type HistArm struct {
	Symbol, Name, Instance string
	Params                 map[string]float64
}

func HistArmSeeds(seed string, arms []HistArm) ([]HistArm, error) {
	ids := map[[2]string]bool{}
	instances := map[string]bool{}
	var out []HistArm
	for _, a := range arms {
		k := [2]string{a.Symbol, a.Name}
		if seed == "" || a.Symbol == "" || a.Name == "" || a.Instance == "" || ids[k] || instances[a.Instance] {
			return nil, fmt.Errorf("identity")
		}
		ids[k] = true
		instances[a.Instance] = true
		v := map[string]float64{}
		for key, n := range a.Params {
			v[key] = n
		}
		a.Params = v
		out = append(out, a)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty")
	}
	for _, a := range out {
		for _, name := range []string{"baseline", "flat", "candidate"} {
			if !ids[[2]string{a.Symbol, name}] {
				return nil, fmt.Errorf("missing control")
			}
		}
	}
	return out, nil
}
func (a HistArm) Stream(seed, channel string) uint64 {
	name := a.Name
	if channel == "shock" {
		name = ""
	}
	b, _ := json.Marshal([4]string{seed, a.Symbol, name, channel})
	sum := sha256.Sum256(b)
	return binary.BigEndian.Uint64(sum[:8])
}
