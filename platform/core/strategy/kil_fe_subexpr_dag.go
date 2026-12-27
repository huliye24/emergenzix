package strategy

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// KILFE18ValueType identifies the immutable value type of a typed factor node.
// Only the declared types below are accepted; the compiler never evaluates or
// re-types a node.
type KILFE18ValueType string

const (
	KILFE18ValueTypeFloat64 KILFE18ValueType = "float64"
	KILFE18ValueTypeInt64   KILFE18ValueType = "int64"
	KILFE18ValueTypeBool    KILFE18ValueType = "bool"
)

// KILFE18FactorNode is one caller-supplied typed factor tree node. Children
// are references to node IDs in the same tree and are ordered: the compiler
// never reorders them, because commutative/associative rewrites are not proven
// safe (especially for floating-point operations). KILFE18ParamBits carries
// exact parameter bits (for example math.Float64bits of a constant or an
// encoded lag length); KILFE18Unit is an exact typed parameter string (for
// example "bars" or "seconds") and is part of the structural identity.
type KILFE18FactorNode struct {
	KILFE18ID        string
	KILFE18Opcode    string
	KILFE18Version   int
	KILFE18Type      KILFE18ValueType
	KILFE18Children  []string
	KILFE18ParamBits uint64
	KILFE18Unit      string
}

// KILFE18FactorTree is one caller-supplied typed factor tree. KILFE18RootID
// identifies the root node inside KILFE18Nodes and must be unique across the
// batch. Nodes must be connected to the root with no cycles and no orphans.
type KILFE18FactorTree struct {
	KILFE18RootID string
	KILFE18Nodes  []KILFE18FactorNode
}

// KILFE18CompileLimits bounds compilation work. All fields must be positive.
// KILFE18MaxNodes and KILFE18MaxEdges bound the total caller-supplied input
// (nodes and child edges); KILFE18MaxWork bounds node visits performed while
// validating and canonicalising the batch.
type KILFE18CompileLimits struct {
	KILFE18MaxNodes int
	KILFE18MaxEdges int
	KILFE18MaxWork  int
}

// KILFE18PlanNode is one canonical DAG node in a KILFE18DAGPlan. Its ID is a
// deterministic canonical identifier ("n000001", ...). Children hold canonical
// IDs ordered exactly as in the first structurally identical input node.
type KILFE18PlanNode struct {
	KILFE18ID        string
	KILFE18Opcode    string
	KILFE18Version   int
	KILFE18Type      KILFE18ValueType
	KILFE18Children  []string
	KILFE18ParamBits uint64
	KILFE18Unit      string
}

// KILFE18DAGPlan is the immutable result of interning a batch of typed factor
// trees. KILFE18Nodes is already in a stable topological order (children
// before parents); KILFE18TopoOrder lists the same canonical IDs explicitly.
// KILFE18RootMapping maps every caller root ID to its canonical node ID and
// KILFE18RootOrder lists root IDs sorted lexicographically for deterministic
// iteration. KILFE18RefCounts counts incoming references from canonical parents
// plus root references. KILFE18MergedNodes is the number of caller nodes merged
// away and KILFE18SavedOpsEstimate is the resulting estimate of duplicate node
// evaluations avoided; it is an estimate only, not a measured runtime speedup.
type KILFE18DAGPlan struct {
	KILFE18Nodes            []KILFE18PlanNode
	KILFE18TopoOrder        []string
	KILFE18RootMapping      map[string]string
	KILFE18RootOrder        []string
	KILFE18RefCounts        map[string]int
	KILFE18InputNodes       int
	KILFE18InputEdges       int
	KILFE18UniqueNodes      int
	KILFE18MergedNodes      int
	KILFE18SavedOpsEstimate int
	KILFE18WorkUnits        int
}

// KILFE18compiler holds per-call state. It is never shared between calls, so
// KILFE18CompileDAG has no global mutable state and is safe to call
// concurrently with immutable inputs.
type KILFE18compiler struct {
	KILFE18limits  KILFE18CompileLimits
	KILFE18work    int
	KILFE18keyToID map[string]string
	KILFE18nodes   []KILFE18PlanNode
	KILFE18roots   map[string]string
}

// KILFE18validLabel reports whether s is a non-empty, control-character-free
// identifier. The string is not trimmed: exact caller identity is preserved.
func KILFE18validLabel(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b == 0x7f {
			return false
		}
	}
	return true
}

// KILFE18validUnit reports whether unit is empty or a valid label.
func KILFE18validUnit(unit string) bool {
	if unit == "" {
		return true
	}
	return KILFE18validLabel(unit)
}

// KILFE18validValueType reports whether t is one of the declared value types.
func KILFE18validValueType(t KILFE18ValueType) bool {
	switch t {
	case KILFE18ValueTypeFloat64, KILFE18ValueTypeInt64, KILFE18ValueTypeBool:
		return true
	}
	return false
}

// KILFE18spend consumes n units of the checked work budget.
func (c *KILFE18compiler) KILFE18spend(n int) error {
	if n < 0 || c.KILFE18limits.KILFE18MaxWork <= 0 || n > c.KILFE18limits.KILFE18MaxWork || c.KILFE18work > c.KILFE18limits.KILFE18MaxWork-n {
		return fmt.Errorf("kilfe18: work limit %d exceeded", c.KILFE18limits.KILFE18MaxWork)
	}
	c.KILFE18work += n
	return nil
}

// KILFE18writeKeyString writes one unambiguous length-prefixed key component.
func KILFE18writeKeyString(b *strings.Builder, s string) {
	b.WriteString(strconv.Itoa(len(s)))
	b.WriteByte(':')
	b.WriteString(s)
	b.WriteByte(';')
}

// KILFE18nodeKey builds the exact structural identity of one node: opcode,
// version, value type, parameter bits, unit and ordered canonical child IDs.
// Length prefixes make the encoding injective, so distinct node shapes can
// never collide by string concatenation. No normalisation or algebra is
// applied.
func KILFE18nodeKey(opcode string, version int, typ KILFE18ValueType, paramBits uint64, unit string, children []string) string {
	var b strings.Builder
	KILFE18writeKeyString(&b, opcode)
	KILFE18writeKeyString(&b, strconv.Itoa(version))
	KILFE18writeKeyString(&b, string(typ))
	KILFE18writeKeyString(&b, strconv.FormatUint(paramBits, 10))
	KILFE18writeKeyString(&b, unit)
	KILFE18writeKeyString(&b, strconv.Itoa(len(children)))
	for _, child := range children {
		KILFE18writeKeyString(&b, child)
	}
	return b.String()
}

// KILFE18CompileDAG interns structurally identical nodes across a batch of
// typed factor trees into one canonical DAG plan. Trees are processed in
// sorted root ID order, so the result is independent of the input slice order.
// Inputs are only read and never mutated. The returned plan owns fresh slices
// and maps; mutating it cannot affect the caller's trees or another compile.
// Any contract violation (bad child reference, duplicate root ID, duplicate
// node ID, cycle, orphan, invalid opcode/version/type, or exceeded limit)
// returns an error and no partial plan.
func KILFE18CompileDAG(trees []KILFE18FactorTree, limits KILFE18CompileLimits) (*KILFE18DAGPlan, error) {
	if limits.KILFE18MaxNodes <= 0 || limits.KILFE18MaxEdges <= 0 || limits.KILFE18MaxWork <= 0 {
		return nil, fmt.Errorf("kilfe18: limits must be positive")
	}
	if len(trees) == 0 {
		return nil, fmt.Errorf("kilfe18: no factor trees supplied")
	}

	rootOrder := make([]string, 0, len(trees))
	seenRoots := make(map[string]struct{}, len(trees))
	treeByRoot := make(map[string]*KILFE18FactorTree, len(trees))
	totalNodes := 0
	totalEdges := 0
	for i := range trees {
		tree := &trees[i]
		if !KILFE18validLabel(tree.KILFE18RootID) {
			return nil, fmt.Errorf("kilfe18: tree has empty or malformed root id")
		}
		if _, dup := seenRoots[tree.KILFE18RootID]; dup {
			return nil, fmt.Errorf("kilfe18: duplicate root id %q", tree.KILFE18RootID)
		}
		seenRoots[tree.KILFE18RootID] = struct{}{}
		if len(tree.KILFE18Nodes) == 0 {
			return nil, fmt.Errorf("kilfe18: tree %q has no nodes", tree.KILFE18RootID)
		}
		if len(tree.KILFE18Nodes) > limits.KILFE18MaxNodes-totalNodes {
			return nil, fmt.Errorf("kilfe18: node limit %d exceeded", limits.KILFE18MaxNodes)
		}
		totalNodes += len(tree.KILFE18Nodes)
		for j := range tree.KILFE18Nodes {
			children := tree.KILFE18Nodes[j].KILFE18Children
			if len(children) > limits.KILFE18MaxEdges-totalEdges {
				return nil, fmt.Errorf("kilfe18: edge limit %d exceeded", limits.KILFE18MaxEdges)
			}
			totalEdges += len(children)
		}
		rootOrder = append(rootOrder, tree.KILFE18RootID)
		treeByRoot[tree.KILFE18RootID] = tree
	}
	sort.Strings(rootOrder)

	KILFE18c := &KILFE18compiler{
		KILFE18limits:  limits,
		KILFE18keyToID: make(map[string]string),
		KILFE18nodes:   make([]KILFE18PlanNode, 0, totalNodes),
		KILFE18roots:   make(map[string]string, len(trees)),
	}
	for _, rootID := range rootOrder {
		if err := KILFE18c.KILFE18compileTree(rootID, treeByRoot[rootID]); err != nil {
			return nil, err
		}
	}

	plan := &KILFE18DAGPlan{
		KILFE18Nodes:       KILFE18c.KILFE18nodes,
		KILFE18TopoOrder:   make([]string, 0, len(KILFE18c.KILFE18nodes)),
		KILFE18RootMapping: make(map[string]string, len(KILFE18c.KILFE18roots)),
		KILFE18RootOrder:   append([]string(nil), rootOrder...),
		KILFE18RefCounts:   make(map[string]int, len(KILFE18c.KILFE18nodes)),
		KILFE18InputNodes:  totalNodes,
		KILFE18InputEdges:  totalEdges,
		KILFE18UniqueNodes: len(KILFE18c.KILFE18nodes),
		KILFE18WorkUnits:   KILFE18c.KILFE18work,
	}
	for i := range plan.KILFE18Nodes {
		plan.KILFE18TopoOrder = append(plan.KILFE18TopoOrder, plan.KILFE18Nodes[i].KILFE18ID)
	}
	for rootID, canonicalID := range KILFE18c.KILFE18roots {
		plan.KILFE18RootMapping[rootID] = canonicalID
	}
	// Count incoming references from canonical parents.
	for i := range plan.KILFE18Nodes {
		node := &plan.KILFE18Nodes[i]
		for _, childID := range node.KILFE18Children {
			plan.KILFE18RefCounts[childID]++
		}
	}
	// Root references also count as incoming references.
	for _, rootID := range plan.KILFE18RootOrder {
		plan.KILFE18RefCounts[plan.KILFE18RootMapping[rootID]]++
	}
	plan.KILFE18MergedNodes = totalNodes - len(plan.KILFE18Nodes)
	plan.KILFE18SavedOpsEstimate = plan.KILFE18MergedNodes
	return plan, nil
}

// KILFE18compileTree validates one tree, checks for cycles and orphans, and
// intern/compiles its nodes bottom-up so children always receive canonical IDs
// before their parents.
func (c *KILFE18compiler) KILFE18compileTree(rootID string, tree *KILFE18FactorTree) error {
	local := make(map[string]*KILFE18FactorNode, len(tree.KILFE18Nodes))
	ids := make([]string, 0, len(tree.KILFE18Nodes))
	for i := range tree.KILFE18Nodes {
		node := &tree.KILFE18Nodes[i]
		if !KILFE18validLabel(node.KILFE18ID) {
			return fmt.Errorf("kilfe18: tree %q has empty or malformed node id", rootID)
		}
		if _, dup := local[node.KILFE18ID]; dup {
			return fmt.Errorf("kilfe18: tree %q has duplicate node id %q", rootID, node.KILFE18ID)
		}
		if !KILFE18validLabel(node.KILFE18Opcode) {
			return fmt.Errorf("kilfe18: tree %q node %q has empty or malformed opcode", rootID, node.KILFE18ID)
		}
		if node.KILFE18Version <= 0 {
			return fmt.Errorf("kilfe18: tree %q node %q has invalid version %d", rootID, node.KILFE18ID, node.KILFE18Version)
		}
		if !KILFE18validValueType(node.KILFE18Type) {
			return fmt.Errorf("kilfe18: tree %q node %q has invalid value type %q", rootID, node.KILFE18ID, node.KILFE18Type)
		}
		if !KILFE18validUnit(node.KILFE18Unit) {
			return fmt.Errorf("kilfe18: tree %q node %q has malformed unit", rootID, node.KILFE18ID)
		}
		local[node.KILFE18ID] = node
		ids = append(ids, node.KILFE18ID)
	}
	for _, id := range ids {
		node := local[id]
		for _, childID := range node.KILFE18Children {
			if !KILFE18validLabel(childID) {
				return fmt.Errorf("kilfe18: tree %q node %q has malformed child reference", rootID, id)
			}
			if _, ok := local[childID]; !ok {
				return fmt.Errorf("kilfe18: tree %q node %q references missing child %q", rootID, id, childID)
			}
		}
	}
	if _, ok := local[tree.KILFE18RootID]; !ok {
		return fmt.Errorf("kilfe18: tree %q root %q not found", rootID, tree.KILFE18RootID)
	}

	// Cycle and orphan validation via iterative-safe recursive colouring.
	color := make(map[string]uint8, len(local)) // 0 unvisited, 1 visiting, 2 done
	visited := 0
	var KILFE18visit func(id string) error
	KILFE18visit = func(id string) error {
		if err := c.KILFE18spend(1); err != nil {
			return err
		}
		switch color[id] {
		case 1:
			return fmt.Errorf("kilfe18: tree %q contains a cycle at node %q", rootID, id)
		case 2:
			return nil
		}
		color[id] = 1
		node := local[id]
		for _, childID := range node.KILFE18Children {
			if err := KILFE18visit(childID); err != nil {
				return err
			}
		}
		color[id] = 2
		visited++
		return nil
	}
	if err := KILFE18visit(tree.KILFE18RootID); err != nil {
		return err
	}
	if visited != len(local) {
		orphans := make([]string, 0)
		for _, id := range ids {
			if color[id] == 0 {
				orphans = append(orphans, id)
			}
		}
		sort.Strings(orphans)
		return fmt.Errorf("kilfe18: tree %q has orphan node %q", rootID, orphans[0])
	}

	// Bottom-up canonical interning. The memo table is keyed by local node ID
	// and the global table is keyed by exact structural identity, so only
	// structurally identical nodes merge.
	canonical := make(map[string]string, len(local))
	var KILFE18intern func(id string) (string, error)
	KILFE18intern = func(id string) (string, error) {
		if err := c.KILFE18spend(1); err != nil {
			return "", err
		}
		if canonicalID, ok := canonical[id]; ok {
			return canonicalID, nil
		}
		node := local[id]
		children := make([]string, len(node.KILFE18Children))
		for i, childID := range node.KILFE18Children {
			canonicalID, err := KILFE18intern(childID)
			if err != nil {
				return "", err
			}
			children[i] = canonicalID
		}
		key := KILFE18nodeKey(node.KILFE18Opcode, node.KILFE18Version, node.KILFE18Type, node.KILFE18ParamBits, node.KILFE18Unit, children)
		if canonicalID, ok := c.KILFE18keyToID[key]; ok {
			canonical[id] = canonicalID
			return canonicalID, nil
		}
		canonicalID := fmt.Sprintf("n%06d", len(c.KILFE18nodes)+1)
		c.KILFE18keyToID[key] = canonicalID
		c.KILFE18nodes = append(c.KILFE18nodes, KILFE18PlanNode{
			KILFE18ID:        canonicalID,
			KILFE18Opcode:    node.KILFE18Opcode,
			KILFE18Version:   node.KILFE18Version,
			KILFE18Type:      node.KILFE18Type,
			KILFE18Children:  children,
			KILFE18ParamBits: node.KILFE18ParamBits,
			KILFE18Unit:      node.KILFE18Unit,
		})
		canonical[id] = canonicalID
		return canonicalID, nil
	}
	rootCanonicalID, err := KILFE18intern(tree.KILFE18RootID)
	if err != nil {
		return err
	}
	c.KILFE18roots[rootID] = rootCanonicalID
	return nil
}
