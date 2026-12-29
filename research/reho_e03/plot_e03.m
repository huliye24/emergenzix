function plot_e03(dataDir, outputDir)
% Reho E03 MATLAB analysis figures (R2023b). Reads verified E03 CSVs only.
if nargin < 1, dataDir = pwd; end
if nargin < 2, outputDir = fullfile(dataDir, 'figures_matlab'); end
if ~exist(outputDir, 'dir'), mkdir(outputDir); end
blue = [0.18 0.38 0.62]; orange = [0.80 0.42 0.12]; green = [0.20 0.55 0.35];

T = readtable(fullfile(dataDir, 'grid_summary.csv'), 'TextType', 'string');
pVals = [0.025 0.05 0.10 0.20 0.50];
sigRows = [5 3 2 1 0.5];           % bottom-to-top in the heatmap; SNR 0.16 .. 1.60
hs = [4 16 32];

% ---------- Figure 1: boundary heatmaps at 4/16/32 ----------
fig = figure('Visible','off','Color','w','Position',[100 100 1500 470]);
tl = tiledlayout(1,3, 'TileSpacing','compact', 'Padding','compact');
for hi = 1:3
    h = hs(hi);
    G = nan(5,5); C = strings(5,5);
    for r = 1:5
        for c = 1:5
            idx = find(abs(T.p - pVals(c)) < 1e-12 & abs(T.sigma - sigRows(r)) < 1e-12 & T.kind == "grid", 1);
            G(r,c) = 100 * T.(sprintf('gain_C_B_h%d', h))(idx);
            C(r,c) = T.(sprintf('class_h%d', h))(idx);
        end
    end
    nexttile; imagesc(G); set(gca,'YDir','normal');
    colormap(gca, parula); clim([-5 40]); cb = colorbar; cb.Label.String = 'C vs B ES improvement (%)';
    xticks(1:5); xticklabels(string(round(1 ./ pVals))); xlabel('State persistence (1/p, steps)');
    yticks(1:5); yticklabels(string(round(0.8 ./ sigRows, 2))); ylabel('SNR \mu/\sigma');
    title(sprintf('h=%d%s', h, ternary(h == 16, ' (primary)', '')));
    for r = 1:5
        for c = 1:5
            if strlength(C(r,c)) == 0, continue; end
            mark = ''; if C(r,c) == "SUPPORTED", mark = '*'; elseif C(r,c) == "BELOW_PRACTICAL", mark = 'b'; elseif C(r,c) == "UNCERTAIN", mark = 'u'; end
            text(c, r, sprintf('%+.0f%s', G(r,c), mark), 'HorizontalAlignment','center', 'FontSize',8, 'Color', 'k');
        end
    end
    axis square;
end
title(tl, 'Reho E03 validity boundary: sealed C-vs-B Energy Score gain (S*=supported, b=below practical, u=uncertain)');
exportgraphics(fig, fullfile(outputDir, 'fig01_boundary_heatmap.png'), 'Resolution', 180); close(fig);

% ---------- Figure 2: SNR curves ----------
fig = figure('Visible','off','Color','w','Position',[100 100 1200 470]);
tl = tiledlayout(1,2, 'TileSpacing','compact', 'Padding','compact');
for pi = [0.025 0.20]
    p = pi;
    rows = T(T.kind == "grid" & abs(T.p - p) < 1e-12, :);
    [~, ord] = sort(rows.snr); rows = rows(ord, :);
    nexttile; plot(rows.snr, 100*rows.gain_C_B_h16, '-o', 'Color', blue, 'LineWidth', 1.5); hold on;
    plot(rows.snr, 100*rows.gain_C_D_h16, '--s', 'Color', orange, 'LineWidth', 1.2);
    yline(5, ':', '5% target', 'LineWidth', 1.1); grid on;
    xlabel('SNR \mu/\sigma'); ylabel('Relative 16-step ES improvement (%)');
    title(sprintf('SNR slice at p=%.3f', p));
    legend({'C vs B','C vs D','5% threshold'}, 'Location','best');
end
title(tl, 'Reho E03 SNR sensitivity (sealed; B=empirical, D=unconditioned HMM)');
exportgraphics(fig, fullfile(outputDir, 'fig02_snr_curves.png'), 'Resolution', 180); close(fig);

% ---------- Figure 3: persistence curves ----------
fig = figure('Visible','off','Color','w','Position',[100 100 1200 470]);
tl = tiledlayout(1,2, 'TileSpacing','compact', 'Padding','compact');
for si = [1.0 3.0]
    sig = si;
    rows = T(T.kind == "grid" & abs(T.sigma - sig) < 1e-12, :);
    [~, ord] = sort(rows.persistence); rows = rows(ord, :);
    nexttile; semilogx(rows.persistence, 100*rows.gain_C_B_h16, '-o', 'Color', blue, 'LineWidth', 1.5); hold on;
    semilogx(rows.persistence, 100*rows.gain_C_D_h16, '--s', 'Color', orange, 'LineWidth', 1.2);
    yline(5, ':', '5% target', 'LineWidth', 1.1); grid on;
    xlabel('State persistence 1/p (steps, log scale)'); ylabel('Relative 16-step ES improvement (%)');
    title(sprintf('Persistence slice at \\sigma=%.1f', sig));
    legend({'C vs B','C vs D','5% threshold'}, 'Location','best');
end
title(tl, 'Reho E03 persistence sensitivity (sealed)');
exportgraphics(fig, fullfile(outputDir, 'fig03_persistence_curves.png'), 'Resolution', 180); close(fig);

% ---------- Figure 4: mechanism confusion matrix ----------
CM = readtable(fullfile(dataDir, 'confusion_by_group.csv'), 'TextType', 'string');
classes = ["STABLE","FAST","ASYM","NOISE","COMBINED","SIGNAL_LOSS","HEAVY_TAIL","UNKNOWN"];
trueGroups = string(CM.true_group);
M = zeros(height(CM), numel(classes));
for r = 1:height(CM)
    for cj = 1:numel(classes)
        vn = "pred_" + classes(cj);
        if ismember(vn, CM.Properties.VariableNames)
            M(r,cj) = CM.(char(vn))(r);
        end
    end
end
fig = figure('Visible','off','Color','w','Position',[100 100 800 680]);
imagesc(M); colormap(gca, pink); colorbar; set(gca,'YDir','normal');
xticks(1:numel(classes)); xticklabels(classes); xtickangle(35);
yticks(1:height(CM)); yticklabels(trueGroups); set(gca,'TickLabelInterpreter','none');
xlabel('Predicted mechanism (majority POST label)'); ylabel('True injected group');
title('Sealed mechanism diagnosis confusion matrix (16 trajectories/group)');
for i = 1:size(M,1)
    for j = 1:size(M,2)
        if M(i,j) > 0, text(j,i,sprintf('%d', M(i,j)), 'HorizontalAlignment','center', 'FontSize',10, 'Color', 'k'); end
    end
end
exportgraphics(fig, fullfile(outputDir, 'fig04_mechanism_confusion.png'), 'Resolution', 180); close(fig);

% ---------- Figure 5: risk-coverage ----------
RC = readtable(fullfile(dataDir, 'risk_coverage.csv'), 'TextType', 'string');
fig = figure('Visible','off','Color','w','Position',[100 100 850 600]);
plot(RC.coverage, RC.risk, '-o', 'Color', blue, 'LineWidth', 1.5, 'MarkerSize', 5); grid on;
xlabel('Coverage (accepted structural adaptions / all POST origins)');
ylabel('Risk (wrong structural diagnosis among accepted)');
title('Reho E03 selective adaptation risk-coverage');
xlim([0 max(0.05, max(RC.coverage)*1.15)]); ylim([0 1.05]);
exportgraphics(fig, fullfile(outputDir, 'fig05_risk_coverage.png'), 'Resolution', 180); close(fig);

% ---------- Figure 6: typical failure path ----------
EP = readtable(fullfile(dataDir, 'example_paths.csv'), 'TextType', 'string');
fig = figure('Visible','off','Color','w','Position',[100 100 1200 500]);
tl = tiledlayout(1,2, 'TileSpacing','compact', 'Padding','compact');
modelsToPlot = ["B_empirical","C_hmm_filtered"];
labelsToPlot = ["B empirical","C filtered HMM"];
for mi = 1:2
    nexttile;
    v = EP(EP.group == "p0.2_s3" & EP.origin == 255 & EP.model == modelsToPlot(mi), :);
    h = v.h; fill([h; flipud(h)], [v.q05; flipud(v.q95)], blue, 'FaceAlpha', 0.18, 'EdgeColor', 'none'); hold on;
    plot(h, v.median, 'Color', blue, 'LineWidth', 1.5);
    plot(h, v.actual, 'Color', [0.75 0.10 0.10], 'LineWidth', 1.5); grid on;
    title(labelsToPlot(mi));
    xlabel('Future step'); ylabel('Cumulative standardized path');
    legend({'90% scenario band','scenario median','actual future'}, 'Location','best');
end
title(tl, 'Fast/high-noise example: p=0.20, \sigma=3, world 0, origin 255');
exportgraphics(fig, fullfile(outputDir, 'fig06_typical_failure_path.png'), 'Resolution', 180); close(fig);

fprintf('REHO_E03_MATLAB_PLOTS_OK\n');
end

function out = ternary(cond, a, b)
if cond, out = a; else, out = b; end
end
