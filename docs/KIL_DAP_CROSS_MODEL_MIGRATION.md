# KIL-DAP v0 DA08: Cross-Model Migration and Asset Independence

Status: v0 portability check, 2026-12-27. Two independent runtime environments
were verified; no second model was available, so model-specific migration
remains explicitly blocked rather than fabricated.

## 1. Fixture

`ops/kil_dap/migration_fixture.json` is a synthetic, open-format JSON fixture
with an explicit schema/version, license marker and three records. It contains
no private data, no credentials and no strategy parameters.

## 2. Independent runtime check

`ops/kil_dap/migration_read.py` reads the fixture, canonicalizes it with sorted
JSON keys, and reports a SHA-256 digest plus platform/Python versions.

Observed:

| Environment | Platform | Python | Records | Canonical SHA-256 |
|---|---|---|---|---|
| Local Windows | Windows-10-10.0.19045-SP0 | 3.11.9 | 3 | `00fbcc45835801550042b2148e83db2dab3b64d28d72ab484e5df7fd4032f473` |
| A10 Linux | Linux-7.0.0-1021-aws-x86_64-with-glibc2.39 | 3.12.3 | 3 | `00fbcc45835801550042b2148e83db2dab3b64d28d72ab484e5df7fd4032f473` |

The identical digest shows the asset can be read and canonicalized without
depending on a specific model weight or Python version. It does not prove a
second model's quality or that any model should train on it.

## 3. Model migration status

- Available model service during this check: GPT-OSS-20B (vLLM, TP=2).
- A second independent model was not available in the approved environment.
- Therefore second-model reading/reference/evaluation is **BLOCKED / HOLD**, not
  passed. No model-specific weight dependency is claimed.
- When a second approved model exists, rerun the same fixture and record its
  tokenizer/reader version, evaluation output and migration cost.

## 4. Reproduce

```bash
python ops/kil_dap/migration_read.py ops/kil_dap/migration_fixture.json
# on A10 Linux:
python3 /tmp/migration_read.py /tmp/migration_fixture.json
```

## 5. Safety

No real dataset export, external model call, credential access, storage change
or training occurred.
