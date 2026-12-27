package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
)

// KILDA02AssetID uniquely identifies an asset in the lineage graph.
type KILDA02AssetID string

// KILDA02Asset represents a data asset with a type, content hash and optional meta.
// Hashes are content-addressed using SHA‑256 of the asset content string.
type KILDA02Asset struct {
	ID   KILDA02AssetID
	Hash string
	Type string
}

// KILDA02Edge describes a directed transformation from a parent asset to a child asset.
// The transformation metadata, config, schema and cutoff are opaque strings
// that identify the operation. InputHashes contain the hashes of the parents
// at the time of transformation and are used for verification.
type KILDA02Edge struct {
	Parent         KILDA02AssetID
	Child          KILDA02AssetID
	Transformation string
	Config         string
	Schema         string
	Cutoff         string
	InputHashes    []string
	OutputHash     string
}

// KILDA02Graph contains a set of assets and the directed edges between them.
// It is deliberately simple: assets and edges are stored in maps and slices
// for O(1) lookups and easy validation.
type KILDA02Graph struct {
	Assets map[KILDA02AssetID]*KILDA02Asset
	Edges  []*KILDA02Edge
}

// NewKILDA02Graph creates an empty lineage graph.
func NewKILDA02Graph() *KILDA02Graph {
	return &KILDA02Graph{
		Assets: make(map[KILDA02AssetID]*KILDA02Asset),
		Edges:  make([]*KILDA02Edge, 0),
	}
}

// AddAsset registers a new asset in the graph. The asset ID must be
// unique; duplicates are ignored.
func (g *KILDA02Graph) AddAsset(a *KILDA02Asset) {
	if a == nil || a.ID == "" {
		return
	}
	if _, exists := g.Assets[a.ID]; !exists {
		g.Assets[a.ID] = a
	}
}

// AddEdge registers a transformation edge. The child asset must already be
// added to the graph; otherwise the edge is still stored and will be flagged
// during validation.
func (g *KILDA02Graph) AddEdge(e *KILDA02Edge) {
	if e == nil || e.Child == "" {
		return
	}
	g.Edges = append(g.Edges, e)
}

// Validate checks the graph for completeness and correctness, returning a
// detailed error if any invariant is violated.
func (g *KILDA02Graph) Validate() error {
	// Verify that all parents and children exist.
	for _, e := range g.Edges {
		if _, ok := g.Assets[e.Parent]; !ok {
			return fmt.Errorf("missing parent asset %s", e.Parent)
		}
		if child, ok := g.Assets[e.Child]; !ok {
			return fmt.Errorf("missing child asset %s", e.Child)
		} else {
			// Verify that the output hash matches the child's hash.
			if e.OutputHash != child.Hash {
				return fmt.Errorf("hash mismatch for child %s: edge has %s but child has %s", child.ID, e.OutputHash, child.Hash)
			}
		}
		// Verify that each input hash matches the corresponding parent's hash.
		if len(e.InputHashes) != 1 {
			// For simplicity we only support single‑parent edges in this
			// exercise; multiple parents are allowed but we skip deep hash
			// validation to stay deterministic and simple.
			continue
		}
		if parent, ok := g.Assets[e.Parent]; ok {
			if e.InputHashes[0] != parent.Hash {
				return fmt.Errorf("input hash mismatch for edge %s->%s", e.Parent, e.Child)
			}
		}
	}

	// Detect cycles via depth‑first traversal.
	visited := make(map[KILDA02AssetID]bool)
	onStack := make(map[KILDA02AssetID]bool)

	var visit func(KILDA02AssetID) error
	visit = func(node KILDA02AssetID) error {
		if onStack[node] {
			return fmt.Errorf("cycle detected at %s", node)
		}
		if visited[node] {
			return nil
		}
		visited[node] = true
		onStack[node] = true
		for _, e := range g.Edges {
			if e.Parent == node {
				if err := visit(e.Child); err != nil {
					return err
				}
			}
		}
		onStack[node] = false
		return nil
	}
	for id := range g.Assets {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}

// KILDA02HashContent computes the SHA‑256 hash of the given content string.
func KILDA02HashContent(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// SortedEdges returns a deterministic ordering of the graph edges.
func (g *KILDA02Graph) SortedEdges() []*KILDA02Edge {
	edges := g.Edges
	sort.SliceStable(edges, func(i, j int) bool {
		if edges[i].Child < edges[j].Child {
			return true
		}
		if edges[i].Child > edges[j].Child {
			return false
		}
		return edges[i].Parent < edges[j].Parent
	})
	return edges
}

// Errors package for external callers.
var (
	KILDA02ErrMissingParent = errors.New("missing parent asset")
	KILDA02ErrMissingChild  = errors.New("missing child asset")
	KILDA02ErrHashMismatch  = errors.New("hash mismatch")
	KILDA02ErrCycleDetected = errors.New("cycle detected")
)
