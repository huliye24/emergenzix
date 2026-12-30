# QM01.1 · Offline State64 Ladder

This stacked draft preserves #1586 and all its evidence. It requires the owner's
private ZIP pinned by S64. The archive and any derived parameter files must stay
outside Git. Set QM011_EXPORT to the local path. The runner fails closed on a
different hash. It reads only three source members and one strategy configuration.
It has no account client, live executor, approval mutation or network fetch.
No model training, scheduler or GPU is required.

## Running from this directory

Use Python 3.11 with NumPy, openpyxl and reportlab, MATLAB R2023b and an isolated
KTB host with Python 3.12. A fresh output directory is required for a new run.
Keep existing results. Reuse --resume only with matching immutable manifests.

```bash
python -B test_runner.py
matlab -batch "run_qm01_1('reference')"
python run_qm01_1.py --stage preflight
python run_qm01_1.py --stage baseline-parity
python run_qm01_1.py --stage ledger-verify
python run_qm01_1.py --stage freeze
python run_qm01_1.py --stage synthetic --resume
python run_qm01_1.py --stage monte-carlo --resume
python run_qm01_1.py --stage historical --resume
python run_qm01_1.py --stage audit-input
```

Transfer only ktb_audit.py, out/reference.csv and out/audit.jsonl.gz to an empty
KTB research directory. Run `python3 -IB ktb_audit.py` there. Return only
ktb_receipt.json to out. The owner must authenticate the host independently.
The node digest is an accidental mix-up check, not a cryptographic attestation.

```bash
python run_qm01_1.py --stage independent-verify
matlab -batch "run_qm01_1('report')"
python paper.py
python verify_artifacts.py
```

## Evidence boundary

The reference portfolio uses original per-symbol policy, UTC
calendar clocks, tranches, trailing, partial and full exits and shared capital.
No original account snapshots are input. Simulation starts flat with configured
capital. Exchange responses, bar execution and fills are modeled. There is no
claim of parity with exchange infrastructure, outages or an existing live position.
The original side-to-target simulation is excluded. The private pure planning
blocks are taken from the pinned source without importing the executor.
The independent state implementation is checked against the source on fixtures.
The state provider can later be replaced through market.world. Its output must
preserve the daily BTC and four-hour ETH semantic contracts and availability.

See [mathematics](MATH.md) for endpoints and limitations. The new HMM-adjacency
primitive is regression-tested only. The old model, its training and its reported
results are untouched. E04 always returns HOLD for the present D01 manifest.
Enabling history requires a separate frozen protocol, data rights, event and
availability proof and matching independent KHS/KTB hashes. SN8 is incomplete
on a four-hour equity grid. SN50 is outside this comparison.
The public branch contains aggregate evidence only. The owner-held archive
retains the per-event ledgers, numerical audit and plots.
