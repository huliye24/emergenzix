# KIL-DAP v0 DA05: Golden Data Release and Independent Evidence Gate

Status: v0 offline gate, 2026-12-27. It integrates DNE grading intent and KDR
refinement at the metadata level; it does not ingest data, train models or
approve commercial rights.

## 1. Gate inputs

A candidate batch contains a frozen `batch_id`, `version`, caller-provided
rights status, and records with:

- unique `id`; SHA-256 `content_hash`
- `grade` in `S/A/B/C/D/UNKNOWN`
- `point_in_time_verified` (no future observation)
- `leakage_flag` (any suspected leakage rejects the batch)
- `evaluation_isolated`
- `rights_verified`
- `claimed_independent` plus an `independent_receipt` when independence is
  claimed

## 2. Decision

- `PASS`: all checks hold and no record was rejected.
- `REJECT`: leakage, forged/independent-evidence mismatch, duplicate IDs,
  invalid hash/grade, missing point-in-time or evaluation isolation.
- `HOLD`: rights not yet verified.

`build_manifest` records a deterministic batch hash and previous-version
rollback pointer. `rollback` returns an earlier manifest and refuses an unknown
or first version; it never fabricates a previous release.

## 3. Safety boundary

The gate works only on caller-supplied metadata. An actual release requires
verified rights/provenance, an immutable manifest, independent evaluation and
owner approval. A forged `independent_receipt` or a leakage flag is rejected,
not overridden by a high grade.

## 4. Verification

```bash
python3 -m unittest ops/kil_dap/test_release_gate.py
```

Tests cover PASS, forged evidence, leakage, rights HOLD, duplicates, manifest
determinism and rollback.
