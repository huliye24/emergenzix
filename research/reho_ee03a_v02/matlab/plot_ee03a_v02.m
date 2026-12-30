function plot_ee03a_v02(input_dir, out_dir)
if nargin < 1, input_dir = fullfile(fileparts(mfilename('fullpath')), 'inputs'); end
if nargin < 2, out_dir = fullfile(fileparts(mfilename('fullpath')), '..', 'figures'); end
if ~exist(out_dir, 'dir'), mkdir(out_dir); end
diary(fullfile(out_dir, 'diary.txt')); tic;
fprintf('Reho EE03-A v0.2 | MATLAB %s | %s UTC\n', version, string(datetime('now', 'TimeZone', 'UTC')));
colororder([0.04 0.24 0.40; 0.01 0.56 0.53; 0.84 0.35 0.16; 0.53 0.34 0.63; 0.30 0.30 0.30]);
set(groot, 'DefaultAxesFontName', 'Arial', 'DefaultAxesFontSize', 10, 'DefaultLineLineWidth', 1.4, 'DefaultAxesGridAlpha', 0.18);
systems = {'S01', 'S02'};

% 1 uncertainty selection direction
u = readtable(fullfile(input_dir, 'uncertainty_direction_v02.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1050 430]); tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  s = string(systems{si}); d = u(u.system == s, :); nexttile; hold on;
  modes = ["V0", "V2", "V3", "V4", "V5"]; vals = zeros(1, numel(modes)); allv = d.all_mean_abs_p(1);
  for k = 1:numel(modes)
    q = d(d.mode == modes(k), :); vals(k) = q.selected_mean_abs_p(1);
  end
  bar(vals); yline(allv, 'k--'); set(gca, 'XTick', 1:numel(modes), 'XTickLabel', cellstr(modes));
  ylabel('selected mean |p-0.5|'); ylim([0 0.6]); title(['Uncertainty direction ' char(s)]); grid on;
  legend({'selected rows', 'all rows'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_01');

% 2 risk-coverage-miss
rk = readtable(fullfile(input_dir, 'risk_coverage_v02.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1100 450]); tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  s = string(systems{si}); nexttile; hold on; grid on; view(35, 25);
  for mode = ["V1", "V2", "V3", "V4", "V5"]
    d = rk(rk.system == s & rk.mode == mode, :); [cov, o] = sort(d.coverage);
    plot3(cov, d.brier(o), d.missed(o), '-o', 'MarkerFaceColor', 'auto');
  end
  xlabel('coverage'); ylabel('Brier (full sample)'); zlabel('missed event fraction'); title(['N3 risk-coverage-miss ' char(s)]);
  legend({'V1', 'V2', 'V3', 'V4', 'V5'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_02');

% 3 causal review budget timeline
tl = readtable(fullfile(input_dir, 'review_timeline_v02.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1050 430]); tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  s = string(systems{si}); nexttile; hold on;
  for mode = ["V4", "V5"]
    d = tl(tl.system == s & tl.mode == mode, :); [st, o] = sort(d.start);
    plot(st, d.cum_selected(o), '-', 'LineWidth', 1.5);
  end
  maxc = max(tl.cum_selected(tl.system == s)); yline(maxc * 1.0, 'k:');
  xlabel('prediction origin time step'); ylabel('cumulative reviewed opportunities'); title(['Causal review budget ' char(s)]); grid on;
  legend({'V4 high-uncertainty review', 'V5 random review', 'final realized count'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_03');

% 4 balanced calibration before/after probability distributions
cp = readtable(fullfile(input_dir, 'calibration_predictions_1024_v02.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1050 430]); tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  src = string(systems{si}); nexttile; hold on;
  for grp = ["C1", "C4"]
    d = cp(cp.source == src & cp.group == grp & cp.labels == 1024, :);
    x = log10(max(d.p_calibrated, 1e-8)); histogram(x, 25, 'Normalization', 'probability', 'FaceAlpha', 0.45);
  end
  d0 = cp(cp.source == src, :); xline(log10(max(mean(d0.label), 1e-8)), 'k--');
  xlabel('log10 calibrated probability'); ylabel('fraction'); title(['Calibration distribution ' char(src)]); grid on;
  legend({'C1 balanced', 'C4 prior-corrected', 'true target prevalence'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_04');

% 5 calibration learning curves
cg = readtable(fullfile(input_dir, 'calibration_groups_v02.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1100 430]); tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  src = string(systems{si}); nexttile; hold on;
  for grp = ["C1", "C2", "C3", "C4", "C5"]
    q = cg(cg.source == src & cg.group == grp & cg.status == "OK", :);
    if isempty(q), continue; end
    g = groupsummary(q, 'labels', 'mean', 'brier'); [x, o] = sort(g.labels); plot(x, g.mean_brier(o), '-o', 'MarkerFaceColor', 'auto');
  end
  set(gca, 'XScale', 'log'); xlabel('calibration labels'); ylabel('target SEALED Brier'); title(['Calibration learning curve ' char(src)]); grid on;
  legend({'C1', 'C2', 'C3', 'C4', 'C5'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_05');

% 6 true target prevalence vs predicted mean
f = figure('Position', [60 60 1100 430]); tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  src = string(systems{si}); nexttile; hold on;
  groups = ["C0", "C1", "C2", "C3", "C4", "C5"];
  for k = 1:numel(groups)
    q = cg(cg.source == src & cg.group == groups(k) & cg.labels == 1024 & cg.seed == 20270415, :);
    if isempty(q), continue; end
    bar(k, q.prob_mean(1));
  end
  yline(cg.pi_target_dev(1), 'k--');
  set(gca, 'XTick', 1:numel(groups), 'XTickLabel', cellstr(groups)); set(gca, 'YScale', 'log');
  ylabel('mean predicted probability'); title(['Target prevalence ' char(src)]); grid on; legend({'predicted mean', 'DEV true prevalence'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_06');

% 7 noise robustness matrix
nm = readtable(fullfile(input_dir, 'noise_metrics_v02.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1000 430]);
levels = ["N0", "N5", "N10", "N25", "N50"];
M = zeros(2, numel(levels));
for si = 1:2
  s = string(systems{si});
  for j = 1:numel(levels)
    q = nm(nm.system == s & nm.setting == levels(j) & nm.arm == "R4_C1", :);
    if ~isempty(q), M(si, j) = q.brier(1); end
  end
end
imagesc(M); colorbar; set(gca, 'XTick', 1:numel(levels), 'XTickLabel', cellstr(levels), 'YTick', 1:2, 'YTickLabel', systems);
xlabel('history noise level'); ylabel('system'); title('v0.2 R4-C1 Brier robustness matrix'); grid on;
save_fig(f, out_dir, 'Figure_07');

% 8 v0.1 vs v0.2 paired primary Brier
vc = readtable(fullfile(input_dir, 'v01_v02_compare.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1000 430]);
q = vc(vc.setting == "N25", :); systemsx = ["S01", "S02"]; arms = ["R1_C1", "R4_C1"];
hold on; idx = 0; labels = {};
for si = 1:numel(systemsx)
  for ai = 1:numel(arms)
    qq = q(q.system == systemsx(si) & q.arm == arms(ai), :); v1 = qq.brier(qq.source == "v0.1"); v2 = qq.brier(qq.source == "v0.2");
    idx = idx + 1; bar(idx - 0.18, v1(1), 0.35); bar(idx + 0.18, v2(1), 0.35); labels{end + 1} = [char(systemsx(si)) ' ' char(arms(ai))];
  end
end
set(gca, 'XTick', 1:idx, 'XTickLabel', labels); ylabel('Brier score'); title('v0.1 vs v0.2 N3 primary Brier'); grid on;
legend({'v0.1', 'v0.2'}, 'Location', 'best');
save_fig(f, out_dir, 'Figure_08');
diary off;

    function save_fig(fig, out, name)
        exportgraphics(fig, fullfile(out, [name '.pdf']), 'ContentType', 'vector');
        exportgraphics(fig, fullfile(out, [name '.png']), 'Resolution', 600);
        savefig(fig, fullfile(out, [name '.fig']));
        fprintf('%s saved\n', name);
    end
end
