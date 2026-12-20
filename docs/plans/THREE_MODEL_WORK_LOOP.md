# Three-Model Work Loop

Status: Active engineering protocol  
Scope: Emergenzix/Kairos Go platform (research/paper safe)  
Related: [Deep Engineering Program](DEEP_ENGINEERING_PROGRAM.md)

## 0. Latest operating order (amendment)

The architect issues the initial task. The normal loop order is:

```text
Architect issues initial task card
  -> Cloud DeepSeek V4 Pro planner/filter reduces it to ONE micro-task
     (hard cap: 2200 chars, one objective, 1-2 files, small diff)
  -> Controller validates the task before GLM sees it
  -> GLM-4.7-Flash + Codex implements the micro-task
  -> Devstral (French model) independently reviews
  -> review + diff + test output go to Cloud DeepSeek V4 Pro
  -> DeepSeek V4 Pro writes the next micro-task/plan for GLM
  -> GLM implements again
  -> repeat until accepted
  -> DeepSeek V4 Pro reports the final result and saves the engineering
```

Controller hard limits: builder timeout 8 minutes, at most 2 attempts,
oversized planner output is rejected, stale worktree paths in planner output
are normalized to the actual run worktree, no dirty-worktree carryover is
accepted, and every failure is recorded. GLM is never given the raw broad task.

The architect does not implement ordinary steps while the loop is running.
The architect's role is initial task definition, safety supervision, gate
checking and final arbitration. DeepSeek V4 Pro is the loop controller and
final reporting/saving agent.

## 1. Why three models

A single model writing and approving its own work is not independent
verification. A quality loop needs different capabilities at different points:

| Role | Model | Strength | Must not do |
|---|---|---|---|
| A — Architect/formal | Cloud DeepSeek V4 Pro (Claude Code) | long context, math, architecture, formal specs | self-approve its own implementation |
| B — Builder | GLM-4.7-Flash + Codex | scoped implementation, tool use, tests | change contract silently; touch live |
| C — Verifier | Devstral Small 2 24B | independent review, adversarial edge cases | edit implementation; approve merge |
| Architect | Cloud/DSH agent | task split, gate execution, adjudication, commit | delegate final risk authority to a model |

Devstral is a French Mistral model and is used as a reviewer, not a complex
coder. Claude Code + Devstral direct complex coding was tested and rejected for
this workflow because its base prompt exceeds the 30K local context.

## 2. Task board states

Every work package moves through:

```text
PROPOSED
  -> SPEC_READY
  -> IMPLEMENTING
  -> SELF_TESTED
  -> INDEPENDENT_REVIEW
  -> ARCHITECT_GATE
  -> ACCEPTED
  -> MERGED

Failure path:
  -> FIX_REQUIRED -> (max 2 retries) -> ESCALATED
```

No task may skip states. A failed state records evidence; it is not overwritten
or silently ignored.

## 3. Standard work loop

### Step 1 — Architect defines the package

The architect writes a task card containing:

```text
worktree + branch
allowed write paths
forbidden paths
contract / mathematical definition
acceptance criteria
required commands
explicit non-goals
```

### Step 2 — A clarifies the contract

Model A reviews the task card and, where applicable, writes:

```text
docs/specs/<domain>.md
platform/specs/<model>.tla
```

A may propose contract changes, but the architect owns the final contract.

### Step 3 — B implements

Model B works only in its assigned worktree and package. It writes code and
tests, runs the requested commands, and reports:

```text
changed files
commands executed
actual outputs
limitations
```

B may not:

```text
edit live/paper
commit
merge
change acceptance criteria
disable a failing test
replace a failing check with t.Skip
```

### Step 4 — Self-test

B must run:

```text
gofmt
go test ./...
go vet ./...
```

For formal packages, A or the architect runs TLA/TLC. For execution safety,
Docker runs with:

```text
--network none
--read-only
--cap-drop ALL
tmpfs /tmp with exec
source read-only
```

### Step 5 — C independent review

The reviewer receives:

```text
task contract
diff
test output
formal output if any
known limitations
```

C must answer with:

```text
VERDICT: PASS | FAIL
FINDINGS: numbered concrete issues
RATIONALE: short explanation
```

C may not edit code. C may only review; the implementer may not review its own
implementation as the final gate.

### Step 6 — Architect gate

The architect independently runs the required commands and checks:

```text
[ ] diff only touches allowed paths
[ ] contract and invariants covered
[ ] no TODO/Skip/hidden bypass
[ ] architecture import gate passes
[ ] unit + property + race/fuzz tests pass where applicable
[ ] TLC passes where applicable
[ ] Docker isolated tests pass
[ ] no secrets, no live keys, no live state
[ ] independent review is PASS
[ ] reproducibility manifest recorded
```

If any gate fails, the task returns to FIX_REQUIRED.

### Step 7 — Commit and merge

Only the architect commits or merges, after all gates pass. The commit message
names the contract and the verification evidence.

## 4. Fix loop and escalation

```text
attempt 1: B or A fixes; C re-reviews; architect re-runs gates
attempt 2: same
attempt 3: still failing -> ESCALATED to architect/human
```

Escalation is mandatory when:

```text
same failure repeats
the model changes the test instead of the implementation
the model proposes widening a risk limit
the model produces invalid TLA+ repeatedly
the model cannot run the required gate
```

No iterative loop may continue indefinitely. Each attempt consumes one of the
two fix cycles and must preserve the failure evidence.

## 5. Model boundaries

### Cloud DeepSeek V4 Pro (A)

Use for:

```text
architecture decisions
mathematical definitions
TLA+ / formal state machines
complex cross-package design
adjudication when B and C disagree
```

May implement critical core code, but then C must review and the architect must
run the gate.

### GLM-4.7-Flash through Codex (B)

Use for:

```text
bounded package implementation
tests
new files under an explicit contract
routine integration
```

Do not use for:

```text
formal TLA+ proof without architect/TLC validation
unbounded repository-wide changes
self-approval
live execution
```

### Devstral Small 2 (C)

Use for:

```text
independent code review
edge-case and failure-mode review
contract consistency checks
red-team review of tests
```

Do not use for:

```text
complex autonomous coding in Claude Code with 30K context
editing implementation
final merge approval
```

## 6. Quality gates

Every accepted package records:

```text
commit hash
task card
contract version
test command and output hash
TLC model and bounds
Docker run command and result
independent review verdict
fix attempts and resolutions
```

## 7. Wave 1 decomposition

W1 must not be one monolithic prompt. Use this loop:

```text
W1a — RISK_KERNEL.md + property tests
  A: mathematical specification
  B: Go property tests / alignment
  C: independent review
  Architect: go test + Docker

W1b — RiskKernel.tla + TLC
  A: TLA+ model and bounds
  B: review/bridge to Go properties
  C: independent formal review
  Architect: TLC run and traceability

W1c — traceability matrix + CI
  B: implementation of CI test commands
  A: formal traceability audit
  C: review
  Architect: Docker acceptance
```

W1 is complete only when W1a, W1b and W1c are separately accepted.

## 8. Definition of done for the loop

The loop is effective only if:

```text
a model's self-report is never the final evidence
a failing test cannot be merged to main
a model cannot approve its own work
a risk limit cannot be widened to make a test pass
a reviewer cannot silently edit the implementation
every accepted result is reproducible
the next engineer can inspect the history and rerun the gates
```

## 9. Current baseline

```text
W0 architecture gate: accepted and merged
W1 risk formal package: not complete
Devstral direct complex coding: tested and rejected
Codex + GLM routine coding: validated
Cloud DeepSeek V4 Pro long-context work: validated
```

## 10. First action

Start W1a with this loop:

```text
A — write/confirm RISK_KERNEL.md and invariant list
B — add property tests and align existing tests
C — independent review
Architect — run Docker and decide
```

Do not execute W1b until W1a is accepted.
