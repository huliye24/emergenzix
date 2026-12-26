package historical

type HistPressureYield struct {
	Hot, Cool int
	Paused    bool
}

func (p *HistPressureYield) Observe(ok, pressure, timeout bool) string {
	if !ok || pressure || timeout {
		p.Cool = 0
		p.Hot++
	} else {
		p.Hot = 0
		p.Cool++
	}
	if timeout {
		p.Paused = true
		return "TIMEOUT"
	}
	if !ok || p.Hot >= 2 {
		p.Paused = true
	}
	if p.Cool >= 3 {
		p.Paused = false
	}
	if p.Hot >= 2 {
		return "YIELD"
	}
	if p.Paused {
		return "STOP_NEW"
	}
	return "CONTINUE"
}
