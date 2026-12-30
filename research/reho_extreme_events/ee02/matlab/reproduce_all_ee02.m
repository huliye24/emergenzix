function reproduce_all_ee02(resultsDir, figDir)
%REPRODUCE_ALL_EE02  Eight EE02 figures from frozen CSVs. MATLAB R2023b.
if nargin < 1, resultsDir = 'results'; end
if nargin < 2, figDir = 'figures'; end
dataDir = fullfile(resultsDir, 'matlab_data');
if ~exist(figDir, 'dir'), mkdir(figDir); end
diary(fullfile(figDir, 'matlab_ee02_diary.txt')); diary on;
fprintf('REHO_EE02_MATLAB_START %s\n', datestr(now, 'yyyy-mm-dd HH:MM:SS'));
fprintf('MATLAB %s\n', version);
saveAll = @(fig, name) save_figure(fig, figDir, name);
sysList = ["S01", "S02"];

%% Figure 1: delay phase space, typical trajectories, extreme regions
T = readtable(fullfile(dataDir, 'fig1_phase.csv'), 'TextType', 'string');
S = readtable(fullfile(dataDir, 'fig1_series.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 760]); tiledlayout(3, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for k = 1:3
    s = sysList(min(k,2)); if k == 3, s = "S03"; end
    a = T(T.system == s, :); b = S(S.system == s, :);
    nexttile; plot(a.c1, a.c2, 'Color', [0.65 0.65 0.65], 'LineWidth', 0.7); hold on;
    ex = a.extreme == 1; scatter(a.c1(ex), a.c2(ex), 5, [0.85 0.15 0.15], 'filled');
    xlabel('y(t)'); ylabel('y(t-4)'); title(sprintf('%s delay phase space (red: extremes)', s)); grid on;
    nexttile; plot(b.t, b.obs, 'Color', [0.1 0.3 0.7], 'LineWidth', 0.8); hold on;
    yline(b.threshold(1), '--', 'Color', [0.85 0.15 0.15], 'LineWidth', 1.1);
    xlabel('observation index'); ylabel('observable'); title(sprintf('%s typical observable and u99', s)); grid on; xlim([0 max(b.t)]);
end
sgtitle('Figure 1. EE02 delay phase space, typical trajectories and extreme regions');
saveAll(fig, 'Figure1_phase_events');

%% Figure 2: representation discrimination at C1 (AP, recall, FPR)
D = readtable(fullfile(dataDir, 'fig2_discrimination.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1200 700]); tiledlayout(2, 2, 'Padding', 'compact');
arms = ["R0", "R1", "R2", "R3", "R4"];
for si = 1:2
    s = sysList(si);
    for panel = 1:2
        nexttile; hold on; vals = zeros(1, numel(arms));
        for j = 1:numel(arms)
            z = D(D.system == s & D.arm == arms(j), :);
            if height(z) > 0
                if panel == 1, vals(j) = z.pr_auc(1); else, vals(j) = z.recall(1); end
            end
        end
        bar(vals); xticklabels(cellstr(arms)); ylim([0 1]);
        if panel == 1, ylabel('PR-AUC'); title(sprintf('%s discrimination: PR-AUC', s)); else, ylabel('event recall at TUNE threshold'); title(sprintf('%s event recall', s)); end
        grid on;
    end
end
sgtitle('Figure 2. Representation discrimination at calibration C1, SEALED primary');
saveAll(fig, 'Figure2_representation_discrimination');

%% Figure 3: Brier and Log Loss by arm/calibration
B = readtable(fullfile(dataDir, 'fig3_brier_logloss.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 760]); tiledlayout(2, 2, 'Padding', 'compact');
cals = ["C0", "C1", "C2"];
for si = 1:2
    s = sysList(si);
    for panel = 1:2
        nexttile; hold on; M = zeros(numel(arms), numel(cals));
        for j = 1:numel(arms)
            for k = 1:numel(cals)
                z = B(B.system == s & B.arm == arms(j) & B.calibration == cals(k), :);
                if height(z) > 0
                    if panel == 1, M(j, k) = z.brier(1); else, M(j, k) = z.log_loss(1); end
                end
            end
        end
        bar(M); xticklabels(cellstr(arms));
        if panel == 1, ylabel('Brier score'); title(sprintf('%s Brier', s)); else, ylabel('log loss'); title(sprintf('%s log loss', s)); end
        legend({'C0 raw','C1 Platt','C2 isotonic'}, 'Location', 'best'); grid on;
    end
end
sgtitle('Figure 3. Brier score and log loss by representation and calibration (SEALED primary)');
saveAll(fig, 'Figure3_brier_logloss');

%% Figure 4: reliability before/after calibration
R = readtable(fullfile(dataDir, 'fig4_reliability.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1200 560]); tiledlayout(2, 2, 'Padding', 'compact');
for si = 1:2
    s = sysList(si);
    for ai = 1:2
        arm = ["R1", "R3"]; arm = arm(ai); nexttile; hold on;
        for k = 1:numel(cals)
            z = R(R.system == s & R.arm == arm & R.cal == cals(k), :);
            if height(z) > 0, plot(z.mean_pred, z.observed, '-o', 'LineWidth', 1.0, 'MarkerSize', 4); end
        end
        plot([0 1], [0 1], 'k--'); xlabel('mean predicted probability'); ylabel('observed frequency');
        title(sprintf('%s %s reliability', s, arm)); grid on; xlim([0 1]); ylim([0 1]);
        legend({'C0 raw','C1 Platt','C2 isotonic'}, 'Location', 'best');
    end
end
sgtitle('Figure 4. Reliability before and after calibration (SEALED primary)');
saveAll(fig, 'Figure4_reliability_calibration');

%% Figure 5: time window x representation heatmap
H = readtable(fullfile(dataDir, 'fig5_window_heatmap.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1100 520]); tiledlayout(1, 2, 'Padding', 'compact');
settings = ["L32", "primary", "L128"]; labels = {'L=32','L=64','L=128'};
for si = 1:2
    s = sysList(si); nexttile; M = NaN(numel(arms), numel(settings));
    for j = 1:numel(arms)
        for k = 1:numel(settings)
            z = H(H.system == s & H.arm == arms(j) & H.setting == settings(k), :);
            if height(z) > 0, M(j, k) = z.brier(1); end
        end
    end
    imagesc(M); colormap(parula); colorbar; set(gca, 'XTick', 1:3, 'XTickLabel', labels, 'YTick', 1:numel(arms), 'YTickLabel', cellstr(arms));
    for j = 1:numel(arms), for k = 1:3, text(k, j, sprintf('%.4f', M(j,k)), 'HorizontalAlignment', 'center', 'Color', 'w'); end, end
    title(sprintf('%s Brier by window x arm (C1)', s)); xlabel('context window'); ylabel('representation');
end
sgtitle('Figure 5. Time-window and representation performance heat map (SEALED)');
saveAll(fig, 'Figure5_window_representation');

%% Figure 6: noise and mechanism boundary
N = readtable(fullfile(dataDir, 'fig6_shift.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1200 640]); tiledlayout(2, 2, 'Padding', 'compact');
shiftList = ["primary", "noise025", "noise050", "mech_mild", "mech_severe"];
shiftLabels = {'nominal','noise .25','noise .50','mech mild','mech severe'};
for si = 1:2
    s = sysList(si);
    for ai = 1:2
        arm = ["R1", "R3"]; arm = arm(ai); nexttile; hold on; vals = NaN(1, numel(shiftList));
        for k = 1:numel(shiftList)
            z = N(N.system == s & N.arm == arm & N.setting == shiftList(k), :);
            if height(z) > 0, vals(k) = z.brier(1); end
        end
        plot(1:numel(shiftList), vals, '-o', 'LineWidth', 1.2); set(gca, 'XTick', 1:numel(shiftList), 'XTickLabel', shiftLabels);
        ylabel('Brier score'); title(sprintf('%s %s degradation boundary', s, arm)); grid on;
        xtickangle(35);
    end
end
sgtitle('Figure 6. Observation-noise and mechanism-shift boundary (C1, single-factor layers)');
saveAll(fig, 'Figure6_noise_mechanism');

%% Figure 7: risk-coverage and lead time
RC = readtable(fullfile(dataDir, 'fig7_risk_coverage.csv'), 'TextType', 'string');
LD = readtable(fullfile(dataDir, 'fig7_lead_time.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1300 760]); tiledlayout(2, 2, 'Padding', 'compact');
for si = 1:2
    s = sysList(si); nexttile; hold on;
    for ai = 1:2
        arm = ["R1", "R3"]; arm = arm(ai); z = RC(RC.system == s & RC.arm == arm, :); z = sortrows(z, 'coverage');
        plot(z.coverage, z.risk_brier, '-o', 'MarkerSize', 3, 'LineWidth', 1.1);
    end
    xlabel('coverage'); ylabel('Brier risk on accepted'); title(sprintf('%s risk-coverage (C1)', s)); grid on; xlim([0 1]);
    legend({'R1','R3'}, 'Location', 'best');
    nexttile; hold on;
    vals = []; for ai = 1:2
        arm = ["R1", "R3"]; arm = arm(ai); z = LD(LD.system == s & LD.arm == arm, :);
        if height(z) > 0, vals = [vals; z.lead_median_all(1), z.lead_median_detected(1)]; else, vals = [vals; NaN NaN]; end
    end
    bar(vals); xticklabels({'R1','R3'}); ylabel('median lead time (steps)'); title(sprintf('%s event lead time', s)); grid on;
    legend({'all events','detected alarms'}, 'Location', 'best');
end
sgtitle('Figure 7. Risk-coverage and extreme-event lead time (primary SEALED)');
saveAll(fig, 'Figure7_risk_leadtime');

%% Figure 8: cross-system transfer / negative transfer
F = readtable(fullfile(dataDir, 'fig8_transfer.csv'), 'TextType', 'string');
fig = figure('Visible', 'off', 'Position', [100 100 1100 500]); tiledlayout(1, 2, 'Padding', 'compact');
sources = ["S01", "S02"];
for panel = 1:2
    nexttile; hold on; M = NaN(numel(arms), numel(sources));
    for j = 1:numel(arms)
        for k = 1:numel(sources)
            z = F(F.source == sources(k) & F.arm == arms(j), :);
            if height(z) > 0
                if panel == 1, M(j, k) = z.brier(1); else, M(j, k) = z.pr_auc(1); end
            end
        end
    end
    bar(M); xticklabels(cellstr(arms)); set(gca, 'XTick', 1:numel(arms), 'XTickLabel', cellstr(arms));
    if panel == 1, ylabel('Brier score'); title('S03 Brier by source/arm'); else, ylabel('PR-AUC'); title('S03 PR-AUC by source/arm'); end
    legend({'source S01','source S02'}, 'Location', 'best'); grid on;
end
sgtitle('Figure 8. Cross-system transfer to S03: source-frozen representations, heads and calibrators');
saveAll(fig, 'Figure8_cross_system_transfer');

fprintf('REHO_EE02_MATLAB_PLOTS_OK\n'); diary off;
end

function save_figure(fig, figDir, name)
pngFile = fullfile(figDir, [name '.png']);
pdfFile = fullfile(figDir, [name '.pdf']);
figFile = fullfile(figDir, [name '.fig']);
exportgraphics(fig, pngFile, 'Resolution', 600);
exportgraphics(fig, pdfFile, 'ContentType', 'vector');
savefig(fig, figFile);
fprintf('SAVED %s\n', name); close(fig);
end
