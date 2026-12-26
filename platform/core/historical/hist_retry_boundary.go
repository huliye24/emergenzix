package historical

import "fmt"

type HistRetryBoundary struct {
	Input, Build, Ledger, Stream string
	Budget, Used                 int
	Committed                    bool
}

func (r HistRetryBoundary) Valid() bool {
	return r.Input != "" && r.Build != "" && r.Ledger != "" && r.Stream != "" && r.Budget >= 1 && r.Budget <= 2 && r.Used >= 0 && r.Used <= r.Budget
}
func (r HistRetryBoundary) Next(event string, saved HistRetryBoundary) (string, error) {
	if !r.Valid() {
		return "", fmt.Errorf("missing grant")
	}
	if event == "receipt-lost" || event == "unknown" {
		return "query", nil
	}
	if event == "cancelled" || event == "disk-full" {
		return "hold", nil
	}
	if event == "success" && saved.Valid() && saved.Committed && saved.Used > 0 && saved.Input == r.Input && saved.Build == r.Build && saved.Ledger == r.Ledger && saved.Stream == r.Stream {
		return "reuse", nil
	}
	if event != "new" && event != "partial" && event != "killed" && event != "success" {
		return "", fmt.Errorf("unknown event")
	}
	if r.Used >= r.Budget {
		return "exhausted", nil
	}
	return "replay-from-start", nil
}
func (r *HistRetryBoundary) Reserve() error {
	if !r.Valid() || r.Used >= r.Budget || r.Committed {
		return fmt.Errorf("no budget")
	}
	r.Used++
	return nil
}
