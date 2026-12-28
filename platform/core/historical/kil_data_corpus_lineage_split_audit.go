package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

const KILDA07_MaxItems = 4096
const KILDA07_MaxContent = 1 << 20
const KILDA07_MaxLinks = 64

type KILDA07_CorpusItem struct {
	ID      string
	Split   string
	Content string
	Lineage []string
}

// KILDA07_Fingerprint hashes exact caller-supplied canonical bytes, not an
// inferred semantic equivalence. Semantic/family identities below are supplied.
func KILDA07_Fingerprint(content string) string {
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])
}

func KILDA07_ID(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == ':') {
			return false
		}
	}
	return true
}
func KILDA07_SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Legacy adapter cannot establish frozen split or temporal evidence. It never
// returns OK; known duplicate/common lineage is still reported.
func KILDA07_AuditCorpus(items []KILDA07_CorpusItem) map[string]string {
	if len(items) > KILDA07_MaxItems {
		return nil
	}
	ids := map[string]bool{}
	total := 0
	for _, x := range items {
		if !KILDA07_ID(x.ID) || ids[x.ID] || !(x.Split == "train" || x.Split == "dev" || x.Split == "holdout") || len(x.Lineage) > KILDA07_MaxLinks || len(x.Content) > KILDA07_MaxContent-total {
			return nil
		}
		ids[x.ID] = true
		total += len(x.Content)
		for _, l := range x.Lineage {
			if !KILDA07_ID(l) {
				return nil
			}
		}
	}
	mask := map[string]uint8{}
	roles := map[string]uint8{"train": 1, "dev": 2, "holdout": 4}
	keys := func(x KILDA07_CorpusItem) []string {
		k := []string{}
		if len(x.Content) > 0 {
			k = append(k, "content:"+KILDA07_Fingerprint(x.Content))
		}
		for _, l := range x.Lineage {
			k = append(k, "lineage:"+l)
		}
		return k
	}
	for _, x := range items {
		for _, k := range keys(x) {
			mask[k] |= roles[x.Split]
		}
	}
	out := map[string]string{}
	for _, x := range items {
		out[x.ID] = "UNKNOWN"
		for _, k := range keys(x) {
			if mask[k]&^roles[x.Split] != 0 {
				out[x.ID] = "DUPLICATE"
			}
		}
	}
	return out
}
func KILDA07_AuditResultString(results map[string]string) string {
	if len(results) > KILDA07_MaxItems {
		return ""
	}
	keys := make([]string, 0, len(results))
	for k, v := range results {
		if !KILDA07_ID(k) || len(v) > 32 {
			return ""
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(": ")
		b.WriteString(results[k])
		b.WriteByte('\n')
	}
	return b.String()
}

// UTC seconds, half-open observation windows; label ends and availability
// must be no later than the declared partition end. Each adjacent window
// begins at least Horizon+Embargo seconds after its predecessor's end.
type KILDA07_Partition struct {
	ID               string
	StartUTC, EndUTC int64
	MemberIDs        []string
	// Snapshot evidence digests, deliberately excluded from SplitSHA.
	MemberEvidenceSHAs []string
}
type KILDA07_FrozenSplit struct {
	Train, Dev, Holdout            KILDA07_Partition
	HorizonSeconds, EmbargoSeconds int64
	FrozenAtUTC                    int64
	// Post-observation snapshot time, excluded from the predeclared plan.
	EvidenceCollectedAtUTC int64
	HoldoutLocked          bool
}

// KILDA07_SplitSHA produces a canonical membership-bound plan identity.
// The expected SHA must come from the caller's frozen record; this routine
// verifies consistency, not historical authenticity or access permissions.
func KILDA07_SplitSHA(p KILDA07_FrozenSplit) string {
	if !p.HoldoutLocked || p.FrozenAtUTC <= 0 || p.FrozenAtUTC > p.Holdout.StartUTC || p.HorizonSeconds <= 0 || p.EmbargoSeconds < 0 ||
		p.HorizonSeconds > 315360000 || p.EmbargoSeconds > 315360000 {
		return ""
	}
	parts := []*KILDA07_Partition{&p.Train, &p.Dev, &p.Holdout}
	ids := map[string]bool{}
	members := map[string]bool{}
	total := 0
	for i, x := range parts {
		if !KILDA07_ID(x.ID) || ids[x.ID] || x.StartUTC <= 0 || x.EndUTC <= x.StartUTC ||
			x.EndUTC-x.StartUTC < p.HorizonSeconds || len(x.MemberIDs) == 0 || len(x.MemberIDs) > KILDA07_MaxItems-total {
			return ""
		}
		if i > 0 && (x.StartUTC < parts[i-1].EndUTC || x.StartUTC-parts[i-1].EndUTC < p.HorizonSeconds+p.EmbargoSeconds) {
			return ""
		}
		ids[x.ID] = true
		total += len(x.MemberIDs)
		for _, id := range x.MemberIDs {
			if !KILDA07_ID(id) || members[id] {
				return ""
			}
			members[id] = true
		}
		x.MemberIDs = append([]string(nil), x.MemberIDs...)
		sort.Strings(x.MemberIDs)
		x.MemberEvidenceSHAs = nil
	}
	p.EvidenceCollectedAtUTC = 0
	b, err := json.Marshal(p)
	if err != nil {
		return ""
	}
	return KILDA07_Fingerprint("KILDA07/split/v2:" + string(b))
}

// KILDA07_EvidenceSnapshotSHA independently binds the post-observation
// evidence to the split plan. A caller must supply both frozen plan SHA
// and separately archived evidence SHA. Neither digest authenticates the
// declared clock, historical existence, independent source or permissions.
func KILDA07_EvidenceSnapshotSHA(p KILDA07_FrozenSplit) string {
	plan := KILDA07_SplitSHA(p)
	if plan == "" || p.EvidenceCollectedAtUTC < p.Holdout.EndUTC {
		return ""
	}
	type KILDA07_Member struct{ ID, SHA string }
	members := make([]KILDA07_Member, 0)
	for _, part := range []KILDA07_Partition{p.Train, p.Dev, p.Holdout} {
		if len(part.MemberEvidenceSHAs) != len(part.MemberIDs) {
			return ""
		}
		for i, id := range part.MemberIDs {
			if !KILDA07_SHA(part.MemberEvidenceSHAs[i]) {
				return ""
			}
			members = append(members, KILDA07_Member{id, part.MemberEvidenceSHAs[i]})
		}
	}
	sort.Slice(members, func(i, j int) bool { return members[i].ID < members[j].ID })
	b, err := json.Marshal(struct {
		Plan      string
		Collected int64
		Members   []KILDA07_Member
	}{plan, p.EvidenceCollectedAtUTC, members})
	if err != nil {
		return ""
	}
	return KILDA07_Fingerprint("KILDA07/evidence/v1:" + string(b))
}

// Synthetic caller evidence. RawEventSHAs is the declared complete set of
// transitive immutable raw-event roots, independent of transform/asset.
// RevisionFamilySHA groups label revisions; FamilySHA groups sibling formulas
// and experiments; SemanticSHA identifies supplied near-duplicate evidence.
// ModelTargetEventSHAs use the same raw-event namespace, not model ID aliases.
// EvidenceComplete and EvidenceSHA are caller declarations, not independent
// proof. Missing evidence never yields OK.
type KILDA07_ItemEvidence struct {
	ID, SplitID                                                                 string
	Content, ContentSHA, SemanticSHA, FamilySHA, RevisionFamilySHA, EvidenceSHA string
	RawEventSHAs, ModelTargetEventSHAs                                          []string
	EvidenceComplete, ModelDerived                                              bool
	ModelTargetSplitID                                                          string
	EventUTC, LabelEndUTC, AvailableUTC                                         int64
}

// Canonical digest of bounded caller metadata; ContentSHA is checked separately
// against exact bytes. Roots are unordered; sorted copies avoid input mutation.
func KILDA07_MemberSHA(x KILDA07_ItemEvidence) string {
	if len(x.Content) > KILDA07_MaxContent || len(x.RawEventSHAs) > KILDA07_MaxLinks || len(x.ModelTargetEventSHAs) > KILDA07_MaxLinks {
		return ""
	}
	for _, v := range []string{x.ID, x.SplitID, x.ModelTargetSplitID, x.ContentSHA, x.SemanticSHA, x.FamilySHA, x.RevisionFamilySHA, x.EvidenceSHA} {
		if len(v) > 128 {
			return ""
		}
	}
	for _, ls := range [][]string{x.RawEventSHAs, x.ModelTargetEventSHAs} {
		for _, h := range ls {
			if !KILDA07_SHA(h) {
				return ""
			}
		}
	}
	x.RawEventSHAs = append([]string(nil), x.RawEventSHAs...)
	sort.Strings(x.RawEventSHAs)
	x.ModelTargetEventSHAs = append([]string(nil), x.ModelTargetEventSHAs...)
	sort.Strings(x.ModelTargetEventSHAs)
	// Bind exact content even when the caller's content evidence is absent.
	content := KILDA07_Fingerprint(x.Content)
	x.Content = ""
	b, err := json.Marshal(x)
	if err != nil {
		return ""
	}
	return KILDA07_Fingerprint("KILDA07/member/v1:" + content + ":" + string(b))
}

type KILDA07_AuditRow struct {
	ID, Status string
	Reasons    []string
}
type KILDA07_AuditReport struct {
	Status, SplitSHA, EvidenceSnapshotSHA string
	Rows                                  []KILDA07_AuditRow
}

// KILDA07_AuditFrozen checks a frozen membership snapshot, without moving
// samples, accessing external sources or opening a holdout. Callers remain
// responsible for independently authenticating their canonical evidence.
func KILDA07_AuditFrozen(p KILDA07_FrozenSplit, expectedSHA, expectedEvidenceSHA string, items []KILDA07_ItemEvidence) KILDA07_AuditReport {
	invalid := KILDA07_AuditReport{Status: "INVALID"}
	digest := KILDA07_SplitSHA(p)
	if digest == "" {
		return invalid
	}
	if expectedSHA == "" {
		return KILDA07_AuditReport{Status: "UNKNOWN"}
	}
	if digest != expectedSHA || len(items) > KILDA07_MaxItems {
		return invalid
	}
	if expectedEvidenceSHA == "" {
		return KILDA07_AuditReport{Status: "UNKNOWN", SplitSHA: digest}
	}
	evidenceDigest := KILDA07_EvidenceSnapshotSHA(p)
	if evidenceDigest == "" || expectedEvidenceSHA != evidenceDigest {
		return invalid
	}
	parts := []KILDA07_Partition{p.Train, p.Dev, p.Holdout}
	membership := map[string]int{}
	frozenMembers := map[string]string{}
	for i, x := range parts {
		for j, id := range x.MemberIDs {
			membership[id] = i
			frozenMembers[id] = x.MemberEvidenceSHAs[j]
		}
	}

	seen := map[string]bool{}
	total := 0
	for _, x := range items {
		i, ok := membership[x.ID]
		if !ok || seen[x.ID] || x.SplitID != parts[i].ID ||
			len(x.Content) > KILDA07_MaxContent-total || len(x.RawEventSHAs) > KILDA07_MaxLinks || len(x.ModelTargetEventSHAs) > KILDA07_MaxLinks {
			return invalid
		}
		if KILDA07_MemberSHA(x) != frozenMembers[x.ID] {
			return invalid
		}
		seen[x.ID] = true
		total += len(x.Content)
		for _, h := range []string{x.ContentSHA, x.SemanticSHA, x.FamilySHA, x.RevisionFamilySHA, x.EvidenceSHA} {
			if h != "" && !KILDA07_SHA(h) {
				return invalid
			}
		}
		if x.ContentSHA != "" && KILDA07_Fingerprint(x.Content) != x.ContentSHA {
			return invalid
		}
		for _, ls := range [][]string{x.RawEventSHAs, x.ModelTargetEventSHAs} {
			uniq := map[string]bool{}
			for _, h := range ls {
				if !KILDA07_SHA(h) || uniq[h] {
					return invalid
				}
				uniq[h] = true
			}
		}
		if x.EventUTC < 0 || x.LabelEndUTC < 0 || x.AvailableUTC < 0 || x.AvailableUTC > p.EvidenceCollectedAtUTC {
			return invalid
		}
		if !x.ModelDerived && (x.ModelTargetSplitID != "" || len(x.ModelTargetEventSHAs) > 0) {
			return invalid
		}
		if x.ModelTargetSplitID != "" && x.ModelTargetSplitID != p.Train.ID && x.ModelTargetSplitID != p.Dev.ID && x.ModelTargetSplitID != p.Holdout.ID {
			return invalid
		}
	}
	if len(items) != len(membership) {
		return KILDA07_AuditReport{Status: "UNKNOWN", SplitSHA: digest, EvidenceSnapshotSHA: evidenceDigest}
	}
	// Cross-role bit masks avoid pairwise quadratic scanning. Evidence receipt
	// reuse across roles is treated as contamination, not independent proof.
	keys := func(x KILDA07_ItemEvidence) []string {
		out := []string{}
		for _, v := range [][2]string{{"content", func() string {
			if x.Content != "" || x.ContentSHA != "" {
				return KILDA07_Fingerprint(x.Content)
			}
			return ""
		}()}, {"semantic", x.SemanticSHA}, {"family", x.FamilySHA}, {"revision", x.RevisionFamilySHA}, {"receipt", x.EvidenceSHA}} {
			if v[1] != "" {
				out = append(out, v[0]+":"+v[1])
			}
		}
		for _, ls := range [][]string{x.RawEventSHAs, x.ModelTargetEventSHAs} {
			for _, h := range ls {
				out = append(out, "event:"+h)
			}
		}
		return out
	}
	masks := map[string]uint8{}
	for _, x := range items {
		for _, k := range keys(x) {
			masks[k] |= 1 << membership[x.ID]
		}
	}
	rows := make([]KILDA07_AuditRow, 0, len(items))
	status := "OK"
	for _, x := range items {
		i := membership[x.ID]
		part := parts[i]
		r := KILDA07_AuditRow{ID: x.ID, Status: "OK"}
		reasons := map[string]bool{}
		unknown := !x.EvidenceComplete || x.ContentSHA == "" || x.SemanticSHA == "" || x.FamilySHA == "" || x.RevisionFamilySHA == "" || x.EvidenceSHA == "" || len(x.RawEventSHAs) == 0 || x.EventUTC == 0 || x.LabelEndUTC == 0 || x.AvailableUTC == 0
		if x.ModelDerived && (x.ModelTargetSplitID == "" || len(x.ModelTargetEventSHAs) == 0) {
			unknown = true
		}
		if unknown {
			reasons["MISSING_EVIDENCE"] = true
		}
		leak := false
		for _, k := range keys(x) {
			if masks[k]&^(1<<i) != 0 {
				reasons["CROSS_"+strings.ToUpper(strings.SplitN(k, ":", 2)[0])] = true
				leak = true
			}
		}
		if x.EventUTC > 0 && (x.EventUTC < part.StartUTC || x.EventUTC >= part.EndUTC) ||
			x.LabelEndUTC > 0 && x.EventUTC > 0 && (x.LabelEndUTC < x.EventUTC || x.LabelEndUTC-x.EventUTC != p.HorizonSeconds) ||
			x.LabelEndUTC > part.EndUTC || x.AvailableUTC > part.EndUTC ||
			x.AvailableUTC > 0 && x.LabelEndUTC > 0 && x.AvailableUTC < x.LabelEndUTC {
			reasons["TEMPORAL_BOUNDARY"] = true
			leak = true
		}
		if x.ModelDerived && x.ModelTargetSplitID != "" && x.ModelTargetSplitID != x.SplitID {
			reasons["CROSS_MODEL_TARGET"] = true
			leak = true
		}
		if leak {
			r.Status = "LEAKAGE"
			status = "LEAKAGE"
		} else if unknown {
			r.Status = "UNKNOWN"
			if status == "OK" {
				status = "UNKNOWN"
			}
		}
		for reason := range reasons {
			r.Reasons = append(r.Reasons, reason)
		}
		sort.Strings(r.Reasons)
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return KILDA07_AuditReport{Status: status, SplitSHA: digest, EvidenceSnapshotSHA: evidenceDigest, Rows: rows}
}
