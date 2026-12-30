# Reho E09.1 · Scaling of transfer under fixed training exposure

## What would justify buying more compute?

Measure the change in transfer gain from doubling either model size or the number of distinct source trajectories. Estimate whether those effects reinforce one another. A capacity increase can improve absolute scores while leaving the relative benefit of pretraining unchanged. Report both outcomes, retain negative transfer and test extrapolation on the largest conditions.

This independent experiment uses only synthetic series. The E08 branch is the code base. E09 does not write to the E08 workspace, modify its queue or use its scores to choose conditions. No market, execution or financial data is needed.

## Factorial design

| Factor | Frozen values |
|---|---|
| Trainable parameters | 7,164,610 / 21,827,650 / 44,453,314 / 87,007,170 |
| Width | 256 / 448 / 640 / 896, nine layers, 64 channels per attention head |
| Source worlds | 1,024 / 4,096 / 16,384 / 65,536 and scratch at each width |
| Source passes | 1,024 / 256 / 64 / 16 and zero for scratch |
| Source exposure | 8,192 updates × 128 for every pretrained fit |
| Target adaptation | 800 updates × 128, new optimizer, same samples within seed |
| Seeds | 901 / 902 / 903 / 904 per condition |
| Total fits | 64 pretrained and 16 matched scratch controls |
| Target development | Driven pendulum with 2,048 adaptation, 512 validation, 512 calibration worlds |
| Unseen evaluations | Duffing, Lorenz-63 and forced Van der Pol, 256 worlds per system |
| Conditional paths | 32 draws per world on 32 future observations |

KRA and KIL generate the two source pools. They contain equal numbers of periodic wave solutions and stochastic rotations. Nested prefixes make each larger source dataset a superset of its smaller counterpart. Every minibatch uses 64 samples per source. Each pass reshuffles without replacement. Wider models see the same examples in the same order for a fixed cell and seed. Changing pool size under fixed exposure also changes repetition. This experiment cannot attribute a gain exclusively to lower repetition or greater diversity.

KHS creates pilot, development and unseen worlds with new seed namespaces. The state target is the sign of the last clean increment. The change target identifies a tripling in observation noise. Each 128-step past is normalized using its own past statistics. Each independent world contributes one evaluation origin. No sealed forecast changes the experiment design. The two equations also studied in E08 use new trajectories here, while Van der Pol adds an equation outside that pair.

## Estimand and uncertainty

Average the 32-step joint Energy Score over four paired seeds within a world. For each equation compute the natural log of the ratio of the mean scratch loss to the mean pretrained loss at the same width. Average log gains equally across equations. Positive values favor transfer. The primary model on the sixteen nonzero cells is

    gain = b0 + bN x + bD z + bND x z

Here x and z are log2 parameter count and log2 trajectory count centered at their respective grid means. The marginal coefficients give the log-gain change for a doubling at the other factor's geometric center. The interaction measures how the marginal effect changes when the other factor doubles. Also fit absolute log ES. Training exposure is controlled, FLOPs are not. The largest model may be undertrained. This is a local empirical relation over one architecture family, not a universal power law.

Resample whole worlds within each system 10,000 times. Keep the same resample across all models and controls. Report 95% pointwise intervals and Bonferroni familywise 95% intervals on the three pooled gain slopes. A coefficient is directional only if its adjusted interval excludes zero. The uncertainty conditions on the four seeds and selected equations. Separately refit leaving out the largest width and the largest dataset. Report all held-out predictions and absolute errors. The holdouts diagnose curvature without selecting a new model. Companion endpoints include ES at 4, 8 and 16 steps, Brier scores, log loss, coverage, within-world coverage error and lead-specific absolute errors.

## Handoff and operation

The cloud session named `reho-e09-v1` was armed on 2026-12-30 at 05:05:45 UTC. A CPU-only Ray probe returned both devices. The controller waits on disk with no Ray reservation until E08 job e8000000 reaches SCORED with 16 exact task budgets, the expected manifest, and both ready hashes. A failed or incomplete predecessor leaves the chain stopped. E08 independent CPU verification can overlap E09 training. Waiting for E08 does not consume the new 72-hour window.

On the prepared head the controller command is

    ./run_reho_e09 --after-e08

The controller has a single-instance lock. Do not start a second copy. A manual restart on the same head can use the same command and state directory after a reboot. The two slots never exceed 144 device-hours. Existing JL reservations take precedence. Preflight the last completed JL cycle, device occupancy, disk space, hash manifests and device lock. Stop within 240 seconds of that JL cycle's start. Each card runs four 36-step pilot timings before any real fit. All eight measurements must pass the 16 GiB reserved-memory ceiling. The size grid and exposure are fixed before pilot. The runtime freeze adds measured rates and resource projections. No tuning from held-out scores.

Each device is assigned 40 fits with exactly two seeds per cell. One Python child may process successive fits in an available slot. Task-level checkpoints include the optimizer on unfinished fits. Slot boundaries are well under 30 minutes. Later passes resume from deterministic sample indices and step seeds. Finished tasks retain model weights locally. A failure on two consecutive dispatches stops work. Budget exhaustion yields INSUFFICIENT, never a reduced sample disguised as a complete experiment.

The per-device logs, checkpoint hashes and physical snapshots remain on the workers. The head writes state.json, freeze.json, receipts.jsonl, hour snapshots, world scores, paths and the aggregate report. Do not promote a result from a partial set of fits.

## Verification and reporting

KIL moves 640 numerical prediction shards through the existing J3 gateway. Only the E09 action was added. On the two endpoints the prior bridge is backed up as bridge.py.before-e09. The rollback mode restores it only if no intervening edits are detected. The separate report client accepts only a fixed verified-result request or a bounded numerical shard index.

KTB independently computes Gram-matrix distances and recomputes the regression by an orthogonal design formula, with separate paired resampling and extrapolation checks. The receipt requires matching input hashes and numerical agreement within 1e-7 for 61,440 forecast-world records aggregated to 60 cells, 64 gain estimates, 32 coefficients and 32 extrapolation predictions. This verifies the predictions and statistics, without retraining the models. Each forecast-world row is a paired measurement. Only 768 distinct test worlds exist.

The report CPU independently checks the returned packet before publishing validated.json. The existing MATLAB R2023b session watches for this file and the KTB receipt. It emits six sets of FIG, vector PDF and 600 dpi PNG figures, an Excel workbook and bilingual report PDFs. Report text is rendered at high resolution in MATLAB to preserve CJK glyphs. Reho_E09_Evidence.zip includes predictions, datasets, launch contract, code, analysis and report products. The MATLAB session must stay alive. The cloud jobs do not depend on the local PC. The CPU waiters have a finite deadline four hours beyond the combined wall budgets.

### Reproduction and preflight

Run from the independent E09 directory with supplied artifacts. Verify manifest.json and launch.json first. Regenerating arrays with another NumPy version may produce different bytes. Use a new folder for any new run.

    python -B test_train.py
    python -B smoke.py
    python -B worlds.py check

The first two commands use isolated CPU fixtures. The second simulates the numerical relay and both scorers. Set E09_FIXTURE=1 for the labeled MATLAB fixture. The MATLAB entry points are report_e09('fixture') and report_e09('arm'). Only verified inputs can populate the production report folder. Fixture graphs, probe IDs and queue acknowledgments are not evidence of measured transfer.
