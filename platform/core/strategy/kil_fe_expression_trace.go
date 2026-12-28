package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
)

const (
	KILFE11StatusOK      = "OK"
	KILFE11StatusUnknown = "UNKNOWN"
)

type KILFE11Node struct {
	ID             string
	Order          int
	ExpressionHash string
	Opcode         string
	Inputs         []string
	InputTypes     []string
	InputUnits     []string
	OutputType     string
	OutputUnit     string
	OutputValue    float64
	MissingReason  string
	EventTime      int64
	AvailableTime  int64
}

type KILFE11Record struct {
	Order          int
	NodeID         string
	ExpressionHash string
	Opcode         string
	Inputs         []string
	OutputType     string
	OutputUnit     string
	OutputValue    float64
	Missing        bool
	MissingReason  string
	EventTime      int64
	AvailableTime  int64
}

type KILFE11Trace struct {
	Status      string
	Records     []KILFE11Record
	Fingerprint string
}

// KILFE11BuildTrace validates caller-supplied evaluation receipts and emits
// ordered explanation records plus a deterministic dependency fingerprint.
func KILFE11BuildTrace(expressionHash string, cutoff int64, nodes []KILFE11Node, maxNodes int) (KILFE11Trace, error) {
	out := KILFE11Trace{Status: KILFE11StatusOK}
	if expressionHash == "" || cutoff <= 0 || len(nodes) == 0 || maxNodes <= 0 || len(nodes) > maxNodes || len(nodes) > 100000 {
		return out, errors.New("invalid expression hash, cutoff or bounds")
	}
	index := make(map[string]int, len(nodes))
	for i, n := range nodes {
		if n.ID == "" || n.Order <= 0 || n.ExpressionHash != expressionHash || n.Opcode == "" ||
			n.OutputType == "" || n.OutputUnit == "" || n.EventTime <= 0 || n.AvailableTime <= 0 ||
			n.EventTime > cutoff || n.AvailableTime > cutoff || n.AvailableTime < 0 ||
			len(n.InputTypes) != len(n.Inputs) || len(n.InputUnits) != len(n.Inputs) {
			return out, errors.New("invalid node receipt")
		}
		if i > 0 && n.Order <= nodes[i-1].Order {
			return out, errors.New("node order must be strictly increasing")
		}
		if _, dup := index[n.ID]; dup {
			return out, errors.New("token/node ID conflict")
		}
		index[n.ID] = i
		if math.IsNaN(n.OutputValue) || math.IsInf(n.OutputValue, 0) {
			if n.MissingReason == "" {
				return out, errors.New("non-finite output without missing reason")
			}
		}
	}
	missing := make([]bool, len(nodes))
	reasons := make([]string, len(nodes))
	for i, n := range nodes {
		for j, dep := range n.Inputs {
			if dep == n.ID {
				return out, errors.New("self dependency")
			}
			di, ok := index[dep]
			if !ok || di >= i {
				return out, errors.New("invalid dependency reference or trace order")
			}
			if n.InputTypes[j] == "" || n.InputUnits[j] == "" {
				return out, errors.New("missing typed input metadata")
			}
			if nodes[di].OutputType != n.InputTypes[j] || nodes[di].OutputUnit != n.InputUnits[j] {
				return out, errors.New("unit/type mismatch")
			}
			if nodes[di].AvailableTime > n.EventTime {
				return out, errors.New("future input dependency")
			}
			if missing[di] {
				missing[i] = true
				if reasons[i] == "" {
					reasons[i] = "dependency_missing:" + dep
				}
			}
		}
		if n.MissingReason != "" {
			missing[i] = true
			reasons[i] = n.MissingReason
		}
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s|%d|", expressionHash, cutoff)
	for i, n := range nodes {
		rec := KILFE11Record{Order: n.Order, NodeID: n.ID, ExpressionHash: n.ExpressionHash, Opcode: n.Opcode,
			Inputs: append([]string(nil), n.Inputs...), OutputType: n.OutputType, OutputUnit: n.OutputUnit,
			OutputValue: n.OutputValue, Missing: missing[i], MissingReason: reasons[i],
			EventTime: n.EventTime, AvailableTime: n.AvailableTime}
		if rec.Missing {
			rec.OutputValue = 0
			out.Status = KILFE11StatusUnknown
		}
		out.Records = append(out.Records, rec)
		fmt.Fprintf(h, "%d|%s|%s|%s|%s|%t|%s|%.17g|%d|%d;", rec.Order, rec.NodeID, rec.Opcode,
			rec.OutputType, rec.OutputUnit, rec.Missing, rec.MissingReason, rec.OutputValue, rec.EventTime, rec.AvailableTime)
	}
	out.Fingerprint = hex.EncodeToString(h.Sum(nil))
	if out.Status != KILFE11StatusUnknown {
		out.Status = KILFE11StatusOK
	}
	return out, nil
}
