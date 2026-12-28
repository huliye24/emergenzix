package historical

import "sort"

// Durations are bars. Upper bounds include equality. Left-truncated
// episodes have unknown onset and are excluded from every risk set.
type DwellObservation struct {
	Asset, State  string
	At, Available int64
}
type DwellEpisode struct {
	Asset, State string
	Bars         int
	Left, Right  bool
}
type DwellBucket struct {
	AtRisk, Exits, Censored int
	ExitRate                float64
	Defined                 bool
}
type DwellReport struct {
	Expected, Observed int
	Episodes           []DwellEpisode
	Table              map[string][]DwellBucket
}

func StateDwell(v []DwellObservation, assets, states []string, upper []int, start, step, cutoff int64) (DwellReport, bool) {
	bad := DwellReport{}
	if start <= 0 || step <= 0 || cutoff < start || len(assets) == 0 || len(assets) > 1000 || len(states) == 0 || len(states) > 256 || len(upper) == 0 || len(upper) > 128 || len(v) > 100000 || (cutoff-start)/step >= 100000 {
		return bad, false
	}
	slots := 1 + int((cutoff-start)/step)
	if slots*len(assets) > 100000 || upper[len(upper)-1] < slots {
		return bad, false
	}
	for i, b := range upper {
		if b <= 0 || i > 0 && upper[i-1] >= b {
			return bad, false
		}
	}
	r := DwellReport{Expected: slots * len(assets), Observed: len(v), Table: map[string][]DwellBucket{}}
	for _, s := range states {
		if s == "" || r.Table[s] != nil {
			return bad, false
		}
		r.Table[s] = make([]DwellBucket, len(upper))
	}
	groups := map[string][]DwellObservation{}
	for _, a := range assets {
		if _, ok := groups[a]; ok || a == "" {
			return bad, false
		}
		groups[a] = nil
	}
	for _, x := range v {
		g, ok := groups[x.Asset]
		if !ok || r.Table[x.State] == nil || x.At < start || x.At > cutoff || x.Available < x.At || x.Available > cutoff || (x.At-start)%step != 0 || len(g) > 0 && x.At <= g[len(g)-1].At {
			return bad, false
		}
		groups[x.Asset] = append(g, x)
	}
	for _, a := range assets {
		g := groups[a]
		for i := 0; i < len(g); {
			j := i + 1
			for j < len(g) && g[j].At-g[j-1].At == step && g[j].State == g[i].State {
				j++
			}
			e := DwellEpisode{a, g[i].State, j - i, i == 0 || g[i].At-g[i-1].At > step, j == len(g) || g[j].At-g[j-1].At > step}
			r.Episodes = append(r.Episodes, e)
			i = j
			if e.Left {
				continue
			}
			b := sort.SearchInts(upper, e.Bars)
			t := r.Table[e.State]
			for k := 0; k <= b; k++ {
				t[k].AtRisk++
			}
			if e.Right {
				t[b].Censored++
			} else {
				t[b].Exits++
			}
		}
	}
	for _, t := range r.Table {
		for i, x := range t {
			if x.AtRisk > 0 {
				t[i].ExitRate = float64(x.Exits) / float64(x.AtRisk)
				t[i].Defined = true
			}
		}
	}
	return r, true
}
