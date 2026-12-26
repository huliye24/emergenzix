package historical

import "fmt"

type HistMigrationSimulation struct {
	Days           []HistPressureDay
	Bundle         HistBundle
	CPU            HistHostReadiness
	Chunks         map[string]HistChunk
	Source, Shadow []HistResultEnvelope
	Grant          HistDrain
}

func (m HistMigrationSimulation) Plan() (log []string, err error) {
	if HistMigrationPressure(m.Days).Verdict != "evaluate" {
		return log, fmt.Errorf("pressure")
	}
	log = append(log, "evaluate")
	if !m.CPU.Ready(m.Bundle) {
		return log, fmt.Errorf("host")
	}
	log = append(log, "ready")
	if jobs, e := HistTransferPlan(m.Bundle, m.Chunks); e != nil || len(jobs) != 0 {
		return log, fmt.Errorf("incomplete transfer")
	}
	log = append(log, "sealed")
	if e := HistShadowParity(m.Source, m.Shadow, false); e != nil {
		return log, e
	}
	for _, r := range m.Source {
		log = append(log, r.Digest)
	}
	m.Grant.ShadowVerified = true
	g, e := m.Grant.Handoff("cpu", m.Grant.Epoch, m.Grant.Water)
	if e != nil {
		return log, e
	}
	return append(log, fmt.Sprintf("cpu/%d", g.Epoch)), nil
}
