package historical

import "fmt"

type HistJob struct {
	ID, Key, Source string
	Priority, Cost  int
	At, Expires     int64
}
type HistJobQueue struct {
	Jobs                     []HistJob
	Limit, PerSource, Budget int
}

func (q *HistJobQueue) Enqueue(j HistJob, now int64) (string, error) {
	if j.ID == "" || j.Key == "" || j.Source == "" || j.Priority < 0 || j.Priority > 2 || j.Cost <= 0 || j.Cost > q.Budget || j.At <= 0 || j.At > now || j.Expires <= now {
		return "", fmt.Errorf("invalid or expired grant")
	}
	count := 0
	var found string
	for _, x := range q.Jobs {
		if x.ID == j.ID && x != j {
			return "", fmt.Errorf("request conflict")
		}
		if x.Key == j.Key {
			found = x.ID
		}
		if x.Source == j.Source {
			count++
		}
	}
	if found != "" {
		return found, nil
	}
	if count >= q.PerSource || len(q.Jobs) >= q.Limit {
		return "", fmt.Errorf("quota")
	}
	q.Jobs = append(q.Jobs, j)
	return j.ID, nil
}
func (q *HistJobQueue) choose(now int64) int {
	best := -1
	var score int64
	for i, x := range q.Jobs {
		if x.At > now {
			continue
		}
		s := (now-x.At)/60 + int64(x.Priority)
		if x.Expires <= now {
			return i
		}
		if best == -1 || s > score || s == score && x.ID < q.Jobs[best].ID {
			best = i
			score = s
		}
	}
	return best
}
