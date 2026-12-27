package strategy

import (
	"errors"
)

// KRAFABIOC326Direction indicates breakout direction.
type KRAFABIOC326Direction string

const (
	KRAFABIOC326DirectionUp   KRAFABIOC326Direction = "up"
	KRAFABIOC326DirectionDown KRAFABIOC326Direction = "down"
)

// KRAFABIOC326Candle represents a single OHLC bar.
type KRAFABIOC326Candle struct {
	Open  float64
	High  float64
	Low   float64
	Close float64
}

// KRAFABIOC326BreakoutConfig holds configuration for breakout detection.
type KRAFABIOC326BreakoutConfig struct {
	KRAFABIOC326Direction KRAFABIOC326Direction
	FrozenCandles         int
	TradeEvidence         bool
}

// KRAFABIOC326BreakoutResult contains the result of a breakout detection.
type KRAFABIOC326BreakoutResult struct {
	Breakout              bool
	KRAFABIOC326Direction KRAFABIOC326Direction
	Price                 float64
	Evidence              string
}

// KRAFABIOC326DetectIVB detects an initial breakout after a frozen interval.
func KRAFABIOC326DetectIVB(candles []KRAFABIOC326Candle, cfg KRAFABIOC326BreakoutConfig) (KRAFABIOC326BreakoutResult, error) {
	if len(candles) < cfg.FrozenCandles+1 {
		return KRAFABIOC326BreakoutResult{}, errors.New("insufficient candles for breakout detection")
	}
	if cfg.KRAFABIOC326Direction != KRAFABIOC326DirectionUp && cfg.KRAFABIOC326Direction != KRAFABIOC326DirectionDown {
		return KRAFABIOC326BreakoutResult{}, errors.New("unsupported breakout direction")
	}

	var refHigh, refLow float64
	if cfg.KRAFABIOC326Direction == KRAFABIOC326DirectionUp {
		refHigh = candles[0].High
		for i := 1; i < cfg.FrozenCandles; i++ {
			if candles[i].High > refHigh {
				refHigh = candles[i].High
			}
		}
	}
	if cfg.KRAFABIOC326Direction == KRAFABIOC326DirectionDown {
		refLow = candles[0].Low
		for i := 1; i < cfg.FrozenCandles; i++ {
			if candles[i].Low < refLow {
				refLow = candles[i].Low
			}
		}
	}

	last := candles[len(candles)-1]
	breakout := false
	if cfg.KRAFABIOC326Direction == KRAFABIOC326DirectionUp && last.Close > refHigh {
		breakout = true
	} else if cfg.KRAFABIOC326Direction == KRAFABIOC326DirectionDown && last.Close < refLow {
		breakout = true
	}

	result := KRAFABIOC326BreakoutResult{Breakout: breakout, KRAFABIOC326Direction: cfg.KRAFABIOC326Direction, Price: 0.0, Evidence: ""}
	if breakout {
		result.Price = last.Close
		if cfg.TradeEvidence {
			result.Evidence = "order"
		}
	}

	return result, nil
}
