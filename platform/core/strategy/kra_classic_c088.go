package strategy

import (
	"errors"
)

// KraClassicC088 implements a simplified multi-layer risk calculator for
// the classic C088 strategy.  The structure stores risk values per layer
// and recomputes the total risk each time a layer is added, removed or
// updated.  It does not perform any external look‑ups and keeps the
// implementation deterministic and side‑effect free, making it suitable
// for offline simulation and unit testing.
type KRAC088KraClassicC088 struct {
	layers map[string]float64
}

// NewKraClassicC088 creates a new calculator with an empty layer set.
func KRAC088NewKraClassicC088() *KRAC088KraClassicC088 {
	return &KRAC088KraClassicC088{layers: make(map[string]float64)}
}

// AddLayer inserts a new layer with the given risk.  The function returns
// an error if the layer ID already exists or if the provided risk is
// negative.  Adding a layer triggers an internal aggregation so that
// TotalRisk is always up‑to‑date.
func (k *KRAC088KraClassicC088) AddLayer(id string, risk float64) error {
	if risk < 0 {
		return errors.New("risk cannot be negative")
	}
	if _, exists := k.layers[id]; exists {
		return errors.New("layer already exists")
	}
	k.layers[id] = risk
	return nil
}

// RemoveLayer deletes an existing layer.  Removing a non‑existent layer
// is a no‑op and does not return an error.
func (k *KRAC088KraClassicC088) RemoveLayer(id string) {
	delete(k.layers, id)
}

// UpdateLayer changes the risk for the specified layer.  An error is
// returned if the layer does not exist or if the new risk is negative.
func (k *KRAC088KraClassicC088) UpdateLayer(id string, risk float64) error {
	if risk < 0 {
		return errors.New("risk cannot be negative")
	}
	if _, exists := k.layers[id]; !exists {
		return errors.New("layer does not exist")
	}
	k.layers[id] = risk
	return nil
}

// GetRisk returns the risk value for the requested layer.  A zero value
// is returned if the layer is not present.
func (k *KRAC088KraClassicC088) GetRisk(id string) float64 {
	return k.layers[id]
}

// TotalRisk aggregates the risk of all active layers.  The aggregation
// is performed on demand to keep the implementation simple.
func (k *KRAC088KraClassicC088) TotalRisk() float64 {
	var total float64
	for _, r := range k.layers {
		total += r
	}
	return total
}

// Validate checks that the calculator's internal state is coherent.
// Currently the check guarantees that no layer has a negative risk.
// The function can be extended to include more advanced validation
// logic (e.g. budget checks) without affecting callers.
func (k *KRAC088KraClassicC088) Validate() error {
	for id, risk := range k.layers {
		if risk < 0 {
			return errors.New("negative risk for layer " + id)
		}
	}
	return nil
}
