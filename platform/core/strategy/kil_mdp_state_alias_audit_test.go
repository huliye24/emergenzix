package strategy

import "testing"

func TestKILMDP02AuditSameState(t *testing.T) {
	a := KILMDP02StateIdentity{Prefix: "S1", FactorPoolRev: 1, EvalData: "E1", KILMDP02Reward: &KILMDP02Reward{Value: 100}, GrammarVersion: "v1", RemainingBudget: 500, Phase: "run"}
	b := a
	if got := KILMDP02Audit(a, b); got != "OK" {
		t.Fatalf("expected OK, got %s", got)
	}
}

func TestKILMDP02AuditDifferentReward(t *testing.T) {
	a := KILMDP02StateIdentity{Prefix: "S1", FactorPoolRev: 1, EvalData: "E1", KILMDP02Reward: &KILMDP02Reward{Value: 100}, GrammarVersion: "v1", RemainingBudget: 500, Phase: "run"}
	b := a
	b.KILMDP02Reward = &KILMDP02Reward{Value: 200}
	if got := KILMDP02Audit(a, b); got != "ALIAS" {
		t.Fatalf("expected ALIAS for differing reward, got %s", got)
	}
}

func TestKILMDP02AuditDifferentBudget(t *testing.T) {
	a := KILMDP02StateIdentity{Prefix: "S1", FactorPoolRev: 1, EvalData: "E1", KILMDP02Reward: &KILMDP02Reward{Value: 100}, GrammarVersion: "v1", RemainingBudget: 500, Phase: "run"}
	b := a
	b.RemainingBudget = 250
	if got := KILMDP02Audit(a, b); got != "ALIAS" {
		t.Fatalf("expected ALIAS for differing budget, got %s", got)
	}
}

func TestKILMDP02AuditMissingEvalData(t *testing.T) {
	a := KILMDP02StateIdentity{Prefix: "S1", FactorPoolRev: 1, EvalData: "", KILMDP02Reward: &KILMDP02Reward{Value: 100}, GrammarVersion: "v1", RemainingBudget: 500, Phase: "run"}
	b := a
	if got := KILMDP02Audit(a, b); got != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN for missing eval data, got %s", got)
	}
}

func TestKILMDP02AuditMissingReward(t *testing.T) {
	a := KILMDP02StateIdentity{Prefix: "S1", FactorPoolRev: 1, EvalData: "E1", KILMDP02Reward: nil, GrammarVersion: "v1", RemainingBudget: 500, Phase: "run"}
	b := a
	if got := KILMDP02Audit(a, b); got != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN for missing reward, got %s", got)
	}
}

func TestKILMDP02AuditMissingPrefix(t *testing.T) {
	a := KILMDP02StateIdentity{Prefix: "", FactorPoolRev: 1, EvalData: "E1", KILMDP02Reward: &KILMDP02Reward{Value: 100}, GrammarVersion: "v1", RemainingBudget: 500, Phase: "run"}
	b := a
	if got := KILMDP02Audit(a, b); got != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN for missing prefix, got %s", got)
	}
}

func TestKILMDP02AuditMissingGrammar(t *testing.T) {
	a := KILMDP02StateIdentity{Prefix: "S1", FactorPoolRev: 1, EvalData: "E1", KILMDP02Reward: &KILMDP02Reward{Value: 100}, GrammarVersion: "", RemainingBudget: 500, Phase: "run"}
	b := a
	if got := KILMDP02Audit(a, b); got != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN for missing grammar, got %s", got)
	}
}
