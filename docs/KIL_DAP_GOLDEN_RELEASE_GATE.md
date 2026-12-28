# KIL-DAP DA05: Golden Data Release and Independent Evidence Gate

Status: offline metadata only. Actual candidate, rights, provenance, independent
receipt authentication, leakage review, release and owner authorization remain
HOLD. This gate neither ingests data nor trains models nor publishes anything.

## Inputs and decisions

- Nonempty batch, unique bounded opaque IDs (ASCII token, never free text), content digests and independent receipt references.
- Golden eligibility is **S only**; A may be regular training data under other
  gates but is not golden. B/C/D/UNKNOWN cannot pass.
- Exact booleans: point-in-time, evaluation isolation, independence and record
  rights must be true; leakage must be false.
- Batch rights denied/revoked reject, unverified holds. Any rejection takes
  precedence over HOLD; no partially accepted IDs. Reasons use record ordinals, not caller text.
- Each independent receipt is a SHA-256 reference to a separately supplied
  caller-verified index entry, bound to the exact batch/record/version/content.
  A reference alone, even a syntactically valid digest, is insufficient.
  The caller must authenticate the external evidence. The gate verifies binding,
  not the truth of an assertion or legitimacy of a review.

`evaluate_release(batch, verified_receipts)` returns an offline metadata decision.
Omitting the index fails closed. `receipt_binding` defines the expected binding;
it is not an evidence issuer. Synthetic tests construct fixtures only.
`build_manifest` recomputes the decision against both exact inputs and rejects
a mismatched decision. Manifest hashes cover the candidate and evidence digests,
status, IDs, reasons and previous-version/hash pointer. v0 unbound manifests
are not silently accepted as v1. Rollback validates a complete ordered chain of
unique PASS versions, strict schema/keys/decision shape and exact predecessor hashes before returning a deep copy. Self-hash alone is insufficient.
The caller must independently authenticate archived chain roots and receipts:
hashes alone do not stop a malicious rewrite of an entire archive. Audit writes
use a new path only, refuse overwrite, and do not publish.

## Verification

```bash
python3 -m unittest ops/kil_dap/test_release_gate.py
```

Synthetic tests cover empty, non-golden, malformed booleans, duplicates,
fabricated/mismatched receipts and decisions, leakage with rights HOLD,
explicit denial, deterministic manifest, wrong links/ordering/duplicates and
immutable writes. Real candidate batch acceptance remains HOLD.
