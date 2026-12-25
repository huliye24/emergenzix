package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// StageKTB is the independent KTB verification receipt stage for a vertical
// slice. It is intentionally added here rather than changing the existing T94
// stage-gate enum or promotion APIs.
const StageKTB Stage = "ktb"

// VerticalSource distinguishes a synthetic fixture from an externally supplied
// bundle. An empty source is treated as a fixture; neither source grants
// runtime readiness or promotion authority.
type VerticalSource string

const (
	VerticalSourceFixture  VerticalSource = "fixture"
	VerticalSourceExternal VerticalSource = "external"
)

// VerticalResult is the fail-closed result of structural validation.
type VerticalResult string

const (
	ResultFixtureOnly             VerticalResult = "FIXTURE_ONLY"
	ResultCoherentForManualReview VerticalResult = "COHERENT_FOR_MANUAL_REVIEW"
	ResultHold                    VerticalResult = "HOLD"
)

// VerticalReceipt is one immutable receipt in the frozen vertical-slice chain.
//
// Temporal convention:
//   - DataCutoff is the historical dataset cutoff (KHS view of time), distinct
//     from the later Paper observation window;
//   - ObservationStart/End describe the later Paper/KTB observation window;
//   - ObservedAt is the clock time at which the receipt was produced and must
//     not be in the future or older than VerticalReceiptMaxAge at validation.
//
// Digest is the SHA-256 hex digest of PayloadBytes. PrevDigest binds the
// predecessor receipt in stage order. For KTB, ChainDigest must equal the
// deterministic digest of all earlier receipts in the evaluated chain.
type VerticalReceipt struct {
	ReceiptID string `json:"receipt_id"`

	CandidateID string `json:"candidate_id"`
	Version     int    `json:"version"`

	Stage      Stage  `json:"stage"`
	Instrument string `json:"instrument"`

	FrozenDataID    string `json:"frozen_data_id"`
	ProtocolID      string `json:"protocol_id"`
	CostRiskVersion string `json:"cost_risk_version"`

	DataCutoff       time.Time `json:"data_cutoff"`
	ObservationStart time.Time `json:"observation_start"`
	ObservationEnd   time.Time `json:"observation_end"`
	ObservedAt       time.Time `json:"observed_at"`

	PayloadBytes []byte `json:"payload_bytes"`
	Digest       string `json:"digest"`
	PrevDigest   string `json:"prev_digest"`
	ChainDigest  string `json:"chain_digest"`

	Source     VerticalSource `json:"source"`
	Negative   bool           `json:"negative"`
	Revoked    bool           `json:"revoked"`
	Suspicious bool           `json:"suspicious"`
}

// VerticalValidation is a deterministic, read-only report. RuntimeReady,
// PermissionsGranted and OwnerApproval are always false: structural receipt
// coherence is never runtime proof, authentication, profitability or authority.
type VerticalValidation struct {
	Result             VerticalResult `json:"result"`
	Reasons            []string       `json:"reasons,omitempty"`
	EvidenceHash       string         `json:"evidence_hash"`
	ReceiptCount       int            `json:"receipt_count"`
	Source             VerticalSource `json:"source"`
	RuntimeReady       bool           `json:"runtime_ready"`
	PermissionsGranted bool           `json:"permissions_granted"`
	OwnerApproval      bool           `json:"owner_approval"`
}

const (
	verticalHashLen        = 64
	verticalMaxAge         = 30 * 24 * time.Hour
	verticalRecordPrefix   = "ksl.vertical.receipt.v1"
	verticalChainSeparator = "\n"
)

var verticalStageOrder = map[Stage]int{
	StageCandidate:  0,
	StageGame:       1,
	StageHistorical: 2,
	StagePaper:      3,
	StageKTB:        4,
}

// ValidateBundle validates the required vertical chain using the current UTC
// clock. Fixed-clock callers should use ValidateBundleAt.
func ValidateBundle(receipts []VerticalReceipt) VerticalValidation {
	return ValidateBundleAt(receipts, time.Now().UTC())
}

// ValidateBundleAt validates a bundle against a caller-supplied fixed clock.
// It never mutates the supplied slice or payload bytes.
func ValidateBundleAt(receipts []VerticalReceipt, now time.Time) VerticalValidation {
	report := VerticalValidation{
		Result:             ResultHold,
		ReceiptCount:       len(receipts),
		RuntimeReady:       false,
		PermissionsGranted: false,
		OwnerApproval:      false,
	}
	now = now.UTC()
	if len(receipts) == 0 {
		report.Reasons = []string{"empty evidence bundle"}
		report.EvidenceHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
		return report
	}

	// Copy and sort only the local slice; caller input must not be mutated.
	ordered := append([]VerticalReceipt(nil), receipts...)
	sort.SliceStable(ordered, func(i, j int) bool {
		ri, rj := verticalRank(ordered[i].Stage), verticalRank(ordered[j].Stage)
		if ri != rj {
			return ri < rj
		}
		return ordered[i].ReceiptID < ordered[j].ReceiptID
	})
	h, _ := HashBundle(ordered)
	report.EvidenceHash = h

	reasons := make([]string, 0, 16)
	seenStages := make(map[Stage]int)
	seenIDs := make(map[string]int)
	var source VerticalSource
	var sourceSet bool
	var candidateID string
	var version int
	var instrument, frozenDataID, protocolID, costRiskVersion string
	var dataCutoff, obsStart, obsEnd time.Time
	var previousObservedAt time.Time
	var observedHierarchy bool

	for idx, r := range ordered {
		stageName := string(r.Stage)
		if r.Stage == "" {
			stageName = "empty"
		}
		seenStages[r.Stage]++
		if _, ok := verticalStageOrder[r.Stage]; !ok {
			reasons = append(reasons, fmt.Sprintf("unsupported stage %q", stageName))
			continue
		}
		if r.Stage != StageCandidate && r.Stage != StageGame && r.Stage != StageHistorical && r.Stage != StagePaper && r.Stage != StageKTB {
			reasons = append(reasons, fmt.Sprintf("unsupported stage %q", stageName))
			continue
		}
		if strings.TrimSpace(r.ReceiptID) == "" {
			reasons = append(reasons, fmt.Sprintf("%s: empty receipt_id", stageName))
		} else if seenIDs[r.ReceiptID] > 0 {
			reasons = append(reasons, fmt.Sprintf("%s: duplicate receipt_id %q", stageName, r.ReceiptID))
		}
		seenIDs[r.ReceiptID]++

		if strings.TrimSpace(r.CandidateID) == "" {
			reasons = append(reasons, fmt.Sprintf("%s: empty candidate_id", stageName))
		}
		if r.Version <= 0 {
			reasons = append(reasons, fmt.Sprintf("%s: invalid version %d", stageName, r.Version))
		}
		if !isBTCInstrument(r.Instrument) {
			reasons = append(reasons, fmt.Sprintf("%s: instrument %q is not BTC", stageName, r.Instrument))
		}
		if strings.TrimSpace(r.FrozenDataID) == "" {
			reasons = append(reasons, fmt.Sprintf("%s: empty frozen_data_id", stageName))
		}
		if strings.TrimSpace(r.ProtocolID) == "" {
			reasons = append(reasons, fmt.Sprintf("%s: empty protocol_id", stageName))
		}
		if !validVerticalHash(r.CostRiskVersion) {
			reasons = append(reasons, fmt.Sprintf("%s: cost_risk_version must be SHA-256 hex", stageName))
		}
		if len(r.PayloadBytes) == 0 {
			reasons = append(reasons, fmt.Sprintf("%s: empty payload_bytes", stageName))
		}
		if !validVerticalHash(r.Digest) {
			reasons = append(reasons, fmt.Sprintf("%s: digest must be SHA-256 hex", stageName))
		} else if got := sha256Hex(r.PayloadBytes); got != r.Digest {
			reasons = append(reasons, fmt.Sprintf("%s: digest does not match payload", stageName))
		}
		if r.Negative {
			reasons = append(reasons, fmt.Sprintf("%s: negative result", stageName))
		}
		if r.Revoked {
			reasons = append(reasons, fmt.Sprintf("%s: revoked receipt", stageName))
		}
		if r.Suspicious {
			reasons = append(reasons, fmt.Sprintf("%s: suspicious receipt", stageName))
		}

		if r.Source != "" && r.Source != VerticalSourceFixture && r.Source != VerticalSourceExternal {
			reasons = append(reasons, fmt.Sprintf("%s: unsupported source %q", stageName, r.Source))
		} else {
			src := r.Source
			if src == "" {
				src = VerticalSourceFixture
			}
			if !sourceSet {
				source, sourceSet = src, true
			} else if source != src {
				reasons = append(reasons, fmt.Sprintf("%s: mixed evidence sources", stageName))
			}
		}

		if idx == 0 {
			candidateID = r.CandidateID
			version = r.Version
			instrument = r.Instrument
			frozenDataID = r.FrozenDataID
			protocolID = r.ProtocolID
			costRiskVersion = r.CostRiskVersion
			dataCutoff = r.DataCutoff
		} else {
			if r.CandidateID != candidateID {
				reasons = append(reasons, fmt.Sprintf("%s: mixed candidate_id %q", stageName, r.CandidateID))
			}
			if r.Version != version {
				reasons = append(reasons, fmt.Sprintf("%s: mixed version %d", stageName, r.Version))
			}
			if r.Instrument != instrument {
				reasons = append(reasons, fmt.Sprintf("%s: mixed instrument %q", stageName, r.Instrument))
			}
			if r.FrozenDataID != frozenDataID {
				reasons = append(reasons, fmt.Sprintf("%s: mixed frozen_data_id", stageName))
			}
			if r.ProtocolID != protocolID {
				reasons = append(reasons, fmt.Sprintf("%s: mixed protocol_id", stageName))
			}
			if r.CostRiskVersion != costRiskVersion {
				reasons = append(reasons, fmt.Sprintf("%s: mixed cost_risk_version", stageName))
			}
			if !r.DataCutoff.Equal(dataCutoff) {
				reasons = append(reasons, fmt.Sprintf("%s: mixed data_cutoff", stageName))
			}
		}

		if r.DataCutoff.IsZero() {
			reasons = append(reasons, fmt.Sprintf("%s: missing data_cutoff", stageName))
		} else if r.DataCutoff.After(now) {
			reasons = append(reasons, fmt.Sprintf("%s: future data_cutoff", stageName))
		}
		if r.ObservedAt.IsZero() {
			reasons = append(reasons, fmt.Sprintf("%s: missing observed_at", stageName))
		} else {
			if r.ObservedAt.After(now) {
				reasons = append(reasons, fmt.Sprintf("%s: future observed_at", stageName))
			}
			if now.Sub(r.ObservedAt) > verticalMaxAge {
				reasons = append(reasons, fmt.Sprintf("%s: stale observed_at", stageName))
			}
			if !r.DataCutoff.IsZero() && r.ObservedAt.Before(r.DataCutoff) {
				reasons = append(reasons, fmt.Sprintf("%s: observed_at before data_cutoff", stageName))
			}
			if observedHierarchy && r.ObservedAt.Before(previousObservedAt) {
				reasons = append(reasons, fmt.Sprintf("%s: observed_at out of chronology", stageName))
			}
			previousObservedAt = r.ObservedAt
			observedHierarchy = true
		}

		if r.Stage == StagePaper || r.Stage == StageKTB {
			if r.ObservationStart.IsZero() || r.ObservationEnd.IsZero() {
				reasons = append(reasons, fmt.Sprintf("%s: missing observation window", stageName))
			} else {
				if !r.ObservationStart.Before(r.ObservationEnd) {
					reasons = append(reasons, fmt.Sprintf("%s: observation_start must be before observation_end", stageName))
				}
				if r.ObservationEnd.After(now) {
					reasons = append(reasons, fmt.Sprintf("%s: future observation_end", stageName))
				}
				if !r.DataCutoff.IsZero() && !r.ObservationStart.After(r.DataCutoff) {
					reasons = append(reasons, fmt.Sprintf("%s: observation window must be later than data_cutoff", stageName))
				}
				if !r.ObservedAt.IsZero() && r.ObservedAt.Before(r.ObservationEnd) {
					reasons = append(reasons, fmt.Sprintf("%s: observed_at before observation_end", stageName))
				}
				if obsStart.IsZero() {
					obsStart, obsEnd = r.ObservationStart, r.ObservationEnd
				} else if !r.ObservationStart.Equal(obsStart) || !r.ObservationEnd.Equal(obsEnd) {
					reasons = append(reasons, fmt.Sprintf("%s: mixed observation window", stageName))
				}
			}
		}

	}

	required := []Stage{StageGame, StageHistorical, StagePaper, StageKTB}
	for _, stage := range required {
		n := seenStages[stage]
		if n == 0 {
			reasons = append(reasons, fmt.Sprintf("missing required stage %s", string(stage)))
		} else if n > 1 {
			reasons = append(reasons, fmt.Sprintf("duplicate stage %s", string(stage)))
		}
	}
	if seenStages[StageCandidate] > 1 {
		reasons = append(reasons, "duplicate stage candidate")
	}
	// Build the required chain by stage, independent of input order.
	byStage := make(map[Stage]VerticalReceipt, len(ordered))
	for _, r := range ordered {
		if _, exists := byStage[r.Stage]; exists {
			continue
		}
		byStage[r.Stage] = r
	}
	candidate, hasCandidate := byStage[StageCandidate]
	game, hasGame := byStage[StageGame]
	historical, hasHistorical := byStage[StageHistorical]
	paper, hasPaper := byStage[StagePaper]
	ktb, hasKTB := byStage[StageKTB]
	if hasCandidate && hasGame {
		if candidate.PrevDigest != "" {
			reasons = append(reasons, "candidate: prev_digest must be empty")
		}
		if game.PrevDigest != candidate.Digest {
			reasons = append(reasons, "game: prev_digest does not match candidate digest")
		}
	}
	if hasGame && hasHistorical && historical.PrevDigest != game.Digest {
		reasons = append(reasons, "historical: prev_digest does not match game digest")
	}
	if hasHistorical && hasPaper && paper.PrevDigest != historical.Digest {
		reasons = append(reasons, "paper: prev_digest does not match historical digest")
	}
	if hasPaper && hasKTB && ktb.PrevDigest != paper.Digest {
		reasons = append(reasons, "ktb: prev_digest does not match paper digest")
	}
	if !hasCandidate && hasGame && game.PrevDigest != "" {
		reasons = append(reasons, "game: prev_digest must be empty without candidate receipt")
	}
	if hasKTB && hasPaper {
		chain := verticalChainDigest(ordered)
		if ktb.ChainDigest == "" {
			reasons = append(reasons, "ktb: missing chain_digest")
		} else if ktb.ChainDigest != chain {
			reasons = append(reasons, "ktb: chain_digest does not match evaluated chain")
		}
	}
	for _, r := range ordered {
		if r.Stage == StageKTB && r.ChainDigest == "" {
			// Reported above when chain exists; still retain for incomplete chains.
			reasons = append(reasons, "ktb: missing chain_digest")
		}
	}

	reasons = uniqueSorted(reasons)
	report.Reasons = reasons
	if len(reasons) > 0 {
		report.Result = ResultHold
		return report
	}
	if !sourceSet {
		source = VerticalSourceFixture
	}
	report.Source = source
	if source == VerticalSourceExternal {
		report.Result = ResultCoherentForManualReview
	} else {
		report.Result = ResultFixtureOnly
	}
	return report
}

// HashBundle returns a deterministic SHA-256 hash independent of receipt input
// ordering. It does not mutate the caller's slice or payload bytes.
func HashBundle(receipts []VerticalReceipt) (string, error) {
	ordered := append([]VerticalReceipt(nil), receipts...)
	sort.SliceStable(ordered, func(i, j int) bool {
		ri, rj := verticalRank(ordered[i].Stage), verticalRank(ordered[j].Stage)
		if ri != rj {
			return ri < rj
		}
		if ordered[i].ReceiptID != ordered[j].ReceiptID {
			return ordered[i].ReceiptID < ordered[j].ReceiptID
		}
		return ordered[i].Digest < ordered[j].Digest
	})
	payload, err := json.Marshal(verticalHashRecords(ordered))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}

type verticalHashRecord struct {
	ReceiptID        string         `json:"receipt_id"`
	CandidateID      string         `json:"candidate_id"`
	Version          int            `json:"version"`
	Stage            Stage          `json:"stage"`
	Instrument       string         `json:"instrument"`
	FrozenDataID     string         `json:"frozen_data_id"`
	ProtocolID       string         `json:"protocol_id"`
	CostRiskVersion  string         `json:"cost_risk_version"`
	DataCutoff       time.Time      `json:"data_cutoff"`
	ObservationStart time.Time      `json:"observation_start"`
	ObservationEnd   time.Time      `json:"observation_end"`
	ObservedAt       time.Time      `json:"observed_at"`
	PayloadBytes     []byte         `json:"payload_bytes"`
	Digest           string         `json:"digest"`
	PrevDigest       string         `json:"prev_digest"`
	ChainDigest      string         `json:"chain_digest"`
	Source           VerticalSource `json:"source"`
	Negative         bool           `json:"negative"`
	Revoked          bool           `json:"revoked"`
	Suspicious       bool           `json:"suspicious"`
}

func verticalHashRecords(receipts []VerticalReceipt) []verticalHashRecord {
	out := make([]verticalHashRecord, 0, len(receipts))
	for _, r := range receipts {
		out = append(out, verticalHashRecord{
			ReceiptID: r.ReceiptID, CandidateID: r.CandidateID, Version: r.Version,
			Stage: r.Stage, Instrument: r.Instrument, FrozenDataID: r.FrozenDataID,
			ProtocolID: r.ProtocolID, CostRiskVersion: r.CostRiskVersion,
			DataCutoff: r.DataCutoff.UTC(), ObservationStart: r.ObservationStart.UTC(),
			ObservationEnd: r.ObservationEnd.UTC(), ObservedAt: r.ObservedAt.UTC(),
			PayloadBytes: append([]byte(nil), r.PayloadBytes...), Digest: r.Digest,
			PrevDigest: r.PrevDigest, ChainDigest: r.ChainDigest, Source: r.Source,
			Negative: r.Negative, Revoked: r.Revoked, Suspicious: r.Suspicious,
		})
	}
	return out
}

func verticalRank(stage Stage) int {
	if rank, ok := verticalStageOrder[stage]; ok {
		return rank
	}
	return 1000
}

type verticalChainRecord struct {
	Stage            Stage            `json:"stage"`
	ReceiptID        string           `json:"receipt_id"`
	CandidateID      string           `json:"candidate_id"`
	Version          int              `json:"version"`
	Instrument       string           `json:"instrument"`
	FrozenDataID     string           `json:"frozen_data_id"`
	ProtocolID       string           `json:"protocol_id"`
	CostRiskVersion  string           `json:"cost_risk_version"`
	DataCutoff       time.Time        `json:"data_cutoff"`
	ObservationStart time.Time        `json:"observation_start"`
	ObservationEnd   time.Time        `json:"observation_end"`
	ObservedAt       time.Time        `json:"observed_at"`
	Digest           string           `json:"digest"`
	PrevDigest       string           `json:"prev_digest"`
	Source           VerticalSource   `json:"source"`
	Negative         bool             `json:"negative"`
	Revoked          bool             `json:"revoked"`
	Suspicious       bool             `json:"suspicious"`
}

func verticalChainDigest(receipts []VerticalReceipt) string {
	ordered := append([]VerticalReceipt(nil), receipts...)
	sort.SliceStable(ordered, func(i, j int) bool {
		ri, rj := verticalRank(ordered[i].Stage), verticalRank(ordered[j].Stage)
		if ri != rj {
			return ri < rj
		}
		if ordered[i].ReceiptID != ordered[j].ReceiptID {
			return ordered[i].ReceiptID < ordered[j].ReceiptID
		}
		return ordered[i].Digest < ordered[j].Digest
	})
	records := make([]verticalChainRecord, 0, len(ordered))
	for _, r := range ordered {
		if r.Stage == StageKTB {
			continue
		}
		records = append(records, verticalChainRecord{
			Stage: r.Stage, ReceiptID: r.ReceiptID, CandidateID: r.CandidateID,
			Version: r.Version, Instrument: r.Instrument, FrozenDataID: r.FrozenDataID,
			ProtocolID: r.ProtocolID, CostRiskVersion: r.CostRiskVersion,
			DataCutoff: r.DataCutoff.UTC(), ObservationStart: r.ObservationStart.UTC(),
			ObservationEnd: r.ObservationEnd.UTC(), ObservedAt: r.ObservedAt.UTC(),
			Digest: r.Digest, PrevDigest: r.PrevDigest, Source: r.Source,
			Negative: r.Negative, Revoked: r.Revoked, Suspicious: r.Suspicious,
		})
	}
	payload, err := json.Marshal(records)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func validVerticalHash(s string) bool {
	if len(s) != verticalHashLen {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func isBTCInstrument(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(s))
	return s == "BTC" || s == "BTCUSDT"
}

func uniqueSorted(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
