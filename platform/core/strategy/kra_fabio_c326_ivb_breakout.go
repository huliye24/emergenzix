package strategy

import (
	"errors"
)

// Direction indicates breakout direction.
type Direction string

const (
	DirectionUp   Direction = "up"
	DirectionDown Direction = "down"
)

// Candle represents a single OHLC bar.
type Candle struct {
	Open  float64
	High  float64
	Low   float64
	Close float64
}

// BreakoutConfig holds configuration for breakout detection.
type BreakoutConfig struct {
	Direction     Direction
	FrozenCandles int
	TradeEvidence bool
}

// BreakoutResult contains the result of a breakout detection.
type BreakoutResult struct {
	Breakout  bool
	Direction Direction
	Price     float64
	Evidence  string
}

// DetectIVB detects an initial breakout after a frozen interval.
func DetectIVB(candles []Candle, cfg BreakoutConfig) (BreakoutResult, error) {
	if len(candles) < cfg.FrozenCandles+1 {
		return BreakoutResult{}, errors.New("insufficient candles for breakout detection")
	}
	if cfg.Direction != DirectionUp && cfg.Direction != DirectionDown {
		return BreakoutResult{}, errors.New("unsupported breakout direction")
	}

	var refHigh, refLow float64
	if cfg.Direction == DirectionUp {
		refHigh = candles[0].High
		for i := 1; i < cfg.FrozenCandles; i++ {
			if candles[i].High > refHigh {
				refHigh = candles[i].High
			}
		}
	}
	if cfg.Direction == DirectionDown {
		refLow = candles[0].Low
		for i := 1; i < cfg.FrozenCandles; i++ {
			if candles[i].Low < refLow {
				refLow = candles[i].Low
			}
		}
	}

	last := candles[len(candles)-1]
	breakout := false
	if cfg.Direction == DirectionUp && last.Close > refHigh {
		breakout = true
	} else if cfg.Direction == DirectionDown && last.Close < refLow {
		breakout = true
	}

	result := BreakoutResult{Breakout: breakout, Direction: cfg.Direction, Price: 0.0, Evidence: ""}
	if breakout {
		result.Price = last.Close
		if cfg.TradeEvidence {
			result.Evidence = "order"
		}
	}

	return result, nil
}
