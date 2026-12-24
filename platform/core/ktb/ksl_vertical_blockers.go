package ktb

import "sort"

// KSLVerticalTask is a read-only projection of a board record. Verified means
// the caller holds independent acceptance evidence for this exact revision;
// this helper does not authenticate evidence or modify the board.
type KSLVerticalTask struct {
	ID           string
	Status       string
	Dependencies []string
	Verified     bool
	OwnerGate    bool
}

type KSLVerticalBlocker struct {
	ID      string   `json:"id"`
	Reasons []string `json:"reasons"`
}

type KSLVerticalNext struct {
	ID     string `json:"id"`
	Action string `json:"action"`
}

type KSLVerticalReport struct {
	Ready      bool                 `json:"ready"`
	GraphValid bool                 `json:"graph_valid"`
	Blockers   []KSLVerticalBlocker `json:"blockers"`
	Next       []KSLVerticalNext    `json:"next_prerequisites"`
}

// KSLVerticalBlockers returns deterministic diagnostics for reachable tasks.
// Next describes the lowest unresolved prerequisites only: it is advice, not
// a queue instruction, permission, automatic unblock or owner approval.
func KSLVerticalBlockers(tasks []KSLVerticalTask, targets []string) KSLVerticalReport {
	report := KSLVerticalReport{GraphValid: true, Blockers: []KSLVerticalBlocker{}, Next: []KSLVerticalNext{}}
	reasons := map[string]map[string]bool{}
	add := func(id, reason string) {
		if reasons[id] == nil {
			reasons[id] = map[string]bool{}
		}
		reasons[id][reason] = true
	}
	fault := func(id, reason string) {
		report.GraphValid = false
		add(id, reason)
	}
	uniqueSorted := func(in []string) []string {
		out := append([]string(nil), in...)
		sort.Strings(out)
		k := 0
		for _, v := range out {
			if k == 0 || v != out[k-1] {
				out[k] = v
				k++
			}
		}
		return out[:k]
	}
	equal := func(a, b KSLVerticalTask) bool {
		if a.Status != b.Status || a.Verified != b.Verified || a.OwnerGate != b.OwnerGate || len(a.Dependencies) != len(b.Dependencies) {
			return false
		}
		for i := range a.Dependencies {
			if a.Dependencies[i] != b.Dependencies[i] {
				return false
			}
		}
		return true
	}
	index := map[string]KSLVerticalTask{}
	conflict := map[string]bool{}
	for _, task := range tasks {
		if task.ID == "" {
			fault("", "empty_task_id")
			continue
		}
		task.Dependencies = uniqueSorted(task.Dependencies)
		if old, ok := index[task.ID]; ok {
			if !equal(old, task) {
				conflict[task.ID] = true
			}
			continue
		}
		index[task.ID] = task
	}

	if len(targets) == 0 {
		fault("", "no_targets")
	}
	// state: 0 unseen, 1 current recursion stack, 2 evaluated.
	state := map[string]uint8{}
	satisfied := map[string]bool{}
	ownDepsOK := map[string]bool{}
	stack := []string{}
	terminal := func(s string) bool { return s == "done" || s == "reviewed" || s == "reported" }
	var visit func(string) bool
	visit = func(id string) bool {
		switch state[id] {
		case 2:
			return satisfied[id]
		case 1:
			// Mark every participant in the current cycle; callers remain
			// blocked by dependency_unverified. No suggestions for invalid DAG.
			for i := len(stack) - 1; i >= 0; i-- {
				fault(stack[i], "dependency_cycle")
				if stack[i] == id {
					break
				}
			}
			return false
		}
		task, found := index[id]
		if !found {
			fault(id, "unknown_task_id")
			state[id] = 2
			return false
		}
		if conflict[id] {
			fault(id, "contradictory_duplicate_task")
			state[id] = 2
			return false
		}
		state[id] = 1
		stack = append(stack, id)
		depsOK := true
		for _, dep := range task.Dependencies {
			if !visit(dep) {
				depsOK = false
			}
		}
		stack = stack[:len(stack)-1]
		ownDepsOK[id] = depsOK
		if !depsOK {
			add(id, "dependency_unverified")
		}

		if terminal(task.Status) {
			if !task.Verified {
				add(id, "independent_verification_missing")
			}
		} else {
			switch task.Status {
			case "ready", "backlog", "blocked", "running", "needs_fix", "scheduled", "deferred_v1_1", "owner-maintenance":
				add(id, "status:"+task.Status)
			default:
				add(id, "unknown_status")
			}
		}
		if task.OwnerGate && (!terminal(task.Status) || !task.Verified) {
			add(id, "owner_action_required")
		}
		satisfied[id] = terminal(task.Status) && task.Verified && depsOK && len(reasons[id]) == 0
		state[id] = 2
		return satisfied[id]
	}
	allOK := len(targets) > 0
	for _, id := range uniqueSorted(targets) {
		if !visit(id) {
			allOK = false
		}
	}

	ids := make([]string, 0, len(reasons))
	for id := range reasons {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		rs := make([]string, 0, len(reasons[id]))
		for r := range reasons[id] {
			rs = append(rs, r)
		}
		sort.Strings(rs)
		report.Blockers = append(report.Blockers, KSLVerticalBlocker{ID: id, Reasons: rs})
		if report.GraphValid && ownDepsOK[id] && !satisfied[id] {
			task := index[id]
			action := "inspect"
			switch {
			case task.OwnerGate || task.Status == "owner-maintenance":
				action = "owner_action"
			case terminal(task.Status):
				action = "independent_review"
			case task.Status == "running":
				action = "wait"
			case task.Status == "needs_fix":
				action = "bounded_repair"
			case task.Status == "ready" || task.Status == "backlog":
				action = "review_for_dispatch"
			}
			report.Next = append(report.Next, KSLVerticalNext{ID: id, Action: action})
		}
	}
	report.Ready = allOK && report.GraphValid && len(report.Blockers) == 0
	return report
}
