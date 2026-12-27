package strategy

import (
	"errors"
	"sort"
	"strings"
)

const (
	KILSR03StatusOK       = "OK"
	KILSR03StatusConflict = "CONFLICT"
	KILSR03StatusInvalid  = "INVALID"
)

type KILSR03Node struct {
	ID               string
	Parent           string
	Template         string
	Family           string
	Expression       string
	CanonicalVersion string
	Hash             string
	Split            string
	Domain           string
	ProbeCollision   bool
}

type KILSR03Group struct {
	Key     string
	NodeIDs []string
	Splits  []string
}

type KILSR03Result struct {
	Status    string
	Groups    []KILSR03Group
	Conflicts []string
}

func kilsr03Canonical(expr string) string {
	e := strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	// Conservative commutative normal form only for simple top-level +/*.
	for _, op := range []string{"+", "*"} {
		if strings.Count(e, op) == 1 && !strings.Contains(e, "(") {
			parts := strings.Split(e, op)
			if len(parts) == 2 {
				if parts[1] < parts[0] {
					parts[0], parts[1] = parts[1], parts[0]
				}
				return parts[0] + op + parts[1]
			}
		}
	}
	return e
}

// KILSR03Audit groups corpus lineage conservatively. Numerical probe
// collisions are only suspect, not proof of equivalence.
func KILSR03Audit(nodes []KILSR03Node) (KILSR03Result, error) {
	out := KILSR03Result{Status: KILSR03StatusOK}
	if len(nodes) > 4096 {
		return out, errors.New("too many corpus nodes")
	}
	byID := map[string]KILSR03Node{}
	seenFamily := map[string]map[string]bool{}
	for _, n := range nodes {
		if n.ID == "" || n.Expression == "" || n.Split == "" || n.Family == "" {
			out.Status = KILSR03StatusInvalid
			out.Conflicts = append(out.Conflicts, "incomplete_node:"+n.ID)
			continue
		}
		if _, dup := byID[n.ID]; dup {
			out.Status = KILSR03StatusInvalid
			out.Conflicts = append(out.Conflicts, "duplicate_id:"+n.ID)
			continue
		}
		byID[n.ID] = n
		key := n.Family + "|" + n.Template + "|" + kilsr03Canonical(n.Expression)
		if seenFamily[key] == nil {
			seenFamily[key] = map[string]bool{}
		}
		seenFamily[key][n.Split] = true
		if n.ProbeCollision {
			// Suspect, not equivalence; keep a visible conflict for review.
			out.Conflicts = append(out.Conflicts, "suspicious_probe_collision:"+n.ID)
		}
	}
	// explicit cycles and unknown parent ancestry
	for _, n := range nodes {
		if n.Parent != "" {
			if _, ok := byID[n.Parent]; !ok {
				out.Status = KILSR03StatusInvalid
				out.Conflicts = append(out.Conflicts, "unknown_parent:"+n.ID)
				continue
			}
			seen := map[string]bool{n.ID: true}
			cur := n.Parent
			for cur != "" {
				if seen[cur] {
					out.Status = KILSR03StatusInvalid
					out.Conflicts = append(out.Conflicts, "cycle:"+n.ID)
					break
				}
				seen[cur] = true
				cur = byID[cur].Parent
			}
		}
	}
	keys := make([]string, 0, len(seenFamily))
	for k := range seenFamily {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		groups := map[string]bool{}
		for _, n := range nodes {
			key := n.Family + "|" + n.Template + "|" + kilsr03Canonical(n.Expression)
			if key == k {
				groups[n.ID] = true
			}
		}
		ids := make([]string, 0, len(groups))
		for id := range groups {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		splits := make([]string, 0, len(seenFamily[k]))
		for s := range seenFamily[k] {
			splits = append(splits, s)
		}
		sort.Strings(splits)
		out.Groups = append(out.Groups, KILSR03Group{Key: k, NodeIDs: ids, Splits: splits})
		if len(splits) > 1 {
			out.Status = KILSR03StatusConflict
			out.Conflicts = append(out.Conflicts, "cross_split_equivalence:"+k)
		}
	}
	sort.Strings(out.Conflicts)
	if out.Status == KILSR03StatusOK && len(out.Conflicts) > 0 {
		out.Status = KILSR03StatusConflict
	}
	return out, nil
}
