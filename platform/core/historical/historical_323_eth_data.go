package historical

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Consensus323DataStatus is the availability classification of one public
// market-data feature. Missing evidence is never silently converted to zero or
// to another symbol/timeframe.
type Consensus323DataStatus string

const (
	Consensus323DataAvailable Consensus323DataStatus = "available"
	Consensus323DataMissing   Consensus323DataStatus = "missing"
	Consensus323DataStale     Consensus323DataStatus = "stale"
	Consensus323DataPartial   Consensus323DataStatus = "partial"
	Consensus323DataUnknown   Consensus323DataStatus = "unknown"
)

// Consensus323DataFeature is an allowlisted public feature name. Account,
// order, credential and private-account fields are intentionally absent.
type Consensus323DataFeature string

const (
	Consensus323DataOHLCV        Consensus323DataFeature = "ohlcv"
	Consensus323DataVolume       Consensus323DataFeature = "volume"
	Consensus323DataFunding      Consensus323DataFeature = "funding"
	Consensus323DataOpenInterest Consensus323DataFeature = "open_interest"
	Consensus323DataTakerFlow    Consensus323DataFeature = "taker_flow"
	Consensus323DataOrderBook    Consensus323DataFeature = "orderbook"
	Consensus323DataTopTrader    Consensus323DataFeature = "top_trader"
	Consensus323DataBasis        Consensus323DataFeature = "basis"
)

var consensus323DataTimeframes = map[string]time.Duration{
	"15m": 15 * time.Minute,
	"1h":  time.Hour,
	"4h":  4 * time.Hour,
	"1d":  24 * time.Hour,
}

var consensus323DataFeatures = map[Consensus323DataFeature]bool{
	Consensus323DataOHLCV: true, Consensus323DataVolume: true,
	Consensus323DataFunding: true, Consensus323DataOpenInterest: true,
	Consensus323DataTakerFlow: true, Consensus323DataOrderBook: true,
	Consensus323DataTopTrader: true, Consensus323DataBasis: true,
}

// Consensus323DataRequirement is one feature that a strategy/research job
// requires. Required=false requirements are still audited but do not make the
// report incomplete.
type Consensus323DataRequirement struct {
	Symbol    string
	Timeframe string
	Feature   Consensus323DataFeature
	Required  bool
}

// Consensus323DataSample is a caller-supplied, point-in-time availability
// sample. LastClosedAt is the close time of the latest fully closed value and
// must not be after AsOf. No market/network/account fetch occurs here.
type Consensus323DataSample struct {
	Symbol       string
	Timeframe    string
	Feature      Consensus323DataFeature
	Status       Consensus323DataStatus
	Source       string
	LastClosedAt time.Time
}

// Consensus323DataRow is the deterministic audit result for one requirement.
type Consensus323DataRow struct {
	Symbol    string
	Timeframe string
	Feature   Consensus323DataFeature
	Required  bool
	Status    Consensus323DataStatus
	Reason    string
}

// Consensus323DataReport is a read-only capability report. Complete is true
// only when every required row is available and no validation/conflict reason
// was raised.
type Consensus323DataReport struct {
	AsOf     time.Time
	MaxAge   time.Duration
	Rows     []Consensus323DataRow
	Counts   map[Consensus323DataStatus]int
	Complete bool
	Reasons  []string
}

// Consensus323DataDefaultETHShortRequirements lists the ETH short-horizon
// research inputs. Existing KHS holdings are expected to expose gaps; the audit
// reports those gaps rather than substituting BTC or a higher timeframe.
func Consensus323DataDefaultETHShortRequirements() []Consensus323DataRequirement {
	features := func(symbol, tf string, req bool, fs ...Consensus323DataFeature) []Consensus323DataRequirement {
		out := make([]Consensus323DataRequirement, 0, len(fs))
		for _, f := range fs {
			out = append(out, Consensus323DataRequirement{Symbol: symbol, Timeframe: tf, Feature: f, Required: req})
		}
		return out
	}
	out := []Consensus323DataRequirement{}
	out = append(out, features("ETHUSDT", "15m", true,
		Consensus323DataOHLCV, Consensus323DataVolume, Consensus323DataFunding,
		Consensus323DataOpenInterest, Consensus323DataTakerFlow, Consensus323DataOrderBook)...)
	out = append(out, features("ETHUSDT", "1h", true,
		Consensus323DataOHLCV, Consensus323DataVolume, Consensus323DataFunding,
		Consensus323DataOpenInterest, Consensus323DataTakerFlow, Consensus323DataOrderBook,
		Consensus323DataTopTrader, Consensus323DataBasis)...)
	out = append(out, features("ETHUSDT", "4h", true,
		Consensus323DataOHLCV, Consensus323DataVolume, Consensus323DataFunding,
		Consensus323DataOpenInterest)...)
	return out
}

// Consensus323DataDefaultBTCLongRequirements lists the BTC long-horizon inputs.
// It intentionally stays separate from ETH short-horizon requirements.
func Consensus323DataDefaultBTCLongRequirements() []Consensus323DataRequirement {
	features := func(tf string, fs ...Consensus323DataFeature) []Consensus323DataRequirement {
		out := make([]Consensus323DataRequirement, 0, len(fs))
		for _, f := range fs {
			out = append(out, Consensus323DataRequirement{Symbol: "BTCUSDT", Timeframe: tf, Feature: f, Required: true})
		}
		return out
	}
	return append(append(features("4h", Consensus323DataOHLCV, Consensus323DataVolume, Consensus323DataFunding, Consensus323DataOpenInterest),
		features("1d", Consensus323DataOHLCV, Consensus323DataVolume, Consensus323DataFunding, Consensus323DataOpenInterest)...),
		features("4h", Consensus323DataTakerFlow, Consensus323DataOrderBook, Consensus323DataTopTrader, Consensus323DataBasis)...)
}

// Consensus323DataAudit validates caller-supplied feature availability against
// requirements without fetching data. Duplicate/conflicting samples become
// UNKNOWN; unsupported symbols/timeframes/features are rejected explicitly.
func Consensus323DataAudit(requirements []Consensus323DataRequirement, samples []Consensus323DataSample, asOf time.Time, maxAge time.Duration) Consensus323DataReport {
	report := Consensus323DataReport{
		AsOf: asOf.UTC(), MaxAge: maxAge,
		Counts: map[Consensus323DataStatus]int{},
	}
	reasons := []string{}
	if asOf.IsZero() {
		reasons = append(reasons, "as_of is zero")
	}
	if maxAge <= 0 {
		reasons = append(reasons, "max_age must be positive")
	}
	if len(requirements) == 0 {
		reasons = append(reasons, "empty requirements")
	}

	type sampleGroup struct {
		first Consensus323DataSample
		seen  int
		bad   bool
	}
	groups := map[string]*sampleGroup{}
	index := func(symbol, tf string, feature Consensus323DataFeature) string {
		return symbol + "\x00" + tf + "\x00" + string(feature)
	}
	for i, s := range samples {
		symbol := strings.ToUpper(strings.TrimSpace(s.Symbol))
		tf := strings.ToLower(strings.TrimSpace(s.Timeframe))
		if !validConsensus323Symbol(symbol) || consensus323DataTimeframes[tf] == 0 {
			reasons = append(reasons, fmt.Sprintf("sample %d: unsupported symbol/timeframe %q/%q", i, s.Symbol, s.Timeframe))
			continue
		}
		if !consensus323DataFeatures[s.Feature] {
			reasons = append(reasons, fmt.Sprintf("sample %d: unsupported feature %q", i, s.Feature))
			continue
		}
		if strings.TrimSpace(s.Source) == "" {
			reasons = append(reasons, fmt.Sprintf("sample %d: empty source", i))
		}
		key := index(symbol, tf, s.Feature)
		g := groups[key]
		if g == nil {
			groups[key] = &sampleGroup{first: s, seen: 1}
			continue
		}
		g.seen++
		if g.first.Status != s.Status || g.first.Source != s.Source || !g.first.LastClosedAt.Equal(s.LastClosedAt) {
			g.bad = true
		}
	}

	rows := make([]Consensus323DataRow, 0, len(requirements))
	seenReq := map[string]bool{}
	for _, r := range requirements {
		symbol := strings.ToUpper(strings.TrimSpace(r.Symbol))
		tf := strings.ToLower(strings.TrimSpace(r.Timeframe))
		reqKey := index(symbol, tf, r.Feature)
		if seenReq[reqKey] {
			reasons = append(reasons, fmt.Sprintf("duplicate requirement %s/%s/%s", symbol, tf, r.Feature))
			continue
		}
		seenReq[reqKey] = true
		row := Consensus323DataRow{Symbol: symbol, Timeframe: tf, Feature: r.Feature, Required: r.Required, Status: Consensus323DataUnknown}
		if !validConsensus323Symbol(symbol) || consensus323DataTimeframes[tf] == 0 {
			row.Reason = "unsupported symbol/timeframe"
			reasons = append(reasons, fmt.Sprintf("requirement %s/%s: unsupported symbol/timeframe", symbol, tf))
			rows = append(rows, row)
			continue
		}
		if !consensus323DataFeatures[r.Feature] {
			row.Reason = "unsupported feature"
			reasons = append(reasons, fmt.Sprintf("requirement %s/%s: unsupported feature %q", symbol, tf, r.Feature))
			rows = append(rows, row)
			continue
		}
		g := groups[reqKey]
		if g == nil {
			row.Status = Consensus323DataMissing
			row.Reason = "no sample"
			rows = append(rows, row)
			continue
		}
		if g.bad || g.seen > 1 {
			row.Status = Consensus323DataUnknown
			row.Reason = "duplicate/conflicting samples"
			rows = append(rows, row)
			continue
		}
		s := g.first
		if s.Feature != r.Feature || !strings.EqualFold(strings.TrimSpace(s.Symbol), symbol) || strings.ToLower(strings.TrimSpace(s.Timeframe)) != tf {
			row.Status = Consensus323DataUnknown
			row.Reason = "sample identity mismatch"
			rows = append(rows, row)
			continue
		}
		switch s.Status {
		case Consensus323DataMissing:
			row.Status, row.Reason = Consensus323DataMissing, "reported missing"
		case Consensus323DataPartial:
			row.Status, row.Reason = Consensus323DataPartial, "reported partial"
		case Consensus323DataStale:
			row.Status, row.Reason = Consensus323DataStale, "reported stale"
		case Consensus323DataUnknown, "":
			row.Status, row.Reason = Consensus323DataUnknown, "reported unknown"
		case Consensus323DataAvailable:
			if strings.TrimSpace(s.Source) == "" {
				row.Status, row.Reason = Consensus323DataUnknown, "missing source"
				break
			}
			if s.LastClosedAt.IsZero() {
				row.Status, row.Reason = Consensus323DataUnknown, "missing last_closed_at"
				break
			}
			if !asOf.IsZero() && s.LastClosedAt.After(asOf.UTC()) {
				row.Status, row.Reason = Consensus323DataUnknown, "future last_closed_at"
				break
			}
			if maxAge > 0 && !asOf.IsZero() && asOf.UTC().Sub(s.LastClosedAt.UTC()) > maxAge {
				row.Status, row.Reason = Consensus323DataStale, "older than max_age"
				break
			}
			row.Status = Consensus323DataAvailable
		default:
			row.Status, row.Reason = Consensus323DataUnknown, "unsupported sample status"
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Symbol != rows[j].Symbol {
			return rows[i].Symbol < rows[j].Symbol
		}
		if rows[i].Timeframe != rows[j].Timeframe {
			return rows[i].Timeframe < rows[j].Timeframe
		}
		return rows[i].Feature < rows[j].Feature
	})
	for _, row := range rows {
		report.Counts[row.Status]++
		if !row.Required {
			continue
		}
		if row.Status != Consensus323DataAvailable {
			report.Complete = false
		}
	}
	report.Complete = len(reasons) == 0
	for _, row := range rows {
		if row.Required && row.Status != Consensus323DataAvailable {
			report.Complete = false
		}
	}
	report.Reasons = consensus323UniqueSorted(reasons)
	report.Rows = rows
	return report
}

func validConsensus323Symbol(s string) bool {
	return s == "BTCUSDT" || s == "ETHUSDT"
}

func consensus323UniqueSorted(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
