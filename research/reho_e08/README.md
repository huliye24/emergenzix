# Reho E08.1 · transfer between synthetic dynamical systems

This is a preregistered synthetic experiment. The reference branch is the E04 research snapshot. Neither the CLI nor the data generator uses financial data. No model here is approved for trading.

## Run identity and stopping rule

Ray job `e8000000` started at 2026-12-30 04:33:22 UTC. Its hard deadline is 2027-01-02 04:33:22 UTC. The same deadline is retained across restarts. The two fixed Ray slots cap allocation at 144 device-hours in aggregate, including pilot, resource waits and fault recovery in the wall budget. Idle intervals are never charged as measured compute. Allow up to another hour of CPU-only transport and reporting. Missing training at deadline yields INSUFFICIENT. Repeated unexpected errors hold dispatch. Inspect the failure log before intervention.

On the prepared A10 head, inside `~/reho-e08-v1`, the verified invocation is

```sh
./run_reho_e08 --probe
./run_reho_e08 --launch --budget-hours 72
```

The launch runs inside the detached cloud tmux session `reho-e08-v1`. Do not issue a second launch while active. A file lock excludes concurrent drivers. An interrupted driver can resume with the same command and the same state directory. Disconnection does not interrupt the job. A machine reboot requires a manual restart. No new daemon is installed.

The existing JL controller has priority. Dispatch only after a completed joint JL receipt, with no blocked or pending work, two available Ray GPUs and both devices clear. Use the existing device lock. Each child is bounded by the earlier of the run deadline and JL cycle start plus 240 s. Checkpoints are committed before yielding the device. A waiting worker consumes no GPU. Active segments are shorter than 30 minutes. Hourly snapshots and the sub-minute device samples in receipts preserve timing, reserved/allocated memory and device utilization. Integrated time with the Ray slot held is distinct from the child's measured training loop time.

## Data and frozen allocation

The input manifest includes training sources, evaluation inputs, baseline predictions and executable hashes. Preserve LF endings. Use the pinned artifacts from the evidence bundle when reproducing. New datasets must use a fresh directory and a new manifest. Re-creating a numerical dataset on another NumPy build may change its bytes.

|Host|Work|
|---|---|
|KRA|16,384 independently seeded damped stochastic rotations|
|KIL|16,384 periodic two-mode solutions of the linear 1D wave equation, plus result relay|
|KHS|512 pilot worlds, 2,048 adaptation, 512 validation, 512 calibration and 256 sealed worlds per unseen equation|
|Paper|32 phase-space neighbors over the last 32 observations, every second sample|
|KTB|Disjoint IDs, finite-difference wave residual, energy drift, independent post-training score and interval reconstruction|
|Report CPU|Check returned hashes and scores again, MATLAB R2023b, workbook and evidence ZIP|
|A10 head|A and B, controller and final paired analysis|
|A10 worker|C and D, cached offline Chronos-Bolt-small baseline on CPU|

Each trajectory contains 128 input values and 32 future observations. Only the past sets the centering and scale. The common target development equation is a driven pendulum. Duffing and Lorenz are never used to select a model, temperature or training length. The last clean increment defines a binary state. The mechanism head detects a persistent observation noise increase in the observed past. This is a sensor shift experiment, with no general physical-break detector claim. The wave condition verifies linear periodic dynamics, with no ocean realism claim.

The model has 21,827,650 parameters. Each task has one of four paired seeds 801–804. Source training draws a batch of 128 with replacement. D uses 64 draws per source. A skips source training. All groups reset the optimizer for 800 adaptation updates on matched draws. The pilot measured 5943.75 and 5821.21 samples/s after five warm-up steps. Both slots hit the preregistered 24,000-step source ceiling. The 4,800 s per task is a sizing target. The aggregate wall limit governs termination. The full run uses 38,502,400 sample presentations including adaptation and excluding pilot. Repeated draws do not increase the number of independent trajectories.

A low-rank Gaussian joint distribution produces 32 scenarios. The Chronos control couples marginal quantiles using empirical neighbor ranks and clips probability tails beyond the available quantiles. Chronos has no state head. Its missing state scores are blank in Excel. The empirical neighbor baseline reports both state and sensor probabilities.

## Inference and evidence

Energy Score uses Euclidean path distances and the off-diagonal pair correction for 4, 8, 16 and 32 steps. Also retain per-lead absolute errors, state Brier and log loss, observation-change Brier, interval coverage and reliability bins. The primary comparison is B loss minus C loss. Require positive lower 95% bounds for all three primary endpoints separately in both systems. The uncertainty interval resamples worlds after pairing and averaging four seeds. It excludes variation from sampling new equations or new training seeds. Negative transfer against A and B is preserved. See `protocol.json` for endpoints and the 10,000-draw rule.

* `worlds.py` generates the named splits, validates the wave solution and builds the neighbor predictions. `baseline.py` requires the existing offline model snapshot.
* `driver.py` and `train.py` own the queue, checkpoints and sealed predictions. `score.py` waits for all tasks. Only then is a numerical packet published.
* `channel.py` accepts fixed numeric E08 payloads on the existing J3 route. `install_action.py rollback` restores the two endpoint scripts from their unmodified backups if no other edits intervened. The route has no remote command or remote path parameter. `relay.py` transfers 96 chunks through KIL to KTB.
* `ktb.py` derives scores by Gram matrices and bootstraps via count vectors. It checks both SHA256 values, 9,216 model-world records and 30 contrasts to absolute tolerance 1e-7. Its verification covers forecasts and statistics, not a second full model training.
* `collect.py` receives only KTB-acknowledged packets through the fixed report client, recomputes them, then publishes `validated.json`. `report_e08('arm')` waits inside the existing MATLAB session. A closed MATLAB session delays reporting. `Reho_E08_Evidence.zip` on the report CPU contains the synthetic inputs, prediction tensor, validation record, protocol, analysis, code and report products. Optimizer/model snapshots and detailed hardware telemetry remain on their respective GPU hosts.
* `python3 -B smoke.py` exercises the complete score/packet/verification contract in a temporary directory using artificial pilot fixtures. MATLAB fixtures are separate and explicitly labeled. Never treat these as sealed results.

On the head inspect `state.json`, `freeze.json`, `driver.log`, `receipts.jsonl`, `hour-*.json` and `ktb.json`. Per GPU inspect `worker.jsonl`, `train.stderr` and the atomic task checkpoints. On KTB inspect `audit.json` and `verified.json`. On the report node require `report/success.txt` and `zip.sha256` before declaring delivery complete.
