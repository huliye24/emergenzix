package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
)

const C308MaxUnits int64 = 1000000000000

type C308Plan struct {
	Scope, DatasetSHA, VersionSHA, AssetSHA, AuthoritySourceSHA, ConcentrationSourceSHA, RuleSHA, Unit string
	FrozenAt, SnapshotAt, DecisionAt, TotalUnits                                                       int64
}
type C308Permission struct {
	ID, PlanSHA, Kind, AssetSHA, SourceSHA, ArtifactSHA, State, ControlMode, AbstractGroupSHA, ReceiptSHA string
	EventAt, AvailableAt                                                                                  int64
}
type C308Concentration struct {
	ID, PlanSHA, AssetSHA, SourceSHA, ArtifactSHA, Unit, ReceiptSHA string
	EventAt, AvailableAt, TotalUnits, LargestAbstractGroupUnits     int64
	Known                                                           bool
}
type C308Pin struct {
	ReceiptID, ReceiptSHA, CheckerSHA string
	CheckedAt                         int64
}
type C308PermissionReport struct{ Kind, State, ControlMode, AbstractGroupSHA string }
type C308Report struct {
	PlanSHA, Status, ActualSafety, LargestGroupShare                                                                                                      string
	ExpectedPermissions, KnownPermissions, UnknownPermissions, PresentPermissions, AbsentPermissions, SingleControlPermissions, MaxSharedGroupPermissions int
	ConcentrationKnown, ManualReview, ActualVerified, IndependentAlpha, TradingPermitted                                                                  bool
	Permissions                                                                                                                                           []C308PermissionReport
}

func c308SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func c308Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("C308-synthetic-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C308Kinds() []string {
	return []string{"MINT_AUTHORITY", "FREEZE_AUTHORITY", "TRANSFER_RESTRICTION", "UPGRADE_AUTHORITY"}
}
func C308PlanSHA(p C308Plan) string {
	if p.Scope != "SYNTHETIC_DEFENSIVE_ONLY" || p.Unit != "SYNTHETIC_BASE_UNITS" || p.FrozenAt <= 0 || p.SnapshotAt <= p.FrozenAt || p.DecisionAt < p.SnapshotAt || p.TotalUnits <= 0 || p.TotalUnits > C308MaxUnits || p.AuthoritySourceSHA == p.ConcentrationSourceSHA {
		return ""
	}
	for _, h := range []string{p.DatasetSHA, p.VersionSHA, p.AssetSHA, p.AuthoritySourceSHA, p.ConcentrationSourceSHA, p.RuleSHA} {
		if !c308SHA(h) {
			return ""
		}
	}
	return c308Hash(p)
}
func C308PermissionSHA(r C308Permission) string {
	for _, h := range []string{r.ID, r.PlanSHA, r.AssetSHA, r.SourceSHA, r.ArtifactSHA} {
		if !c308SHA(h) {
			return ""
		}
	}
	valid := false
	for _, k := range C308Kinds() {
		valid = valid || k == r.Kind
	}
	if !valid || r.EventAt <= 0 || r.AvailableAt < r.EventAt {
		return ""
	}
	switch r.State {
	case "PRESENT":
		if r.ControlMode != "SINGLE_CONTROL" && r.ControlMode != "MULTI_PARTY" && r.ControlMode != "UNKNOWN" {
			return ""
		}
		if r.ControlMode == "UNKNOWN" {
			if r.AbstractGroupSHA != "" {
				return ""
			}
		} else if !c308SHA(r.AbstractGroupSHA) {
			return ""
		}
	case "ABSENT":
		if r.ControlMode != "NONE" || r.AbstractGroupSHA != "" {
			return ""
		}
	case "UNKNOWN":
		if r.ControlMode != "UNKNOWN" || r.AbstractGroupSHA != "" {
			return ""
		}
	default:
		return ""
	}
	r.ReceiptSHA = ""
	return c308Hash(r)
}
func C308ConcentrationSHA(r C308Concentration) string {
	for _, h := range []string{r.ID, r.PlanSHA, r.AssetSHA, r.SourceSHA, r.ArtifactSHA} {
		if !c308SHA(h) {
			return ""
		}
	}
	if r.EventAt <= 0 || r.AvailableAt < r.EventAt || r.Unit != "SYNTHETIC_BASE_UNITS" || r.TotalUnits <= 0 || r.TotalUnits > C308MaxUnits || r.LargestAbstractGroupUnits < 0 || r.LargestAbstractGroupUnits > r.TotalUnits || (!r.Known && r.LargestAbstractGroupUnits != 0) || (r.Known && r.LargestAbstractGroupUnits == 0) {
		return ""
	}
	r.ReceiptSHA = ""
	return c308Hash(r)
}

// Only caller synthetic classifications and abstract group aggregates; does
// not inspect contract code, wallets, people, controls or actual tokens.
// Missing/unsupported evidence is UNKNOWN; even complete declared absence
// of these four authority categories cannot establish actual security.
func C308Audit(p C308Plan, perms []C308Permission, conc *C308Concentration, pins []C308Pin) (C308Report, error) {
	bad := func() (C308Report, error) {
		return C308Report{}, fmt.Errorf("INVALID synthetic contract authority evidence")
	}
	h := C308PlanSHA(p)
	if h == "" || len(perms) > 8 || len(pins) > 16 {
		return bad()
	}
	pm := map[string]C308Pin{}
	for _, x := range pins {
		if x.CheckedAt > p.DecisionAt {
			continue
		}
		if !c308SHA(x.ReceiptID) || !c308SHA(x.ReceiptSHA) || !c308SHA(x.CheckerSHA) || x.CheckedAt <= 0 {
			return bad()
		}
		if _, ok := pm[x.ReceiptID]; ok {
			return bad()
		}
		pm[x.ReceiptID] = x
	}
	seen := map[string]bool{}
	artifact := map[string]bool{}
	by := map[string]C308Permission{}
	check := func(id, sha, source string, at int64) (bool, bool) {
		x, ok := pm[id]
		if !ok {
			return false, true
		}
		delete(pm, id)
		return true, x.ReceiptSHA == sha && x.CheckedAt >= at && x.CheckerSHA != source
	}
	for _, r := range perms {
		if r.AvailableAt > p.DecisionAt {
			continue
		}
		if !c308SHA(r.ReceiptSHA) || C308PermissionSHA(r) != r.ReceiptSHA || r.PlanSHA != h || r.AssetSHA != p.AssetSHA || r.SourceSHA != p.AuthoritySourceSHA || r.EventAt != p.SnapshotAt || seen[r.ID] || artifact[r.ArtifactSHA] {
			return bad()
		}
		if _, ok := by[r.Kind]; ok {
			return bad()
		}
		seen[r.ID] = true
		artifact[r.ArtifactSHA] = true
		confirmed, valid := check(r.ID, r.ReceiptSHA, r.SourceSHA, r.AvailableAt)
		if !valid {
			return bad()
		}
		if !confirmed {
			r.State = "UNKNOWN"
			r.ControlMode = "UNKNOWN"
			r.AbstractGroupSHA = ""
		}
		by[r.Kind] = r
	}
	out := C308Report{PlanSHA: h, Status: "UNKNOWN_OR_INCOMPLETE_SYNTHETIC_EVIDENCE", ActualSafety: "UNKNOWN_NOT_AUTHENTICATED", ManualReview: true, ExpectedPermissions: len(C308Kinds())}
	groups := map[string]int{}
	for _, k := range C308Kinds() {
		r := C308PermissionReport{Kind: k, State: "UNKNOWN", ControlMode: "UNKNOWN"}
		if x, ok := by[k]; ok {
			r.State = x.State
			r.ControlMode = x.ControlMode
			r.AbstractGroupSHA = x.AbstractGroupSHA
		}
		switch r.State {
		case "PRESENT":
			out.PresentPermissions++
			out.KnownPermissions++
			if r.ControlMode == "SINGLE_CONTROL" {
				out.SingleControlPermissions++
			}
			if r.AbstractGroupSHA != "" {
				groups[r.AbstractGroupSHA]++
				if groups[r.AbstractGroupSHA] > out.MaxSharedGroupPermissions {
					out.MaxSharedGroupPermissions = groups[r.AbstractGroupSHA]
				}
			}
		case "ABSENT":
			out.AbsentPermissions++
			out.KnownPermissions++
		default:
			out.UnknownPermissions++
		}
		out.Permissions = append(out.Permissions, r)
	}
	if conc != nil && conc.AvailableAt <= p.DecisionAt {
		x := *conc
		if !c308SHA(x.ReceiptSHA) || C308ConcentrationSHA(x) != x.ReceiptSHA || x.PlanSHA != h || x.AssetSHA != p.AssetSHA || x.SourceSHA != p.ConcentrationSourceSHA || x.EventAt != p.SnapshotAt || x.TotalUnits != p.TotalUnits || x.Unit != p.Unit || seen[x.ID] || artifact[x.ArtifactSHA] {
			return bad()
		}
		confirmed, valid := check(x.ID, x.ReceiptSHA, x.SourceSHA, x.AvailableAt)
		if !valid {
			return bad()
		}
		if confirmed && x.Known {
			out.ConcentrationKnown = true
			out.LargestGroupShare = big.NewRat(x.LargestAbstractGroupUnits, x.TotalUnits).RatString()
		}
	}
	if len(pm) > 0 {
		return bad()
	}
	// Even complete permission states may have unknown control group.
	complete := out.UnknownPermissions == 0 && out.ConcentrationKnown
	for _, r := range out.Permissions {
		if r.State == "PRESENT" && r.ControlMode == "UNKNOWN" {
			complete = false
		}
	}
	if complete {
		out.Status = "COMPLETE_SYNTHETIC_DECLARATIONS_ONLY"
	}
	return out, nil
}
