# KIL-DAP v0 DA02: Data Asset Catalog and Substitutability Audit

Status: v0 metadata contract + sanitized catalog tool, 2026-12-27. It reuses
RDAP asset/version/hash identity; it is not a second asset protocol.

## 1. Catalog contract

Each asset record has:

| Field | Meaning |
|---|---|
| `asset_id` | Stable canonical ID |
| `source` | Public source/protocol reference, no credentials |
| `available_at` | Time the asset became available (caller supplied) |
| `version` | Immutable asset version |
| `content_hash` | SHA-256 of the content or canonical manifest |
| `rights` | Allowed-use/rights reference; `UNKNOWN` allowed |
| `reproduction_cost` | Reproducibility cost descriptor or `UNKNOWN` |
| `dependencies` | Sorted canonical asset/version references |
| `substitutability` | `replaceable`, `non_replaceable` or `UNKNOWN` |
| `evidence_refs` | Independent evidence/receipt references |
| `notes` | Public-safe note or `UNKNOWN` |

Unknown fields are explicitly `UNKNOWN`; they are never silently dropped or
converted to zero. Credential-like metadata keys are rejected.

## 2. Versioned read and audit

`ops/kil_dap/asset_catalog.py` implements:

- `build_catalog(records)` — deterministic, sorted, sanitized catalog.
- `load_catalog(payload, supported_versions=...)` — cross-version reader; unknown
  schema versions fail closed.
- `audit_substitutability(catalog)` — descriptive classification of replaceable,
  non-replaceable and unknown assets.

No private data is read; the input is caller-supplied public/redacted metadata.
The output is deterministic and the input is not mutated.

## 3. Current public-asset sample

The tool indexes public repository documents as metadata only (path, version,
SHA-256 of content, rights unknown, reproduction cost unknown). The generated
sanitized sample is `ops/kil_dap/sample_catalog.json`; a real private asset
catalog requires separate verified rights and provenance and is not created
here.

## 4. Verification

Run:

```bash
python3 -m unittest ops/kil_dap/test_asset_catalog.py
```

Tests cover unknown fields, duplicate IDs, invalid hashes, forbidden metadata
keys, deterministic ordering, cross-version read and unknown substitutability.
