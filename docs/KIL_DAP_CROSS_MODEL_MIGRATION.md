# KIL-DAP v0 DA08: Cross-Model Migration and Asset Independence

Status: independent CPU runtime portability verified on 2026-12-28 for the
unchanged synthetic fixture. **Second-model-specific migration and quality
remain HOLD; neither a model call nor training was performed.**

## 1. Fixture and protocol

`ops/kil_dap/migration_fixture.json` is an existing synthetic open-format JSON
fixture (schema `kil-dap.migration-fixture.v0`, dataset
`synthetic-open-sample-v0`, license marker `CC0-1.0-synthetic`, three records).
The marker identifies the synthetic fixture; it is not a receipt granting
rights over other assets. No private data, credentials or strategy parameters.

`ops/kil_dap/migration_read.py` validates the bounded manifest and record
schema, canonical UTC timestamps, unique reference IDs and finite synthetic
values. It preserves the original canonical JSON digest, and independently
checks fixed reference IDs and values rather than interpreting a successful
hash as a second-model exercise.

Fixed evaluation (no model inference):

| Check | Referenced IDs | Expected and observed |
|---|---|---|
| Exact reference | r2 | 2.0 |
| BTC selection | r1, r2 | values [1.0, 2.0] |
| Fixture arithmetic mean | r1, r2, r3 | 2.0 |

The evaluator records all three check results, the unchanged fixture identity
check, and a deterministic evaluation digest. A wrong reference/value or a
changed fixture cannot pass the fixed receipt. The self-test verifies the
unchanged fixture, wrong value and wrong ID, duplicate record IDs, malformed
UTC timestamp, Boolean quantity, duplicate JSON key, nonfinite JSON values and
oversized payload (9 checks).

## 2. Actual independent runtime evidence (2026-12-28)

These runs read identical **410 raw bytes** from the existing public synthetic
fixture, using identical script bytes. The two CPU runtime environments are
Windows local and a Linux CPU cloud host; no GPU host was used for this round.

| Environment | Platform | Python | Reference/evaluation | Self-test |
|---|---|---|---|---|
| Windows CPU | Windows-10-10.0.19045-SP0 | 3.11.9 | 3/3 PASS | 9/9 PASS |
| Linux CPU | Linux-7.0.0-1018-aws-x86_64-with-glibc2.39 | 3.12.3 | 3/3 PASS | 9/9 PASS |

Both commands (with and without `--self-test`) exited 0 in each environment.
Both environments emitted exactly matching raw, canonical and evaluation
SHA-256 values:

- Raw fixture: `07631b18dd167e788642d55dd8c19a119ff067b7b266d82e7219e7802870fd6e`
- Canonical 353-byte fixture: `00fbcc45835801550042b2148e83db2dab3b64d28d72ab484e5df7fd4032f473`
- Canonical evaluation receipt: `0a86fcdcb5e82d35b303ac7e8d47254a941dfe2901d47e81309e2b9cb7ab8874`
- Reader file bytes, verified on both environments before publication:
  `815524dbe6e6cd04a00735d48906291ccff8e92450ca87a172704ed4e72f664a`

The canonical digest also matches the earlier 2026-12-27 hash-only check
documented for Windows Python 3.11.9 and A10 Linux Python 3.12.3. That historical
check did not execute the reference/evaluation contract; the current CPU
runs do. No A10 program or model service was used or modified in this round.

## 3. Migration cost and dependencies

| Environment | Reader + evaluation, one run | With 9 self-tests, one run |
|---|---:|---:|
| Windows CPU | 95.5878 ms | 65.5543 ms |
| Linux CPU | 5.157718 ms | 5.554489 ms |

These are observed local script-processing timings (including metadata
collection; excluding process launch and SSH), not benchmark averages,
transfer fees, training cost or model latency. Variation between the two
single runs is not a speed comparison. Common costs: 410 fixture bytes,
353 canonical bytes, 0 third-party packages, 0 model/API calls and 0 model
weights. Only Python 3 standard library is required. Real migration
cost for other assets is unmeasured.

## 4. Reproduce

From a checkout or an isolated copy of these two files:

```bash
python ops/kil_dap/migration_read.py ops/kil_dap/migration_fixture.json --self-test
python ops/kil_dap/migration_read.py ops/kil_dap/migration_fixture.json
# On Linux use python3 if python is not installed.
```

Inspect both reference/evaluation evidence and matching receipt digests;
exit 1 means fixed fixture/reference checks failed, exit 2 means input is
invalid. Runtime metadata and elapsed time intentionally do not enter the
evaluation digest.

## 5. Scope and unresolved gates

The same model-independent open asset was read, referenced and evaluated in
two independent CPU runtimes. This is evidence of the allowed independent
runtime alternative, not model migration quality, semantic equivalence,
training eligibility or permission for commercialization. The pre-existing
second-model limitation remains `HOLD_NO_SECOND_MODEL`; no second-model
performance is asserted or simulated. A future approved second model would
require the same source fixture, an independent reader/tokenizer and
evaluation report, and actual measured migration costs.

Actual data rights, other datasets, independent KTB/owner acceptance and
any model-specific quality evaluation remain separate. No real dataset
export, external call, model weights, credentials, live accounts, trades,
deployment or training occurred.
