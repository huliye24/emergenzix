package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// KILFE18TestLimits returns generous deterministic test limits.
func KILFE18TestLimits() KILFE18CompileLimits {
	return KILFE18CompileLimits{
		KILFE18MaxNodes: 100,
		KILFE18MaxEdges: 200,
		KILFE18MaxWork:  2000,
	}
}

// KILFE18TestNode is a compact test-side node constructor.
func KILFE18TestNode(id, opcode string, version int, typ KILFE18ValueType, children []string, paramBits uint64, unit string) KILFE18FactorNode {
	return KILFE18FactorNode{
		KILFE18ID:        id,
		KILFE18Opcode:    opcode,
		KILFE18Version:   version,
		KILFE18Type:      typ,
		KILFE18Children:  children,
		KILFE18ParamBits: paramBits,
		KILFE18Unit:      unit,
	}
}

// KILFE18TestSharedTrees builds two parents that each contain an identical
// lag(close, 1) -> rolling mean subtree, plus a distinct parent root opcode.
func KILFE18TestSharedTrees() []KILFE18FactorTree {
	KILFE18makeTree := func(rootID, prefix, rootOpcode string) KILFE18FactorTree {
		nodes := []KILFE18FactorNode{
			KILFE18TestNode(prefix+"close", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "close"),
			KILFE18TestNode(prefix+"lag", "lag", 1, KILFE18ValueTypeFloat64, []string{prefix + "close"}, 1, "bars"),
			KILFE18TestNode(prefix+"roll", "roll_mean", 1, KILFE18ValueTypeFloat64, []string{prefix + "lag"}, 3, "bars"),
			KILFE18TestNode(rootID, rootOpcode, 1, KILFE18ValueTypeFloat64, []string{prefix + "lag", prefix + "roll"}, 0, ""),
		}
		return KILFE18FactorTree{KILFE18RootID: rootID, KILFE18Nodes: nodes}
	}
	return []KILFE18FactorTree{
		KILFE18makeTree("factor_a", "a_", "add"),
		KILFE18makeTree("factor_b", "b_", "mul"),
	}
}

// KILFE18TestPlanNodeByID finds a plan node by canonical ID.
func KILFE18TestPlanNodeByID(plan *KILFE18DAGPlan, id string) KILFE18PlanNode {
	for i := range plan.KILFE18Nodes {
		if plan.KILFE18Nodes[i].KILFE18ID == id {
			return plan.KILFE18Nodes[i]
		}
	}
	return KILFE18PlanNode{}
}

// TestKILFE18RepeatedLagRollingSubtreesAcrossParents exercises interning of
// repeated lag and rolling subtrees shared by distinct parent roots.
func TestKILFE18RepeatedLagRollingSubtreesAcrossParents(t *testing.T) {
	plan, err := KILFE18CompileDAG(KILFE18TestSharedTrees(), KILFE18TestLimits())
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	if plan.KILFE18InputNodes != 8 || plan.KILFE18InputEdges != 8 {
		t.Fatalf("unexpected input counts nodes=%d edges=%d", plan.KILFE18InputNodes, plan.KILFE18InputEdges)
	}
	if plan.KILFE18UniqueNodes != 5 {
		t.Fatalf("expected 5 unique nodes, got %d", plan.KILFE18UniqueNodes)
	}
	if plan.KILFE18MergedNodes != 3 || plan.KILFE18SavedOpsEstimate != 3 {
		t.Fatalf("expected 3 merged nodes/saved estimate, got merged=%d saved=%d", plan.KILFE18MergedNodes, plan.KILFE18SavedOpsEstimate)
	}
	if !reflect.DeepEqual(plan.KILFE18RootOrder, []string{"factor_a", "factor_b"}) {
		t.Fatalf("unexpected root order: %v", plan.KILFE18RootOrder)
	}
	rootA, okA := plan.KILFE18RootMapping["factor_a"]
	rootB, okB := plan.KILFE18RootMapping["factor_b"]
	if !okA || !okB || rootA == "" || rootB == "" || rootA == rootB {
		t.Fatalf("expected distinct mapped roots, got %q and %q", rootA, rootB)
	}
	nodeA := KILFE18TestPlanNodeByID(plan, rootA)
	nodeB := KILFE18TestPlanNodeByID(plan, rootB)
	if nodeA.KILFE18Opcode != "add" || nodeB.KILFE18Opcode != "mul" {
		t.Fatalf("unexpected root opcodes: %q and %q", nodeA.KILFE18Opcode, nodeB.KILFE18Opcode)
	}
	if len(nodeA.KILFE18Children) != 2 || len(nodeB.KILFE18Children) != 2 {
		t.Fatalf("expected two children for each parent root")
	}
	lagID := nodeA.KILFE18Children[0]
	rollID := nodeA.KILFE18Children[1]
	if nodeB.KILFE18Children[0] != lagID || nodeB.KILFE18Children[1] != rollID {
		t.Fatalf("expected both parents to reference the same canonical lag and roll children, got %v vs %v", nodeA.KILFE18Children, nodeB.KILFE18Children)
	}
	rollNode := KILFE18TestPlanNodeByID(plan, rollID)
	if len(rollNode.KILFE18Children) != 1 || rollNode.KILFE18Children[0] != lagID {
		t.Fatalf("expected roll node to reference canonical lag node, got %v", rollNode.KILFE18Children)
	}
	if plan.KILFE18RefCounts[lagID] != 3 {
		t.Fatalf("expected lag refcount 3 (roll, add, mul), got %d", plan.KILFE18RefCounts[lagID])
	}
	if plan.KILFE18RefCounts[rollID] != 2 {
		t.Fatalf("expected roll refcount 2 (add, mul), got %d", plan.KILFE18RefCounts[rollID])
	}
	if plan.KILFE18RefCounts[rootA] != 1 || plan.KILFE18RefCounts[rootB] != 1 {
		t.Fatalf("expected root refcounts of 1, got %d and %d", plan.KILFE18RefCounts[rootA], plan.KILFE18RefCounts[rootB])
	}
	// Verify a stable topological order: every child precedes its parent.
	positions := make(map[string]int, len(plan.KILFE18TopoOrder))
	for i, id := range plan.KILFE18TopoOrder {
		positions[id] = i
	}
	if len(plan.KILFE18TopoOrder) != len(plan.KILFE18Nodes) {
		t.Fatalf("topological order length %d != node count %d", len(plan.KILFE18TopoOrder), len(plan.KILFE18Nodes))
	}
	for i := range plan.KILFE18Nodes {
		node := plan.KILFE18Nodes[i]
		parentPos, ok := positions[node.KILFE18ID]
		if !ok {
			t.Fatalf("node %q missing from topological order", node.KILFE18ID)
		}
		for _, child := range node.KILFE18Children {
			childPos, ok := positions[child]
			if !ok || childPos >= parentPos {
				t.Fatalf("child %q does not precede parent %q in topological order", child, node.KILFE18ID)
			}
		}
	}
}

// TestKILFE18SameOpcodeDifferentLagOrUnitNotMerged verifies that parameter
// bits and unit strings are part of exact node identity.
func TestKILFE18SameOpcodeDifferentLagOrUnitNotMerged(t *testing.T) {
	KILFE18make := func(rootID, prefix, opcode string, bits uint64, unit string) KILFE18FactorTree {
		nodes := []KILFE18FactorNode{
			KILFE18TestNode(prefix+"close", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "close"),
			KILFE18TestNode(rootID, opcode, 1, KILFE18ValueTypeFloat64, []string{prefix + "close"}, bits, unit),
		}
		return KILFE18FactorTree{KILFE18RootID: rootID, KILFE18Nodes: nodes}
	}
	trees := []KILFE18FactorTree{
		KILFE18make("lag_1", "a_", "lag", 1, "bars"),
		KILFE18make("lag_2", "b_", "lag", 2, "bars"),
		KILFE18make("lag_1_dup", "c_", "lag", 1, "bars"),
		KILFE18make("shift_seconds", "d_", "shift", 5, "seconds"),
		KILFE18make("shift_samples", "e_", "shift", 5, "samples"),
		KILFE18make("shift_seconds_dup", "f_", "shift", 5, "seconds"),
	}
	plan, err := KILFE18CompileDAG(trees, KILFE18TestLimits())
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	if plan.KILFE18InputNodes != 12 {
		t.Fatalf("expected 12 input nodes, got %d", plan.KILFE18InputNodes)
	}
	// Unique: shared source, lag(1), lag(2), shift(seconds), shift(samples).
	if plan.KILFE18UniqueNodes != 5 {
		t.Fatalf("expected 5 unique nodes, got %d", plan.KILFE18UniqueNodes)
	}
	mapping := plan.KILFE18RootMapping
	if mapping["lag_1"] == mapping["lag_2"] {
		t.Fatalf("different lag lengths must not merge")
	}
	if mapping["lag_1"] != mapping["lag_1_dup"] {
		t.Fatalf("identical lag nodes must merge")
	}
	if mapping["shift_seconds"] == mapping["shift_samples"] {
		t.Fatalf("different units must not merge")
	}
	if mapping["shift_seconds"] != mapping["shift_seconds_dup"] {
		t.Fatalf("identical shift nodes must merge")
	}
	if plan.KILFE18RefCounts[mapping["lag_1"]] != 2 {
		t.Fatalf("expected canonical lag_1 to have two root references, got %d", plan.KILFE18RefCounts[mapping["lag_1"]])
	}
}

// TestKILFE18NoUnsafeFloatReordering verifies that commutative argument
// swaps, associative regrouping and distinct float parameter bits are never
// merged, while exact bit-identical constants still merge.
func TestKILFE18NoUnsafeFloatReordering(t *testing.T) {
	bits01 := math.Float64bits(0.1)
	bits02 := math.Float64bits(0.2)
	bits03 := math.Float64bits(0.3)
	swapAB := KILFE18FactorTree{
		KILFE18RootID: "swap_ab",
		KILFE18Nodes: []KILFE18FactorNode{
			KILFE18TestNode("a01", "const", 1, KILFE18ValueTypeFloat64, nil, bits01, ""),
			KILFE18TestNode("a02", "const", 1, KILFE18ValueTypeFloat64, nil, bits02, ""),
			KILFE18TestNode("swap_ab", "add", 1, KILFE18ValueTypeFloat64, []string{"a01", "a02"}, 0, ""),
		},
	}
	swapBA := KILFE18FactorTree{
		KILFE18RootID: "swap_ba",
		KILFE18Nodes: []KILFE18FactorNode{
			KILFE18TestNode("b01", "const", 1, KILFE18ValueTypeFloat64, nil, bits01, ""),
			KILFE18TestNode("b02", "const", 1, KILFE18ValueTypeFloat64, nil, bits02, ""),
			KILFE18TestNode("swap_ba", "add", 1, KILFE18ValueTypeFloat64, []string{"b02", "b01"}, 0, ""),
		},
	}
	assocLeft := KILFE18FactorTree{
		KILFE18RootID: "assoc_left",
		KILFE18Nodes: []KILFE18FactorNode{
			KILFE18TestNode("l01", "const", 1, KILFE18ValueTypeFloat64, nil, bits01, ""),
			KILFE18TestNode("l02", "const", 1, KILFE18ValueTypeFloat64, nil, bits02, ""),
			KILFE18TestNode("l03", "const", 1, KILFE18ValueTypeFloat64, nil, bits03, ""),
			KILFE18TestNode("linner", "add", 1, KILFE18ValueTypeFloat64, []string{"l01", "l02"}, 0, ""),
			KILFE18TestNode("assoc_left", "add", 1, KILFE18ValueTypeFloat64, []string{"linner", "l03"}, 0, ""),
		},
	}
	assocRight := KILFE18FactorTree{
		KILFE18RootID: "assoc_right",
		KILFE18Nodes: []KILFE18FactorNode{
			KILFE18TestNode("r01", "const", 1, KILFE18ValueTypeFloat64, nil, bits01, ""),
			KILFE18TestNode("r02", "const", 1, KILFE18ValueTypeFloat64, nil, bits02, ""),
			KILFE18TestNode("r03", "const", 1, KILFE18ValueTypeFloat64, nil, bits03, ""),
			KILFE18TestNode("rinner", "add", 1, KILFE18ValueTypeFloat64, []string{"r02", "r03"}, 0, ""),
			KILFE18TestNode("assoc_right", "add", 1, KILFE18ValueTypeFloat64, []string{"r01", "rinner"}, 0, ""),
		},
	}
	const03 := KILFE18FactorTree{
		KILFE18RootID: "const_03",
		KILFE18Nodes: []KILFE18FactorNode{
			KILFE18TestNode("const_03", "const", 1, KILFE18ValueTypeFloat64, nil, bits03, ""),
		},
	}
	const03Dup := KILFE18FactorTree{
		KILFE18RootID: "const_03_dup",
		KILFE18Nodes: []KILFE18FactorNode{
			KILFE18TestNode("const_03_dup", "const", 1, KILFE18ValueTypeFloat64, nil, bits03, ""),
		},
	}
	trees := []KILFE18FactorTree{swapAB, swapBA, assocLeft, assocRight, const03, const03Dup}
	plan, err := KILFE18CompileDAG(trees, KILFE18TestLimits())
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	if plan.KILFE18InputNodes != 18 {
		t.Fatalf("expected 18 input nodes, got %d", plan.KILFE18InputNodes)
	}
	// Unique: constants 0.1/0.2/0.3, add(0.1,0.2), add(0.2,0.1),
	// add(add(0.1,0.2),0.3), add(0.2,0.3), add(0.1,add(0.2,0.3)).
	if plan.KILFE18UniqueNodes != 8 {
		t.Fatalf("expected 8 unique nodes, got %d", plan.KILFE18UniqueNodes)
	}
	mapping := plan.KILFE18RootMapping
	if mapping["swap_ab"] == mapping["swap_ba"] {
		t.Fatalf("commutatively reordered add nodes must not merge")
	}
	if mapping["assoc_left"] == mapping["assoc_right"] {
		t.Fatalf("associatively regrouped add nodes must not merge")
	}
	if mapping["const_03"] != mapping["const_03_dup"] {
		t.Fatalf("bit-identical constants must merge")
	}
	if mapping["const_03"] == mapping["swap_ab"] {
		t.Fatalf("constant and add nodes must not merge")
	}
	nodeAB := KILFE18TestPlanNodeByID(plan, mapping["swap_ab"])
	nodeBA := KILFE18TestPlanNodeByID(plan, mapping["swap_ba"])
	if len(nodeAB.KILFE18Children) != 2 || len(nodeBA.KILFE18Children) != 2 {
		t.Fatalf("expected two children on each add node")
	}
	if nodeAB.KILFE18Children[0] == nodeBA.KILFE18Children[0] || nodeAB.KILFE18Children[1] == nodeBA.KILFE18Children[1] {
		t.Fatalf("ordered child IDs must be preserved without reordering")
	}
	nodeLeft := KILFE18TestPlanNodeByID(plan, mapping["assoc_left"])
	nodeRight := KILFE18TestPlanNodeByID(plan, mapping["assoc_right"])
	if nodeLeft.KILFE18Children[0] != mapping["swap_ab"] {
		t.Fatalf("expected left-inner add(0.1,0.2) to be shared with swap_ab")
	}
	if nodeRight.KILFE18Children[0] != nodeAB.KILFE18Children[0] {
		t.Fatalf("expected right-assoc left operand to be shared constant 0.1")
	}
	if nodeRight.KILFE18Children[1] == nodeLeft.KILFE18Children[0] {
		t.Fatalf("associative regrouping must not be merged")
	}
	constNode := KILFE18TestPlanNodeByID(plan, mapping["const_03"])
	if constNode.KILFE18ParamBits != bits03 {
		t.Fatalf("constant bits not preserved: got %d want %d", constNode.KILFE18ParamBits, bits03)
	}
}

// TestKILFE18RejectsInvalidContracts covers missing child references, unique
// root enforcement, cycles, orphans, malformed nodes and work/cardinality caps.
func TestKILFE18RejectsInvalidContracts(t *testing.T) {
	KILFE18validTree := func(rootID string) KILFE18FactorTree {
		return KILFE18FactorTree{
			KILFE18RootID: rootID,
			KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode(rootID, "source", 1, KILFE18ValueTypeFloat64, nil, 0, "close"),
			},
		}
	}
	KILFE18limitsWith := func(nodes, edges, work int) KILFE18CompileLimits {
		return KILFE18CompileLimits{KILFE18MaxNodes: nodes, KILFE18MaxEdges: edges, KILFE18MaxWork: work}
	}
	cases := []struct {
		KILFE18name   string
		KILFE18trees  []KILFE18FactorTree
		KILFE18limits KILFE18CompileLimits
		KILFE18want   string
	}{
		{
			KILFE18name: "two_node_cycle",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "a", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", "add", 1, KILFE18ValueTypeFloat64, []string{"b"}, 0, ""),
				KILFE18TestNode("b", "add", 1, KILFE18ValueTypeFloat64, []string{"a"}, 0, ""),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "cycle",
		},
		{
			KILFE18name: "self_cycle",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "a", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", "neg", 1, KILFE18ValueTypeFloat64, []string{"a"}, 0, ""),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "cycle",
		},
		{
			KILFE18name: "missing_child",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "r", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("r", "add", 1, KILFE18ValueTypeFloat64, []string{"missing"}, 0, ""),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "missing child",
		},
		{
			KILFE18name: "duplicate_root",
			KILFE18trees: []KILFE18FactorTree{
				KILFE18validTree("dup"),
				KILFE18validTree("dup"),
			},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "duplicate root",
		},
		{
			KILFE18name: "duplicate_node",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "a", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", "source", 1, KILFE18ValueTypeFloat64, nil, 0, ""),
				KILFE18TestNode("a", "source", 1, KILFE18ValueTypeFloat64, nil, 0, ""),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "duplicate node",
		},
		{
			KILFE18name: "orphan",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "root", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("root", "add", 1, KILFE18ValueTypeFloat64, []string{"a"}, 0, ""),
				KILFE18TestNode("a", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "close"),
				KILFE18TestNode("b", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "open"),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "orphan",
		},
		{
			KILFE18name:   "empty_root_id",
			KILFE18trees:  []KILFE18FactorTree{{KILFE18RootID: "", KILFE18Nodes: KILFE18validTree("x").KILFE18Nodes}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "root id",
		},
		{
			KILFE18name:   "malformed_root_id",
			KILFE18trees:  []KILFE18FactorTree{{KILFE18RootID: "bad\nroot", KILFE18Nodes: KILFE18validTree("x").KILFE18Nodes}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "root id",
		},
		{
			KILFE18name:   "no_nodes",
			KILFE18trees:  []KILFE18FactorTree{{KILFE18RootID: "r", KILFE18Nodes: nil}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "no nodes",
		},
		{
			KILFE18name:   "no_trees",
			KILFE18trees:  nil,
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "no factor trees",
		},
		{
			KILFE18name: "root_not_found",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "r", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "close"),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "not found",
		},
		{
			KILFE18name: "empty_opcode",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "a", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", " ", 1, KILFE18ValueTypeFloat64, nil, 0, ""),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "opcode",
		},
		{
			KILFE18name: "bad_version",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "a", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", "source", 0, KILFE18ValueTypeFloat64, nil, 0, ""),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "version",
		},
		{
			KILFE18name: "bad_type",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "a", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", "source", 1, KILFE18ValueType("decimal"), nil, 0, ""),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "value type",
		},
		{
			KILFE18name: "malformed_unit",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "a", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("a", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "bad\nunit"),
			}}},
			KILFE18limits: KILFE18TestLimits(),
			KILFE18want:   "unit",
		},
		{
			KILFE18name: "node_limit",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "r", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("r", "neg", 1, KILFE18ValueTypeFloat64, []string{"a"}, 0, ""),
				KILFE18TestNode("a", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "close"),
			}}},
			KILFE18limits: KILFE18limitsWith(1, 200, 2000),
			KILFE18want:   "node limit",
		},
		{
			KILFE18name: "edge_limit",
			KILFE18trees: []KILFE18FactorTree{{KILFE18RootID: "r", KILFE18Nodes: []KILFE18FactorNode{
				KILFE18TestNode("r", "add", 1, KILFE18ValueTypeFloat64, []string{"a", "b"}, 0, ""),
				KILFE18TestNode("a", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "close"),
				KILFE18TestNode("b", "source", 1, KILFE18ValueTypeFloat64, nil, 0, "open"),
			}}},
			KILFE18limits: KILFE18limitsWith(100, 1, 2000),
			KILFE18want:   "edge limit",
		},
		{
			KILFE18name:   "work_limit",
			KILFE18trees:  []KILFE18FactorTree{KILFE18validTree("r")},
			KILFE18limits: KILFE18limitsWith(100, 200, 1),
			KILFE18want:   "work limit",
		},
		{
			KILFE18name:   "invalid_limits",
			KILFE18trees:  []KILFE18FactorTree{KILFE18validTree("r")},
			KILFE18limits: KILFE18limitsWith(0, 200, 2000),
			KILFE18want:   "limits",
		},
	}
	for _, tc := range cases {
		t.Run(tc.KILFE18name, func(t *testing.T) {
			plan, err := KILFE18CompileDAG(tc.KILFE18trees, tc.KILFE18limits)
			if err == nil {
				t.Fatalf("expected error containing %q, got plan with %d nodes", tc.KILFE18want, len(plan.KILFE18Nodes))
			}
			if plan != nil {
				t.Fatalf("expected nil plan on error")
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.KILFE18want)) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.KILFE18want)
			}
		})
	}
}

// TestKILFE18DeterministicAndNoAlias verifies order-independent output,
// deterministic replay, immutable inputs and non-aliasing output structures.
func TestKILFE18DeterministicAndNoAlias(t *testing.T) {
	limits := KILFE18TestLimits()
	treesAB := KILFE18TestSharedTrees()
	treesBA := KILFE18TestSharedTrees()
	treesBA[0], treesBA[1] = treesBA[1], treesBA[0]

	planAB, err := KILFE18CompileDAG(treesAB, limits)
	if err != nil {
		t.Fatalf("compile AB failed: %v", err)
	}
	planBA, err := KILFE18CompileDAG(treesBA, limits)
	if err != nil {
		t.Fatalf("compile BA failed: %v", err)
	}
	if !reflect.DeepEqual(planAB, planBA) {
		t.Fatalf("compile output depends on input tree order")
	}
	expected, err := KILFE18CompileDAG(KILFE18TestSharedTrees(), limits)
	if err != nil {
		t.Fatalf("compile expected failed: %v", err)
	}
	if !reflect.DeepEqual(planAB, expected) {
		t.Fatalf("repeated compile is not deterministic")
	}

	// Mutating the caller input after compilation must not change the plan.
	treesAB[0].KILFE18Nodes[0].KILFE18Opcode = "mutated"
	treesAB[0].KILFE18Nodes[1].KILFE18Children[0] = "mutated_child"
	treesAB[0].KILFE18RootID = "mutated_root"
	if !reflect.DeepEqual(planAB, expected) {
		t.Fatalf("plan aliases caller input")
	}

	// Mutating one plan node's children must not alter another compile or any
	// other plan node, because each plan owns fresh child slices.
	mutated := false
	for i := range planAB.KILFE18Nodes {
		if len(planAB.KILFE18Nodes[i].KILFE18Children) > 0 {
			planAB.KILFE18Nodes[i].KILFE18Children[0] = "mutated_plan_child"
			mutated = true
			break
		}
	}
	if !mutated {
		t.Fatalf("test setup found no plan node with children")
	}
	fresh, err := KILFE18CompileDAG(KILFE18TestSharedTrees(), limits)
	if err != nil {
		t.Fatalf("fresh compile failed: %v", err)
	}
	if !reflect.DeepEqual(fresh, expected) {
		t.Fatalf("mutating a returned plan affected another compile")
	}
	// Root mapping maps must be independent between compiles.
	planAB.KILFE18RootMapping["factor_a"] = "tampered"
	if planBA.KILFE18RootMapping["factor_a"] == "tampered" {
		t.Fatalf("root mapping maps alias across compiles")
	}
}
