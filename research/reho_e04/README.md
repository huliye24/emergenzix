# Reho E04 v0.1

Information lifetime and state identifiability. Synthetic research only. Related to #1562 and #1563. This work depends on the open E03 branch, with no changes outside research/reho_e04.

## v0.2 revision (2026-12-30)

The v0.2 revision rewrites the English paper as a full working paper (14 pages) and the Chinese report (11 pages), and regenerates all seven figures with MATLAB R2023b from the frozen v0.1 inputs. The v0.1 PDFs and source are preserved. No data, seed, threshold, gate, model, or decision was changed: H1 remains INSUFFICIENT and H2--H4 remain NOT SUPPORTED. New files are under `paper_v0.2/`, `report_v0.2/`, `figures_matlab_v02/`, and `outputs/E04-20270104/Reho_E04_*_v0.2.pdf`; see `outputs/E04-20270104/revision_v0.2_manifest.json`.

## What the seal established

| Test | Decision | Key observation |
|---|---|---|
| H1 | INSUFFICIENT | Fast low-noise A3 interval 0.78% to 5.80% spans the 5% margin |
| H2 | NOT SUPPORTED | M2 diagnoses G1/G2/G6 in 2/0/0 of 32 within 32 steps |
| H3 | NOT SUPPORTED | C2 improves Brier by 0.05005 and ES by 3.42% against C1 |
| H4 | NOT SUPPORTED | D3 active on 402/640 primary origins. All fallbacks are scored |

See [protocol](PROTOCOL.md), [review scope](REVIEW.md), [tables and reports](outputs/E04-20270104), [MATLAB diary](figures_matlab/diary.txt) and [decisions](results/sealed/decisions.json). Deltas in diagnostic_pairs are differences in timely fractions. Brier and interval-miss differences are absolute. Only the gates in scoring.decide carry hypothesis decisions. Auxiliary gate columns use a generic effect-size test. They have no separate confirmatory role. M0 UNKNOWN is a placeholder. For M1, wrong is an erroneous positive label, without an associated probability. UNKNOWN is the residual decision, with no fitted ninth emission family. First_median conditions on post-onset correct calls before excluding earlier structural alarms. Continuous NLL values and the frozen threshold permit reconstructing each alarm.

## Run record

- E03 commit 060eb64b9065736c9183856dc26d97edda848271, 14/14 archived file hashes checked. Inputs are listed in validation/e03.json.
- Frozen commit bd7be4ee8eb5b9a46c98e3aeb6763ad79ad72f72, Git tree ab1cdb00be7f977d2e2d7a5862dfc01ef0deadf3. SHA256 of PROTOCOL.md is e6c32beb90b8a1ac6b60561c488acdd6647d9dc63b03d29aac01d40872281d82.
- CPU-only user jobs on KHS and KTB used CPUQuota=200%, MemoryMax=2G, MemorySwapMax=0, Nice=16, single threaded BLAS. Eight tests passed on each. Final KHS smoke 1.437 s. KHS development 8.115 s, seal 13.437 s, peak 990576640 bytes. KTB development 8.475 s, seal 14.345 s, peak 1402568704 bytes. See stage logs for times and software versions. There was a failed smoke before preregistration due to a clock/rolling array shape mismatch. The evidence ZIP contains its traceback.
- KTB separately generated all worlds and ran the same frozen source with no KHS output as input. All 52 VALID-side and 38 SEALED files match byte for byte. Independent distance summation and bootstrap weighting checks are in verify_e04.py. Local post-processing includes the workbook, reports and MATLAB. The heatmap was redrawn using vector cells after the first export. This changed no experiment.
- The complete ZIP is distributed separately with raw inputs, 24 path archives, source and run receipts. The PR carries compact summaries, not the large arrays. Identical KTB arrays are stored once in the ZIP, with both nodes' manifests. Extract beside the two parent input files as packaged. Run checks from research/reho_e04. For exact hash verification preserve line endings, including CRLF on the two archived parent files. Avoid re-saving CSV files in place.

## Reproduction

Use a clean, empty output location for an authorized independent replication. Never execute development or a seal inside the evidence directory. The standard scientific environment was Python 3.12.3, NumPy 2.4.6, pytest 8.4.2. Keep the SHA of the source actually used in E04_SHA. The study used the frozen commit above. No command needs a GPU.

~~~sh
python run_e04.py --help
python -m pytest -q
python run_e04.py smoke
export E04_SHA=$(git rev-parse HEAD)
python run_e04.py preregister --seed 20270104
python run_e04.py develop --config configs/e04_v01.yaml
python run_e04.py freeze
python run_e04.py sealed-test
~~~

For readback use the full package. The verification script reads every scientific file and writes its own validation directory. Use a copy to preserve original run receipts. Workbook rendering uses the Codex Node runtime with @oai/artifact-tool, optionally E04_XLSX_TOOLS for saved-file checks. The paper builder requires the recorded KTB manifest, ReportLab, PyMuPDF and Microsoft YaHei on Windows. The MATLAB script calls figure_inputs.py on the archived arrays.

~~~sh
python verify_e04.py
python build_workbook.py
matlab -batch "plot_e04('results','figures_matlab')"
python make_paper.py
~~~

Order of array dimensions is arm, world-major origin, scenario, step for paths. Grid index is the index of p multiplied by three plus the index of sigma in the configuration. Diagnostics use group-major worlds, M2 then M3 probabilities and M0 through M3 calls. All time coordinates start at zero. The 32-step endpoint is t=351. A complete run has 384 grid and 256 diagnostic SEALED worlds. No empirical conclusions follow from these synthetic results.
