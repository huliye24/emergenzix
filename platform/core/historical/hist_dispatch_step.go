package historical

import "sync"

type HistDispatcher struct {
	mu         sync.Mutex
	Queue      HistJobQueue
	Active     string
	Generation uint64
	Pressure   HistPressureYield
}
type HistDispatchPlan struct {
	Action, Key string
	Generation  uint64
	ReviewAt    int64
}

func (d *HistDispatcher) Step(now int64, free int, healthy, pressure, timeout bool) HistDispatchPlan {
	d.mu.Lock()
	defer d.mu.Unlock()
	action := d.Pressure.Observe(healthy, pressure, timeout)
	if d.Active != "" {
		return HistDispatchPlan{action, d.Active, d.Generation, now + 30}
	}
	i := d.Queue.choose(now)
	if i < 0 {
		return HistDispatchPlan{Action: "IDLE"}
	}
	j := d.Queue.Jobs[i]
	if j.Expires <= now {
		d.Queue.Jobs = append(d.Queue.Jobs[:i], d.Queue.Jobs[i+1:]...)
		return HistDispatchPlan{Action: "EXPIRED", Key: j.Key}
	}
	if free < j.Cost || action != "CONTINUE" || pressure {
		next := now + 30
		if j.Expires < next {
			next = j.Expires
		}
		return HistDispatchPlan{Action: "DEFER", Key: j.Key, ReviewAt: next}
	}
	d.Queue.Jobs = append(d.Queue.Jobs[:i], d.Queue.Jobs[i+1:]...)
	d.Generation++
	d.Active = j.Key
	return HistDispatchPlan{"START", j.Key, d.Generation, now + 30}
}
func (d *HistDispatcher) Exit(key string, generation uint64, observed bool) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !observed || key == "" || key != d.Active || generation != d.Generation {
		return false
	}
	d.Active = ""
	return true
}
