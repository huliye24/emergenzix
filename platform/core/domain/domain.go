package domain

// Side is the position direction. Zero means flat.
type Side int

const (
	Flat  Side = 0
	Long  Side = 1
	Short Side = -1
)

func (s Side) IsFlat() bool { return s == Flat }

func (s Side) Sign() float64 { return float64(s) }

func (s Side) String() string {
	switch s {
	case Long:
		return "long"
	case Short:
		return "short"
	default:
		return "flat"
	}
}

type DecisionKind string

const (
	DecisionEnter  DecisionKind = "enter"
	DecisionAdd    DecisionKind = "add"
	DecisionReduce DecisionKind = "reduce"
	DecisionExit   DecisionKind = "exit"
	DecisionWait   DecisionKind = "wait"
)

type ConsensusPhase string

const (
	PhaseDisagreement  ConsensusPhase = "DISAGREEMENT"
	PhaseSeed          ConsensusPhase = "SEED"
	PhaseEarly         ConsensusPhase = "EARLY"
	PhaseValidation    ConsensusPhase = "VALIDATION"
	PhaseReinforcement ConsensusPhase = "REINFORCEMENT"
	PhaseFragile       ConsensusPhase = "FRAGILE"
	PhaseDivergence    ConsensusPhase = "DIVERGENCE"
	PhaseUnwind        ConsensusPhase = "UNWIND"
)

// Bar is one completed market bar. All times are Unix milliseconds.
type Bar struct {
	Instrument    string
	Interval      string
	OpenTime      int64
	CloseTime     int64
	Open          float64
	High          float64
	Low           float64
	Close         float64
	Volume        float64
	QuoteVolume   float64
	TakerBuyQuote float64
}

// StrategySpec is the registry record for a strategy implementation.
type StrategySpec struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Family  string `json:"family"`
}

// Decision is a strategy's proposed action. It is not an order and has no
// authority until the risk kernel approves it.
type Decision struct {
	Kind       DecisionKind   `json:"kind"`
	Instrument string         `json:"instrument"`
	Side       Side           `json:"side"`
	RiskUSDT   float64        `json:"risk_usdt"`
	Stop       float64        `json:"stop"`
	Phase      ConsensusPhase `json:"phase,omitempty"`
	Reason     string         `json:"reason,omitempty"`
	Confidence float64        `json:"confidence,omitempty"`
	Evidence   []string       `json:"evidence,omitempty"`
}

// Tranche is one independently stopped position unit.
type Tranche struct {
	ID         string  `json:"id"`
	Instrument string  `json:"instrument"`
	Side       Side    `json:"side"`
	Entry      float64 `json:"entry"`
	Stop       float64 `json:"stop"`
	Qty        float64 `json:"qty"`
	RiskUSDT   float64 `json:"risk_usdt"`
	EntryMs    int64   `json:"entry_ms,omitempty"`
	EntryState string  `json:"entry_state,omitempty"`
}

// RiskDecision is the only authority for turning a Decision into an order
// intent. Rejections must have a reason and fail closed.
type RiskDecision struct {
	Approved     bool    `json:"approved"`
	Qty          float64 `json:"qty,omitempty"`
	NotionalUSDT float64 `json:"notional_usdt,omitempty"`
	RiskUSDT     float64 `json:"risk_usdt,omitempty"`
	OpenRiskUSDT float64 `json:"open_risk_usdt"`
	MaxNotional  float64 `json:"max_notional_usdt,omitempty"`
	Halted       bool    `json:"halted,omitempty"`
	Reason       string  `json:"reason,omitempty"`
}

// OrderIntent is an approved, execution-neutral order request. Paper and live
// adapters translate it; strategies never create it directly.
type OrderIntent struct {
	Instrument    string  `json:"instrument"`
	Side          Side    `json:"side"`
	Type          string  `json:"type"`
	Qty           float64 `json:"qty"`
	ReduceOnly    bool    `json:"reduce_only"`
	StopPrice     float64 `json:"stop_price,omitempty"`
	ClientOrderID string  `json:"client_order_id,omitempty"`
	Reason        string  `json:"reason,omitempty"`
}

// Fill is an execution result used by the ledger.
type Fill struct {
	Instrument string  `json:"instrument"`
	Side       Side    `json:"side"`
	Qty        float64 `json:"qty"`
	Price      float64 `json:"price"`
	Fee        float64 `json:"fee"`
	OrderID    string  `json:"order_id,omitempty"`
}
