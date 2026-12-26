package strategy

import "strings"

// FrozenPool is a pre-window UTC watchlist. No performance data enter selection.
// Names identify canonical contracts in the frozen snapshot.
type FrozenPool struct {
	Snapshot             string
	FrozenAt, Start, End int64
	Contracts            []string
}

func (p FrozenPool) Watchlist(at int64) ([]string, bool) {
	if strings.TrimSpace(p.Snapshot) == "" || p.FrozenAt <= 0 || p.Start <= p.FrozenAt || p.End <= p.Start || p.End > 253402300799 || p.Start/86400 != (p.End-1)/86400 || at < p.Start || at >= p.End || len(p.Contracts) > 3 || len(p.Contracts) == 0 {
		return nil, false
	}
	seen := map[string]bool{}
	for _, k := range p.Contracts {
		if k == "" || strings.TrimSpace(k) != k || strings.ToUpper(k) != k || seen[k] {
			return nil, false
		}
		seen[k] = true
	}
	return append([]string(nil), p.Contracts...), true
}
