package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC262 implements a simple strategy that currently performs no
// trades. It serves as a placeholder for the classic call‑option versus
// perpetual‑long comparison unit tests.
//
// The ID and Version values are intentionally simple so that tests can
// assert them without relying on external constants.
//
// The OnBar method returns an empty slice, signaling that the strategy
// chose to wait/hold in this simplified implementation.
//
// Future work will replace this stub with a concrete risk‑aware
// implementation.

type KRAClassicC262 struct{}

func NewKRAClassicC262() *KRAClassicC262 { return &KRAClassicC262{} }

func (s *KRAClassicC262) ID() string                                          { return "kra_classic_c262" }
func (s *KRAClassicC262) Version() int                                        { return 1 }
func (s *KRAClassicC262) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }
