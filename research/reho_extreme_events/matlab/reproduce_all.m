function reproduce_all(resultsDir, figDir)
%REPRODUCE_ALL  Nine Reho Extreme Events EE00/EE01 figures from frozen CSVs.
%   reproduce_all('results','figures') reads results/matlab_data/*.csv and
%   saves PDF (vector), 600-dpi PNG and .fig for each figure. MATLAB R2023b.
if nargin < 1, resultsDir = 'results'; end
if nargin < 2, figDir = 'figures'; end
dataDir = fullfile(resultsDir, 'matlab_data');
if ~exist(figDir, 'dir'), mkdir(figDir); end
diary(fullfile(figDir, 'matlab_diary.txt')); diary on;
fprintf('REHO_EE_MATLAB_START %s\n', datestr(now, 'yyyy-mm-dd HH:MM:SS'));
fprintf('MATLAB %s\n', version);
fprintf('resultsDir=%s figDir=%s\n', resultsDir, figDir);

saveAll = @(fig, name) save_figure(fig, figDir, name);

%% Figure 1: phase space, typical trajectories and extreme regions
T = readtable(fullfile(dataDir, 'fig1_phase_space.csv'), 'TextType', 'string');
S = readtable(fullfile(dataDir, 'fig1_typical_series.csv'), 'TextType', 'string');
sysList = ["S01", "S02", "S03"];
ys = ["Lorenz-63", "Forced Duffing", "Lorenz-96"];
fig = figure('Visible', 'off', 'Position', [100 100 1300 760]); tiledlayout(3, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for k = 1:3
    s = sysList(k);
    a = T(T.system == s, :); b = S(S.system == s, :);
    nexttile;
    plot(a.c1, a.c2, 'Color', [0.65 0.65 0.65], 'LineWidth', 0.7); hold on;
    ex = a.extreme == 1; scatter(a.c1(ex), a.c2(ex), 5, [0.85 0.15 0.15], 'filled');
    xlabel('phase coordinate 1'); ylabel('phase coordinate 2'); title(sprintf('%s phase space (red: extremes)', ys(k)));
    grid on; axis tight;
    if k == 1, legend({'trajectory','extreme observations'}, 'Location', 'best'); end
    nexttile;
    plot(b.t, b.obs, 'Color', [0.1 0.3 0.7], 'LineWidth', 0.8); hold on;
    yline(b.threshold(1), '--', 'Color', [0.85 0.15 0.15], 'LineWidth', 1.1);
    xlabel('observation index'); ylabel('observable'); title(sprintf('%s typical observable and u99', ys(k)));
    grid on; xlim([0 max(b.t)]);
end
sgtitle('Figure 1. Phase space, typical trajectories and extreme regions');
saveAll(fig, 'Figure1_phase_space_trajectories');

%% Figure 2: extreme event-window aligned evolution and model probability
E = readtable(fullfile(dataDir, 'fig2_event_windows.csv'), 'TextType', 'string');
cases = unique(E.case_id, 'stable');
fig = figure('Visible', 'off', 'Position', [100 100 1300 520]); tiledlayout(1, 2, 'Padding', 'compact');
nexttile; hold on;
for i = 1:numel(cases)
    c = E(E.case_id == cases(i), :);
    plot(c.h, c.value, 'Color', [0.2 0.2 0.2 0.45], 'LineWidth', 0.9);
end
yline(E.threshold(1), '--', 'Color', [0.85 0.15 0.15], 'LineWidth', 1.2);
xlabel('future step h'); ylabel('S02 |x|'); title('Top Chronos-probability extreme windows (S02)'); grid on;
nexttile;
cp = zeros(numel(cases), 1); bp = zeros(numel(cases), 1);
for i = 1:numel(cases)
    c = E(E.case_id == cases(i), :); cp(i) = c.chronos_p(1); bp(i) = c.baseline_p(1);
end
bar([cp bp]); xlabel('case'); ylabel('predicted event probability'); title('Chronos-3-base vs selected B2'); grid on;
legend({'Chronos-3-base','selected baseline'}, 'Location', 'best');
sgtitle('Figure 2. Extreme event windows and predicted probabilities (S02, SEALED)');
saveAll(fig, 'Figure2_event_alignment_probability');

%% Figure 3: precision-recall curves and fixed false-alarm recall
P = readtable(fullfile(dataDir, 'fig3_pr_curves.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 430]); tiledlayout(1, 3, 'Padding', 'compact');
for k = 1:3
    s = sysList(k); nexttile; hold on;
    a = P(P.system == s & P.model ~= "B0", :);
    models = unique(a.model, 'stable');
    for i = 1:numel(models)
        z = a(a.model == models(i), :);
        plot(z.recall, z.precision, 'LineWidth', 1.5);
    end
    xlabel('recall'); ylabel('precision'); title(s); grid on; xlim([0 1]); ylim([0 1]);
    legend(cellstr(models), 'Location', 'best');
end
sgtitle('Figure 3. Precision-recall curves (SEALED, L=256, h=16, 99% threshold)');
saveAll(fig, 'Figure3_precision_recall');

%% Figure 4: reliability, Brier skill and bootstrap CI
R = readtable(fullfile(dataDir, 'fig4_reliability.csv'), 'TextType', 'string');
B = readtable(fullfile(dataDir, 'fig4_brier_skill.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 720]); tiledlayout(2, 2, 'Padding', 'compact');
for k = 1:3
    s = sysList(k); nexttile; hold on;
    a = R(R.system == s, :); models = unique(a.model, 'stable');
    for i = 1:numel(models)
        z = a(a.model == models(i), :);
        plot(z.mean_pred, z.observed, '-o', 'LineWidth', 1.1, 'MarkerSize', 4);
    end
    plot([0 1], [0 1], 'k--', 'LineWidth', 0.8); xlabel('mean predicted probability'); ylabel('observed frequency'); title(s); grid on; xlim([0 1]); ylim([0 1]);
    legend(cellstr(models), 'Location', 'best');
end
nexttile; hold on;
vals = B.relative_skill; err = [B.relative_skill - B.ci_low, B.ci_high - B.relative_skill]'; %#ok<NASGU>
for i = 1:height(B)
    if isfinite(B.relative_skill(i))
        bar(i, B.relative_skill(i), 0.5, 'FaceColor', [0.2 0.5 0.8]);
        errorbar(i, B.relative_skill(i), B.relative_skill(i) - B.ci_low(i), B.ci_high(i) - B.relative_skill(i), 'k.', 'LineWidth', 1.2);
    end
end
yline(0, 'k--'); yline(0.05, 'r:', 'LineWidth', 1.0); xticks(1:height(B)); xticklabels(cellstr(B.system)); ylabel('relative Brier skill vs selected baseline'); title('H1 skill and 95% CI'); grid on;
sgtitle('Figure 4. Reliability, Brier skill and trajectory-cluster bootstrap 95% CI');
saveAll(fig, 'Figure4_reliability_brier_skill');

%% Figure 5: future-max tail calibration
TS = readtable(fullfile(dataDir, 'fig5_tail_summary.csv'), 'TextType', 'string');
TT = readtable(fullfile(dataDir, 'fig5_tail_scatter.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 500]); tiledlayout(1, 2, 'Padding', 'compact');
nexttile;
cov = zeros(3, 2);
for k = 1:3
    s = sysList(k); a = TS(TS.system == s, :);
    cov(k, 1) = a.coverage(a.nominal == 0.95); cov(k, 2) = a.coverage(a.nominal == 0.99);
end
bar(cov); yline(0.95, 'r--'); yline(0.99, 'r:'); xticklabels(cellstr(sysList)); ylabel('empirical coverage of future maximum'); ylim([0 1]); legend({'q95 nominal 0.95','q99 nominal 0.99'}, 'Location', 'best'); title('Chronos-3-base max-quantile tail coverage'); grid on;
nexttile; hold on;
for k = 1:3
    s = sysList(k); z = TT(TT.system == s, :);
    scatter(z.q99, z.future_max, 8, 'filled', 'MarkerFaceAlpha', 0.35);
end
plot([min(TT.q99) max(TT.q99)], [min(TT.q99) max(TT.q99)], 'k--');
xlabel('predicted q99 of future maximum'); ylabel('observed future maximum'); title('q99 vs observed future maximum'); grid on;
legend(cellstr(sysList), 'Location', 'best');
sgtitle('Figure 5. Future-maximum tail quantiles and calibration (Chronos-3-base)');
saveAll(fig, 'Figure5_tail_calibration');

%% Figure 6: noise x horizon sensitivity -- explicitly HOLD in first block
NH = readtable(fullfile(dataDir, 'fig6_noise_horizon.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 850 520]);
imagesc(ones(3, 4)); colormap(gray); caxis([0 2]);
set(gca, 'XTick', 1:4, 'XTickLabel', {'0','0.10','0.25','0.50'}, 'YTick', 1:3, 'YTickLabel', {'h=4','h=16','h=64'});
for i = 1:3
    for j = 1:4
        text(j, i, 'HOLD', 'HorizontalAlignment', 'center', 'Color', [0.1 0.1 0.1], 'FontWeight', 'bold');
    end
end
xlabel('observation noise x training SD'); ylabel('future horizon');
title('Figure 6. Noise x horizon sensitivity: HOLD (EE05 not executed in EE01)');
subtitle('EE00/EE01 only: clean observations, L=256, h=16; no fabricated heat-map cells');
saveAll(fig, 'Figure6_noise_horizon_HOLD');

%% Figure 7: cross-system generalization / failure contrast
C = readtable(fullfile(dataDir, 'fig7_cross_system.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1100 450]); tiledlayout(1, 2, 'Padding', 'compact');
models = ["B0", "B2", "B3", "C3_base_available"];
for panel = 1:2
    nexttile; hold on;
    M = zeros(3, numel(models));
    for i = 1:3
        for j = 1:numel(models)
            z = C(C.system == sysList(i) & C.model == models(j), :);
            if height(z) > 0, if panel == 1, M(i, j) = z.brier(1); else, M(i, j) = z.pr_auc(1); end, end
        end
    end
    bar(M); set(gca, 'XTickLabel', cellstr(sysList));
    if panel == 1, ylabel('Brier score'); title('Brier (lower better)'); else, ylabel('PR-AUC'); title('PR-AUC (higher better)'); end
    legend({'B0','B2','B3','Chronos-3-base'}, 'Location', 'best'); grid on;
end
sgtitle('Figure 7. Cross-system comparison; S03 is an unseen zero-shot exploratory test');
saveAll(fig, 'Figure7_cross_system_generalization');

%% Figure 8: risk-coverage / selective abstention
RC = readtable(fullfile(dataDir, 'fig8_risk_coverage.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 430]); tiledlayout(1, 3, 'Padding', 'compact');
for k = 1:3
    s = sysList(k); nexttile; hold on;
    a = RC(RC.system == s, :); models = unique(a.model, 'stable');
    for i = 1:numel(models)
        z = a(a.model == models(i), :); z = sortrows(z, 'coverage');
        plot(z.coverage, z.risk_brier, '-o', 'MarkerSize', 3, 'LineWidth', 1.1);
    end
    xlabel('coverage (accepted fraction)'); ylabel('Brier risk on accepted'); title(s); grid on; xlim([0 1]);
    legend(cellstr(models), 'Location', 'best');
end
sgtitle('Figure 8. Risk-coverage / selective abstention (confidence = |p-0.5|)');
saveAll(fig, 'Figure8_risk_coverage');

%% Figure 9: representative correct warning, false alarm and miss
X = readtable(fullfile(dataDir, 'fig9_examples.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 420]); tiledlayout(1, 3, 'Padding', 'compact');
cases9 = ["correct_warning", "false_alarm", "miss"];
titles9 = ["Correct warning", "False alarm", "Miss"];
for k = 1:3
    nexttile; hold on;
    a = X(X.case_id == cases9(k), :);
    plot(a.h, a.value, '-o', 'LineWidth', 1.2, 'MarkerSize', 4);
    yline(a.threshold(1), '--', 'Color', [0.85 0.15 0.15], 'LineWidth', 1.1);
    xlabel('future step h'); ylabel('S02 |x|'); title(sprintf('%s (p=%.3f)', titles9(k), a.probability(1)));
    grid on;
end
sgtitle('Figure 9. Representative S02 Chronos-3-base cases on SEALED');
saveAll(fig, 'Figure9_correct_false_miss');

fprintf('REHO_EE_MATLAB_PLOTS_OK\n');
diary off;
end

function save_figure(fig, figDir, name)
%SAVE_FIGURE  Save fig, 600-dpi PNG and vector PDF.
pngFile = fullfile(figDir, [name '.png']);
pdfFile = fullfile(figDir, [name '.pdf']);
figFile = fullfile(figDir, [name '.fig']);
exportgraphics(fig, pngFile, 'Resolution', 600);
exportgraphics(fig, pdfFile, 'ContentType', 'vector');
savefig(fig, figFile);
fprintf('SAVED %s\n', name);
close(fig);
end
