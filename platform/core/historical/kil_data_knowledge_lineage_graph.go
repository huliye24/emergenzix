package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const KILDA02MaxAssets = 4096
const KILDA02MaxEdges = 8192
const KILDA02MaxParents = 64

type KILDA02AssetID string

// Asset identity and the exact declared parent set are frozen caller metadata,
// never evidence of source authenticity, quality or permission.
type KILDA02Asset struct {
	ID                                                KILDA02AssetID
	Hash, Type, LogicalID, Version, Schema, Partition string
	AvailableAt                                       time.Time
	ParentIDs                                         []KILDA02AssetID
}

// The ordered Parents and InputHashes form an exact one-to-one mapping.
// Parent alone is a compatible spelling for a single-parent edge. Every child
// must have one complete edge covering its frozen ParentIDs set.
type KILDA02Edge struct {
	Parent, Child                                   KILDA02AssetID
	Parents                                         []KILDA02AssetID
	Transformation, CodeSHA, Config, Schema, Cutoff string
	InputHashes                                     []string
	OutputHash                                      string
}
type KILDA02Graph struct {
	assets  map[KILDA02AssetID]KILDA02Asset
	logical map[[2]string]KILDA02AssetID
	edges   map[KILDA02AssetID]KILDA02Edge
	invalid bool
}

func NewKILDA02Graph() *KILDA02Graph {
	return &KILDA02Graph{assets: map[KILDA02AssetID]KILDA02Asset{}, logical: map[[2]string]KILDA02AssetID{}, edges: map[KILDA02AssetID]KILDA02Edge{}}
}
func KILDA02Field(s string) bool {
	return len(s) > 0 && len(s) <= 256 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func KILDA02SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILDA02UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1970 && t.Year() <= 9999
}
func KILDA02Root(kind string) bool {
	return kind == "raw" || kind == "raw_revision" || kind == "source_metadata"
}
func KILDA02Kind(kind string) bool {
	switch kind {
	case "raw", "raw_revision", "source_metadata", "cleaned", "feature", "label", "experiment", "negative_evidence", "training", "model_parameter", "verified_report", "formula":
		return true
	}
	return false
}
func KILDA02IDs(ids []KILDA02AssetID) bool {
	if len(ids) > KILDA02MaxParents {
		return false
	}
	seen := map[KILDA02AssetID]bool{}
	for _, id := range ids {
		if !KILDA02Field(string(id)) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}
func KILDA02AssetCopy(a KILDA02Asset) KILDA02Asset {
	a.ParentIDs = append([]KILDA02AssetID(nil), a.ParentIDs...)
	return a
}
func KILDA02EdgeCopy(e KILDA02Edge) KILDA02Edge {
	e.Parents = append([]KILDA02AssetID(nil), e.Parents...)
	e.InputHashes = append([]string(nil), e.InputHashes...)
	return e
}
func KILDA02SameAsset(a, b KILDA02Asset) bool {
	if a.ID != b.ID || a.Hash != b.Hash || a.Type != b.Type || a.LogicalID != b.LogicalID || a.Version != b.Version || a.Schema != b.Schema || a.Partition != b.Partition || !a.AvailableAt.Equal(b.AvailableAt) || len(a.ParentIDs) != len(b.ParentIDs) {
		return false
	}
	for i := range a.ParentIDs {
		if a.ParentIDs[i] != b.ParentIDs[i] {
			return false
		}
	}
	return true
}
func KILDA02SameEdge(a, b KILDA02Edge) bool {
	if a.Child != b.Child || a.Transformation != b.Transformation || a.CodeSHA != b.CodeSHA || a.Config != b.Config || a.Schema != b.Schema || a.Cutoff != b.Cutoff || a.OutputHash != b.OutputHash || len(a.Parents) != len(b.Parents) {
		return false
	}
	for i := range a.Parents {
		if a.Parents[i] != b.Parents[i] || a.InputHashes[i] != b.InputHashes[i] {
			return false
		}
	}
	return true
}
func (g *KILDA02Graph) KILDA02Reject(msg string) error { g.invalid = true; return errors.New(msg) }

// On invalid/conflicting additions the graph is quarantined, even if a
// historical caller ignores the returned error. Build a fresh frozen graph,
// not a partially successful view.
func (g *KILDA02Graph) AddAsset(a *KILDA02Asset) error {
	if g == nil {
		return errors.New("nil graph")
	}
	if g.invalid || a == nil || !KILDA02Field(string(a.ID)) || !KILDA02Field(a.LogicalID) || !KILDA02Field(a.Version) || !KILDA02Field(a.Schema) || !KILDA02Kind(a.Type) || !KILDA02SHA(a.Hash) || a.Partition != "SYNTHETIC" || !KILDA02UTC(a.AvailableAt) || !KILDA02IDs(a.ParentIDs) || KILDA02Root(a.Type) != (len(a.ParentIDs) == 0) {
		return g.KILDA02Reject("invalid frozen asset")
	}
	v := KILDA02AssetCopy(*a)
	sort.Slice(v.ParentIDs, func(i, j int) bool { return v.ParentIDs[i] < v.ParentIDs[j] })
	if old, ok := g.assets[v.ID]; ok {
		if !KILDA02SameAsset(old, v) {
			return g.KILDA02Reject("conflicting asset ID")
		}
		return nil
	}
	key := [2]string{v.LogicalID, v.Version}
	if _, ok := g.logical[key]; ok {
		return g.KILDA02Reject("conflicting logical version")
	}
	if len(g.assets) >= KILDA02MaxAssets {
		return g.KILDA02Reject("asset work budget")
	}
	if g.assets == nil {
		g.assets = map[KILDA02AssetID]KILDA02Asset{}
		g.logical = map[[2]string]KILDA02AssetID{}
		if g.edges == nil {
			g.edges = map[KILDA02AssetID]KILDA02Edge{}
		}
	}
	g.assets[v.ID] = v
	g.logical[key] = v.ID
	return nil
}
func (g *KILDA02Graph) AddEdge(e *KILDA02Edge) error {
	if g == nil {
		return errors.New("nil graph")
	}
	if g.invalid || e == nil || !KILDA02Field(string(e.Child)) || !KILDA02Field(e.Transformation) || !KILDA02SHA(e.CodeSHA) || !KILDA02SHA(e.Config) || !KILDA02Field(e.Schema) || !KILDA02SHA(e.OutputHash) {
		return g.KILDA02Reject("invalid transformation identity")
	}
	cut, err := time.Parse(time.RFC3339Nano, e.Cutoff)
	if err != nil || !KILDA02UTC(cut) || cut.Format(time.RFC3339Nano) != e.Cutoff {
		return g.KILDA02Reject("invalid canonical cutoff")
	}
	// Check bounded input lengths before copying.
	if len(e.Parents) > KILDA02MaxParents || len(e.InputHashes) > KILDA02MaxParents {
		return g.KILDA02Reject("edge input work budget")
	}
	v := KILDA02EdgeCopy(*e)
	if v.Parent != "" {
		if len(v.Parents) > 0 {
			return g.KILDA02Reject("ambiguous parent spelling")
		}
		v.Parents = []KILDA02AssetID{v.Parent}
		v.Parent = ""
	}
	if len(v.Parents) == 0 || !KILDA02IDs(v.Parents) || len(v.InputHashes) != len(v.Parents) {
		return g.KILDA02Reject("incomplete input hashes")
	}
	type KILDA02Input struct {
		id   KILDA02AssetID
		hash string
	}
	pairs := make([]KILDA02Input, len(v.Parents))
	for i, id := range v.Parents {
		if !KILDA02SHA(v.InputHashes[i]) || id == v.Child {
			return g.KILDA02Reject("invalid parent/hash")
		}
		pairs[i] = KILDA02Input{id, v.InputHashes[i]}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].id < pairs[j].id })
	for i, p := range pairs {
		v.Parents[i] = p.id
		v.InputHashes[i] = p.hash
	}
	if old, ok := g.edges[v.Child]; ok {
		if !KILDA02SameEdge(old, v) {
			return g.KILDA02Reject("conflicting child transformation")
		}
		return nil
	}
	if len(g.edges) >= KILDA02MaxEdges {
		return g.KILDA02Reject("edge work budget")
	}
	if g.edges == nil {
		g.edges = map[KILDA02AssetID]KILDA02Edge{}
	}
	g.edges[v.Child] = v
	return nil
}
func (g *KILDA02Graph) Validate() error {
	if g == nil || g.invalid {
		return errors.New("INVALID: quarantined graph")
	}
	if len(g.assets) == 0 {
		return errors.New("UNKNOWN: empty graph")
	}
	// Each declared derived asset has exactly one complete frozen transform.
	for id, a := range g.assets {
		e, ok := g.edges[id]
		if KILDA02Root(a.Type) {
			if ok {
				return errors.New("INVALID: raw/source transform")
			}
			continue
		}
		if !ok {
			return errors.New("UNKNOWN: missing child transformation")
		}
		if len(a.ParentIDs) != len(e.Parents) || a.Hash != e.OutputHash || a.Schema != e.Schema {
			return errors.New("INVALID: incompatible transformation")
		}
		cut, _ := time.Parse(time.RFC3339Nano, e.Cutoff)
		if a.AvailableAt.Before(cut) {
			return errors.New("INVALID: output before cutoff")
		}
		for i, p := range e.Parents {
			if p != a.ParentIDs[i] {
				return errors.New("INVALID: parent set mismatch")
			}
			pa, ok := g.assets[p]
			if !ok {
				return KILDA02ErrMissingParent
			}
			if pa.Hash != e.InputHashes[i] {
				return KILDA02ErrHashMismatch
			}
			if pa.AvailableAt.After(cut) {
				return errors.New("INVALID: future input")
			}
		}
	}
	for id := range g.edges {
		if _, ok := g.assets[id]; !ok {
			return KILDA02ErrMissingChild
		}
	}
	// Kahn traversal detects cycles in O(V+E) bounded work (parent fan-in bounded).
	indeg := map[KILDA02AssetID]int{}
	children := map[KILDA02AssetID][]KILDA02AssetID{}
	queue := make([]KILDA02AssetID, 0, len(g.assets))
	for id, a := range g.assets {
		indeg[id] = len(a.ParentIDs)
		if len(a.ParentIDs) == 0 {
			queue = append(queue, id)
		}
		for _, p := range a.ParentIDs {
			children[p] = append(children[p], id)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, child := range children[queue[i]] {
			indeg[child]--
			if indeg[child] == 0 {
				queue = append(queue, child)
			}
		}
	}
	if len(queue) != len(g.assets) {
		return KILDA02ErrCycleDetected
	}
	return nil
}

// SortedEdges returns copies, never mutates internal ordering or caller slices.
func (g *KILDA02Graph) SortedEdges() []*KILDA02Edge {
	if g.Validate() != nil {
		return nil
	}
	ids := make([]KILDA02AssetID, 0, len(g.edges))
	for id := range g.edges {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]*KILDA02Edge, 0, len(ids))
	for _, id := range ids {
		e := KILDA02EdgeCopy(g.edges[id])
		out = append(out, &e)
	}
	return out
}
func (g *KILDA02Graph) KILDA02Related(id KILDA02AssetID, ancestors bool) ([]KILDA02AssetID, error) {
	if e := g.Validate(); e != nil {
		return nil, e
	}
	if _, ok := g.assets[id]; !ok {
		return nil, errors.New("UNKNOWN: unknown asset")
	}
	adj := map[KILDA02AssetID][]KILDA02AssetID{}
	for child, a := range g.assets {
		for _, p := range a.ParentIDs {
			if ancestors {
				adj[child] = append(adj[child], p)
			} else {
				adj[p] = append(adj[p], child)
			}
		}
	}
	seen := map[KILDA02AssetID]bool{id: true}
	q := []KILDA02AssetID{id}
	for i := 0; i < len(q); i++ {
		for _, n := range adj[q[i]] {
			if !seen[n] {
				seen[n] = true
				q = append(q, n)
			}
		}
	}
	out := append([]KILDA02AssetID(nil), q[1:]...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}
func (g *KILDA02Graph) KILDA02Ancestors(id KILDA02AssetID) ([]KILDA02AssetID, error) {
	return g.KILDA02Related(id, true)
}
func (g *KILDA02Graph) KILDA02Descendants(id KILDA02AssetID) ([]KILDA02AssetID, error) {
	return g.KILDA02Related(id, false)
}
func KILDA02HashContent(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

var (
	KILDA02ErrMissingParent = fmt.Errorf("UNKNOWN: missing parent asset")
	KILDA02ErrMissingChild  = fmt.Errorf("UNKNOWN: missing child asset")
	KILDA02ErrHashMismatch  = fmt.Errorf("INVALID: hash mismatch")
	KILDA02ErrCycleDetected = fmt.Errorf("INVALID: cycle detected")
)
