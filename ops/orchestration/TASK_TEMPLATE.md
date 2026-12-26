# Task card template

```text
ID:
System:
Title:
Role:
Priority:
Dependencies:
Status:

Objective:
Original issue / prior evidence / gap:
Delivery class (asset or necessary infrastructure):
Asset output + ID/version/schema OR blocked asset + failure reproducer:
Source / allowed use / cutoff / dependencies / UNKNOWN and HOLD reasons:
Frozen baseline + expected, valid, failed, unknown and no-fill counts where applicable:
Compute/time budget + stop condition:
Independent check + candidate tree + receipt + reusable failure record:
Allowed files:
Forbidden:
Acceptance commands/evidence:
Resource:
Worktree:
Max attempts:
Blocked reason:
```

Rules:

- apply the [data-first admission review](../../docs/DATA_FEEDBACK_LOOP.md) before allocating resources;
- specify an asset deliverable or the infrastructure failure blocking a named asset;
- keep previous evidence and repair budgets, and hold unverified uses;
- one objective and one acceptance result;
- one writer per file;
- no live API keys, no live order endpoints;
- no automatic merge;
- update the board only after verifier/ARCH review.
