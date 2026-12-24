package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// BTCReadinessRange is a UTC millisecond, half-open interval [StartMs, EndMs).
// Bars use OpenTime as their start and CloseTime as the exclusive endpoint.
type BTCReadinessRange struct {
	StartMs int64 `json:"start_ms"`
	EndMs   int64 `json:"end_ms"`
}

// BTCReadinessManifest describes a frozen evaluation protocol and a registered
// TRAIN/DEVELOPMENT dataset. SealedTest is metadata only; this API has no
// argument through which sealed bars can be supplied.
type BTCReadinessManifest struct {
	DatasetID            string            `json:"dataset_id"`
	Source               string            `json:"source"`
	Instrument           string            `json:"instrument"`
	Interval             string            `json:"interval"`
	CutoffMs             int64             `json:"cutoff_ms"`
	Train                BTCReadinessRange `json:"train"`
	Development          BTCReadinessRange `json:"development"`
	SealedTest           BTCReadinessRange `json:"sealed_test_metadata"`
	ForecastHorizonsBars []int64           `json:"forecast_horizons_bars"`
	PurgeBars            int64             `json:"purge_bars"`
	EmbargoBars          int64             `json:"embargo_bars"`
	ExpectedBarsSHA256   string            `json:"expected_train_development_sha256"`
}

// BTCReadinessViolation is stable and suitable for machine-readable reports.
type BTCReadinessViolation struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

// BTCReadinessReport is a structural/data audit, not model readiness or
// authorization to execute orders. Neither of the permission flags is granted.
type BTCReadinessReport struct {
	Ready           bool                    `json:"ready"`
	Violations      []BTCReadinessViolation `json:"violations"`
	TrainBars       int                     `json:"train_bars"`
	DevelopmentBars int                     `json:"development_bars"`
	BarsSHA256      string                  `json:"train_development_sha256,omitempty"`
	ProtocolSHA256  string                  `json:"protocol_sha256,omitempty"`
	ModelReady      bool                    `json:"model_ready"`
	OrderPermission bool                    `json:"order_permission"`
}

func btcReadinessHash(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// BTCReadinessBarsSHA256 hashes a versioned JSON object containing the two
// ordered slices of domain.Bar (all fields, not just OHLCV). Go's JSON encoding
// of this fixed struct supplies deterministic field order. A sealed partition
// digest cannot be computed or verified with this function.
func BTCReadinessBarsSHA256(train, development []domain.Bar) (string, error) {
	return btcReadinessHash(struct {
		Schema      string       `json:"schema"`
		Train       []domain.Bar `json:"train"`
		Development []domain.Bar `json:"development"`
	}{"btc-readiness-bars-v1", train, development})
}

func btcReadinessMillis(interval string) int64 {
	switch interval {
	case "1h":
		return 3_600_000
	case "4h":
		return 14_400_000
	case "1d":
		return 86_400_000
	default:
		return 0
	}
}

func btcReadinessFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// AuditBTCReadiness is deterministic and read-only. The purge at each
// boundary must cover the maximum target horizon; embargo adds an explicit
// additional gap. All units are bars of the declared interval. The expected
// digest is supplied by the registrar, not inferred from untrusted data.
// Ready means the provided TRAIN/DEVELOPMENT evidence satisfies this contract;
// it does not certify future returns, authorize sealed access or grant orders.
func AuditBTCReadiness(m BTCReadinessManifest, train, development []domain.Bar) BTCReadinessReport {
	r := BTCReadinessReport{Violations: []BTCReadinessViolation{}, TrainBars: len(train), DevelopmentBars: len(development)}
	add := func(code, detail string) { r.Violations = append(r.Violations, BTCReadinessViolation{code, detail}) }
	step := btcReadinessMillis(m.Interval)
	if strings.TrimSpace(m.DatasetID) == "" || strings.TrimSpace(m.Source) == "" {
		add("MISSING_IDENTITY", "dataset id and source required")
	}
	if m.Instrument != "BTCUSDT" && m.Instrument != "BTCUSD" {
		add("UNSUPPORTED_INSTRUMENT", m.Instrument)
	}
	if step == 0 {
		add("UNSUPPORTED_INTERVAL", m.Interval)
	}
	if m.CutoffMs <= 0 {
		add("INVALID_CUTOFF", "positive explicit UTC cutoff required")
	}

	checkRange := func(name string, w BTCReadinessRange) bool {
		if w.StartMs < 0 || w.EndMs <= w.StartMs || (step > 0 && (w.StartMs%step != 0 || w.EndMs%step != 0)) {
			add("INVALID_PARTITION", name+": nonempty aligned half-open UTC window required")
			return false
		}
		return true
	}
	trainOK := checkRange("TRAIN", m.Train)
	devOK := checkRange("DEVELOPMENT", m.Development)
	sealedOK := checkRange("SEALED_TEST", m.SealedTest)
	if m.Train.EndMs > m.CutoffMs || m.Development.EndMs > m.CutoffMs {
		add("PARTITION_AFTER_CUTOFF", "TRAIN or DEVELOPMENT ends after cutoff")
	}

	maxHorizon := int64(0)
	seen := map[int64]bool{}
	if len(m.ForecastHorizonsBars) == 0 {
		add("INVALID_HORIZON", "at least one positive horizon required")
	}
	for _, h := range m.ForecastHorizonsBars {
		if h <= 0 || seen[h] {
			add("INVALID_HORIZON", fmt.Sprintf("invalid or duplicate horizon %d", h))
		}
		seen[h] = true
		if h > maxHorizon {
			maxHorizon = h
		}
	}
	gapOK := step > 0 && maxHorizon > 0 && m.PurgeBars >= maxHorizon && m.EmbargoBars >= 0 &&
		m.PurgeBars <= math.MaxInt64/step && m.EmbargoBars <= math.MaxInt64/step-m.PurgeBars
	var minGap int64
	if !gapOK {
		add("INVALID_PURGE_EMBARGO", "purge must cover max horizon; nonnegative embargo and finite gap required")
	} else {
		minGap = (m.PurgeBars + m.EmbargoBars) * step
	}
	checkBoundary := func(name string, left, right BTCReadinessRange, rangesOK bool) {
		if !rangesOK {
			return
		}
		if right.StartMs < left.EndMs {
			add("PARTITION_OVERLAP", name)
			return
		}
		if gapOK && right.StartMs-left.EndMs < minGap {
			add("INSUFFICIENT_PURGE_EMBARGO", name)
		}
	}
	checkBoundary("TRAIN -> DEVELOPMENT", m.Train, m.Development, trainOK && devOK)
	checkBoundary("DEVELOPMENT -> SEALED_TEST", m.Development, m.SealedTest, devOK && sealedOK)

	checkBars := func(name string, w BTCReadinessRange, bars []domain.Bar, rangeOK bool) {
		if len(bars) == 0 {
			add("EMPTY_DATA", name)
			return
		}
		if rangeOK && step > 0 {
			if int64(len(bars)) != (w.EndMs-w.StartMs)/step || bars[0].OpenTime != w.StartMs || bars[len(bars)-1].CloseTime != w.EndMs {
				add("COVERAGE_MISMATCH", name+": expected complete contiguous range")
			}
		}
		for i := range bars {
			b := &bars[i]
			loc := fmt.Sprintf("%s[%d]", name, i)
			if b.Instrument != m.Instrument || b.Interval != m.Interval {
				add("BAR_IDENTITY_MISMATCH", loc)
			}
			if b.OpenTime < 0 || b.CloseTime <= b.OpenTime || (step > 0 && (b.OpenTime%step != 0 || b.CloseTime-b.OpenTime != step)) {
				add("BAR_TIME_INVALID", loc)
			}
			if b.OpenTime < w.StartMs || b.CloseTime > w.EndMs {
				add("BAR_OUTSIDE_PARTITION", loc)
			}
			if b.CloseTime > m.CutoffMs {
				add("BAR_AFTER_CUTOFF", loc)
			}
			if sealedOK && b.CloseTime > m.SealedTest.StartMs {
				add("SEALED_ACCESS", loc)
			}
			if i > 0 {
				prev := &bars[i-1]
				if b.OpenTime <= prev.OpenTime {
					add("DUPLICATE_OR_OUT_OF_ORDER", loc)
				}
				if b.OpenTime != prev.CloseTime {
					add("BAR_CADENCE_MISMATCH", loc)
				}
			}
		}
	}
	checkBars("TRAIN", m.Train, train, trainOK)
	checkBars("DEVELOPMENT", m.Development, development, devOK)

	// Authorize the complete metadata envelope before inspecting any price,
	// volume or encoding the bars. If any record may be out of scope (e.g.
	// sealed or future data), return metadata-only violations without
	// computing a digest of that payload.
	if len(r.Violations) == 0 {
		checkValues := func(name string, bars []domain.Bar) {
			for i := range bars {
				b := &bars[i]
				loc := fmt.Sprintf("%s[%d]", name, i)
				if !btcReadinessFinite(b.Open) || !btcReadinessFinite(b.High) || !btcReadinessFinite(b.Low) || !btcReadinessFinite(b.Close) ||
					b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 ||
					b.High < math.Max(b.Open, b.Close) || b.Low > math.Min(b.Open, b.Close) || b.High < b.Low {
					add("BAR_OHLC_INVALID", loc)
				}
				if !btcReadinessFinite(b.Volume) || !btcReadinessFinite(b.QuoteVolume) || !btcReadinessFinite(b.TakerBuyQuote) ||
					b.Volume < 0 || b.QuoteVolume < 0 || b.TakerBuyQuote < 0 {
					add("BAR_VOLUME_INVALID", loc)
				}
			}
		}
		checkValues("TRAIN", train)
		checkValues("DEVELOPMENT", development)
		// Invalid numeric data stays negative. JSON cannot represent NaN/Inf;
		// never fabricate a digest in that case.
		if dataHash, err := BTCReadinessBarsSHA256(train, development); err != nil {
			add("BAR_HASH_ERROR", "cannot canonically encode supplied bars")
		} else {
			r.BarsSHA256 = dataHash
			want, err := hex.DecodeString(m.ExpectedBarsSHA256)
			if err != nil || len(want) != sha256.Size {
				add("EXPECTED_HASH_INVALID", "registered SHA-256 must be present")
			} else if !strings.EqualFold(m.ExpectedBarsSHA256, dataHash) {
				add("DATA_HASH_MISMATCH", "registered TRAIN/DEVELOPMENT digest differs")
			}
		}
	}
	protocolHash, err := btcReadinessHash(struct {
		Schema   string               `json:"schema"`
		Manifest BTCReadinessManifest `json:"manifest"`
	}{"btc-readiness-protocol-v1", m})
	if err != nil {
		add("PROTOCOL_HASH_ERROR", "cannot canonically encode manifest")
	} else {
		r.ProtocolSHA256 = protocolHash
	}
	r.Ready = len(r.Violations) == 0
	return r
}
