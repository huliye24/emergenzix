package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// Price kinds

// KILFS01PriceKind represents different price kinds.
type KILFS01PriceKind int

const (
	KILFS01PriceKindUnknown KILFS01PriceKind = iota
	KILFS01PriceKindLast
	KILFS01PriceKindMark
	KILFS01PriceKindIndex
)

// Flow kinds

type KILFS01FlowKind int

const (
	KILFS01FlowKindUnknown KILFS01FlowKind = iota
	KILFS01FlowKindBase
	KILFS01FlowKindQuote
)

// Open interest

type KILFS01OKKind int

const (
	KILFS01OKKindUnknown KILFS01OKKind = iota
	KILFS01OKKindOpenInterest
)

// Counter

type KILFS01CounterKind int

const (
	KILFS01CounterKindUnknown KILFS01CounterKind = iota
	KILFS01CounterKindCumulative
)

// Funding

type KILFS01FundingKind int

const (
	KILFS01FundingKindUnknown KILFS01FundingKind = iota
	KILFS01FundingKindRate
	KILFS01FundingKindCashflow
)

// Liquidation

type KILFS01LiquidationKind int

const (
	KILFS01LiquidationKindUnknown KILFS01LiquidationKind = iota
	KILFS01LiquidationKindMagnitude
)

// Instrument convention

type KILFS01Instrument int

const (
	KILFS01InstrumentUnknown KILFS01Instrument = iota
	KILFS01InstrumentLinear
	KILFS01InstrumentInverse
)

// Aggregation

type KILFS01Aggregation int

const (
	KILFS01AggregationUnknown KILFS01Aggregation = iota
	KILFS01AggregationTick
	KILFS01AggregationMinute
	KILFS01AggregationHour
	KILFS01AggregationDay
)

// FeatureDescriptor is immutable representation of a crypto perpetual register.
type KILFS01FeatureDescriptor struct {
	Name            string
	PriceKind       KILFS01PriceKind
	FlowKind        KILFS01FlowKind
	OKKind          KILFS01OKKind
	CounterKind     KILFS01CounterKind
	FundingKind     KILFS01FundingKind
	LiquidationKind KILFS01LiquidationKind
	Instrument      KILFS01Instrument
	Aggregation     KILFS01Aggregation
	TimeRule        string
	Source          string
	Version         string
}

// NewKILFS01FeatureDescriptor constructs descriptor.
func NewKILFS01FeatureDescriptor(
	name string,
	priceKind KILFS01PriceKind,
	flowKind KILFS01FlowKind,
	okKind KILFS01OKKind,
	counterKind KILFS01CounterKind,
	fundingKind KILFS01FundingKind,
	liquidationKind KILFS01LiquidationKind,
	instrument KILFS01Instrument,
	aggregation KILFS01Aggregation,
	timeRule string,
	source string,
	version string,
) (KILFS01FeatureDescriptor, error) {
	if name == "" || source == "" || version == "" || timeRule == "" {
		return KILFS01FeatureDescriptor{}, errors.New("missing required field")
	}
	if priceKind == KILFS01PriceKindUnknown || flowKind == KILFS01FlowKindUnknown || okKind == KILFS01OKKindUnknown || counterKind == KILFS01CounterKindUnknown || fundingKind == KILFS01FundingKindUnknown || liquidationKind == KILFS01LiquidationKindUnknown || instrument == KILFS01InstrumentUnknown || aggregation == KILFS01AggregationUnknown {
		return KILFS01FeatureDescriptor{}, errors.New("unknown enum value")
	}

	fd := KILFS01FeatureDescriptor{
		Name:            name,
		PriceKind:       priceKind,
		FlowKind:        flowKind,
		OKKind:          okKind,
		CounterKind:     counterKind,
		FundingKind:     fundingKind,
		LiquidationKind: liquidationKind,
		Instrument:      instrument,
		Aggregation:     aggregation,
		TimeRule:        timeRule,
		Source:          source,
		Version:         version,
	}
	return fd, nil
}

// ID returns deterministic hash.
func (fd KILFS01FeatureDescriptor) ID() string {
	data := fmt.Sprintf("%s|%d|%d|%d|%d|%d|%d|%d|%d|%s|%s|%s",
		fd.Name,
		fd.PriceKind, fd.FlowKind, fd.OKKind, fd.CounterKind,
		fd.FundingKind, fd.LiquidationKind, fd.Instrument, fd.Aggregation,
		fd.TimeRule, fd.Source, fd.Version)
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}
