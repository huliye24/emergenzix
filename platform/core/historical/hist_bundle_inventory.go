package historical

import (
	"fmt"
	"regexp"
)

type HistChunk struct {
	Kind, Hash string
	Bytes      int64
	Sealed     bool
}
type HistBundle struct {
	Version, Target, Code, Market, Policy, Cost string
	Cutoff                                      int64
	Chunks                                      []HistChunk
}

var histBundleHash = regexp.MustCompile("^[0-9a-f]{64}$")

func (b HistBundle) Validate() error {
	if b.Version != "v1" || b.Target == "" || b.Cutoff <= 0 || len(b.Chunks) > 4096 {
		return fmt.Errorf("manifest")
	}
	for _, v := range []string{b.Code, b.Market, b.Policy, b.Cost} {
		if !histBundleHash.MatchString(v) {
			return fmt.Errorf("identity")
		}
	}
	need := map[string]bool{"binary": true, "data": true, "state": true, "config": true, "pending": true, "evidence": true}
	seen := map[string]bool{}
	for _, c := range b.Chunks {
		if _, ok := need[c.Kind]; !ok || !c.Sealed || c.Bytes < 1 || !histBundleHash.MatchString(c.Hash) || seen[c.Hash] {
			return fmt.Errorf("unexpected chunk")
		}
		seen[c.Hash] = true
		need[c.Kind] = false
	}
	for _, missing := range need {
		if missing {
			return fmt.Errorf("incomplete")
		}
	}
	return nil
}
