package historical

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"time"
)

type HistoryResultV1 struct {
	Key, Market, Engine, Symbol, Availability, Failure string
	Start, End                                         int64
	Decisions                                          []HistDecision
	Arms                                               []HistArmResult
	HoldBps, FlatBps                                   int64
}

func (r HistoryResultV1) Digest() (string, error) {
	b, e := json.Marshal(r)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

type HistResultEnvelope struct {
	Business HistoryResultV1
	Attempt  HistExperimentAttempt
	Digest   string
}

func HistResultV1(symbol string, policy int, market string, attempt HistExperimentAttempt, h, d []domain.Bar) (out HistResultEnvelope, err error) {
	out.Attempt = attempt
	r := &out.Business
	r.Market = market
	r.Symbol = symbol
	r.Engine = "state64/v1-warm221"
	r.Availability = "close_time_proxy_no_receive_timestamps"
	defer func() {
		if err != nil {
			r.Failure = err.Error()
		}
		var e error
		out.Digest, e = r.Digest()
		if e != nil {
			err = e
		}
	}()
	if !attempt.Valid() || len(h) != 263 || len(d) != 310 || policy < 0 || policy > 4 {
		return out, fmt.Errorf("incomplete request")
	}
	r.Start = h[220].CloseTime
	r.End = h[262].CloseTime
	cfg := DefaultConfig()
	req := HistRequestV1{RequestID: attempt.Request, Source: attempt.Worker, Purpose: "offline", Contract: symbol, Start: time.UnixMilli(r.Start), End: time.UnixMilli(r.End), DataCutoff: r.End / 1000, StrategyVersion: fmt.Sprint("stop/", policy), EngineVersion: r.Engine, Seed: "paired", Fee: cfg.FeeRate, Risk: cfg.Risk.CumulativeLossUSDT, InputSummaries: map[string]string{"market": market, "policy": fmt.Sprint(policy), "costs": fmt.Sprint(cfg.Slippage)}}
	r.Key, err = HistExperimentKey(req)
	if err != nil {
		return out, err
	}
	for _, code := range []int{2, policy} {
		arm, e := HistEngineBridge(symbol, r.Engine, h, d, code)
		if e != nil {
			return out, e
		}
		r.Arms = append(r.Arms, arm)
	}
	// One-unit notional buy and hold from the next open, round-trip costs.
	b := h[221].Open * (1 + cfg.Slippage) * (1 + cfg.FeeRate)
	s := h[262].Close * (1 - cfg.Slippage) * (1 - cfg.FeeRate)
	r.HoldBps = int64(math.Round((s/b - 1) * 1e4))
	r.Decisions, err = HistDecisionPanel(h, d)
	return out, err
}
