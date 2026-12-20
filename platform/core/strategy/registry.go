package strategy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type Context struct {
	Instrument string
	NowMs      int64
	EquityUSDT float64
}

// Strategy proposes decisions. It never creates order intents, calculates
// position size, or calls an exchange adapter.
type Strategy interface {
	ID() string
	Version() int
	OnBar(ctx Context, bar domain.Bar) []domain.Decision
}

type Registry struct {
	mu    sync.RWMutex
	items map[string]Strategy
}

func NewRegistry() *Registry {
	return &Registry{items: map[string]Strategy{}}
}

func key(id string, version int) string {
	return strings.TrimSpace(id) + "@" + fmt.Sprintf("%d", version)
}

func (r *Registry) Register(s Strategy) error {
	if s == nil {
		return errors.New("strategy is nil")
	}
	id := strings.TrimSpace(s.ID())
	if id == "" {
		return errors.New("strategy id is empty")
	}
	if s.Version() <= 0 {
		return errors.New("strategy version must be > 0")
	}
	k := key(id, s.Version())
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.items[k]; exists {
		return fmt.Errorf("duplicate strategy %s", k)
	}
	r.items[k] = s
	return nil
}

func (r *Registry) Resolve(id string, version int) (Strategy, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.items[key(id, version)]
	return s, ok
}

func (r *Registry) List() []domain.StrategySpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.StrategySpec, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, domain.StrategySpec{ID: s.ID(), Version: s.Version()})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID == out[j].ID {
			return out[i].Version < out[j].Version
		}
		return out[i].ID < out[j].ID
	})
	return out
}
