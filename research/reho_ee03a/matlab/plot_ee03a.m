function plot_ee03a(input_dir, out_dir)
% REHO EE03-A | eight figures from frozen CSV inputs | MATLAB R2023b
if nargin < 1, input_dir = fullfile(fileparts(mfilename('fullpath')), 'inputs'); end
if nargin < 2, out_dir = fullfile(fileparts(mfilename('fullpath')), '..', 'figures'); end
if ~exist(out_dir, 'dir'), mkdir(out_dir); end
diary(fullfile(out_dir, 'diary.txt')); tic;
fprintf('Reho EE03-A | MATLAB %s | %s UTC\n', version, string(datetime('now', 'TimeZone', 'UTC')));
colororder([0.04 0.24 0.40; 0.01 0.56 0.53; 0.84 0.35 0.16; 0.53 0.34 0.63; 0.30 0.30 0.30]);
set(groot, 'DefaultAxesFontName', 'Arial', 'DefaultAxesFontSize', 10, 'DefaultLineLineWidth', 1.4, 'DefaultAxesGridAlpha', 0.18);

% 1 raw trace and one event window with the same true label
tr = readtable(fullfile(input_dir, 'figure1_trajectory_ee03a.csv'), 'TextType', 'string');
win = readtable(fullfile(input_dir, 'figure1_window_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1250 430]); nexttile;
plot(tr.t, tr.clean, 'Color', [0.04 0.24 0.40], 'LineWidth', 1.2); hold on;
plot(tr.t, tr.noisy_n3, 'Color', [0.84 0.35 0.16 0.55], 'LineWidth', 0.8);
yline(win.threshold(1), 'k--'); xlabel('Time step'); ylabel('Observation'); title('S01 clean truth and N3 noisy history'); grid on;
legend({'clean true observation', 'N3 noisy observation', 'q99 threshold'}, 'Location', 'best');
nexttile; idx = win.is_history == 1; plot(win.t(idx), win.clean(idx), 'Color', [0.04 0.24 0.40], 'LineWidth', 1.4); hold on;
plot(win.t(idx), win.noisy_n3(idx), 'Color', [0.84 0.35 0.16], 'LineWidth', 1.1);
j = win.is_future == 1; plot(win.t(j), win.clean(j), 'Color', [0.01 0.56 0.53], 'LineWidth', 1.4);
xline(win.origin(1), 'k:'); yline(win.threshold(1), 'k--'); xlabel('Time step'); ylabel('Observation');
title(sprintf('One fixed origin: history + future, label=%d', win.label(1))); grid on;
save_fig(f, out_dir, 'Figure_01');

% 2 noise intensity and representation failure boundary
nc = readtable(fullfile(input_dir, 'noise_curve_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1050 430]); tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
systems = {'S01', 'S02'};
for si = 1:numel(systems)
  s = systems{si}; d = nc(nc.system == s & ismember(nc.arm, {'R1_C1', 'R4_C1'}), :);
  q1 = d(d.arm == 'R1_C1', :); q4 = d(d.arm == 'R4_C1', :);
  l1 = str2double(extractAfter(string(q1.setting), 'N')); l4 = str2double(extractAfter(string(q4.setting), 'N'));
  [l1, o1] = sort(l1); [l4, o4] = sort(l4);
  rel = (1 - q4.brier(o4) ./ q1.brier(o1)) * 100;
  apdiff = q4.pr_auc(o4) - q1.pr_auc(o1);
  nexttile; yyaxis left; plot(l1, rel, '-o', 'MarkerFaceColor', 'auto'); ylabel('relative Brier skill (%)'); ylim([-100 100]);
  yyaxis right; plot(l4, apdiff, '-s', 'MarkerFaceColor', 'auto'); ylabel('AP difference (R4 - R1)');
  yline(0, 'k-'); xlabel('noise level (fraction of TRAIN SD)'); title(['Noise boundary ' s]); grid on;
  legend({'relative Brier skill', 'AP difference'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_02');

% 3 same-domain vs cross-domain Brier / Log Loss
m = readtable(fullfile(input_dir, 'metrics_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1100 430]);
same = m(m.system ~= "S03" & m.setting == "N0" & ismember(m.arm, {'R1_C1', 'R4_C1'}), :);
cross = m(m.system == "S03" & ismember(m.arm, {'R1_C1_S01', 'R4_C1_S01', 'R1_C1_S02', 'R4_C1_S02'}), :);
nexttile; hold on;
labels = {}; vals = [];
for k = 1:height(same)
  if mod(k - 1, 2) == 0, labels{end + 1} = [char(string(same.system(k))) ' ' char(string(same.arm(k)))]; end
  vals(end + 1) = same.brier(k);
end
bar(vals); set(gca, 'XTick', 1:numel(vals), 'XTickLabel', labels, 'XTickLabelRotation', 35); ylabel('Brier'); title('Same-domain N0 (R1 vs R4)'); grid on;
nexttile; hold on;
xx = 1:height(cross); bar(cross.brier); set(gca, 'XTick', xx, 'XTickLabel', string(cross.arm), 'XTickLabelRotation', 35); ylabel('Brier'); title('S03 zero-shot cross-system'); grid on;
save_fig(f, out_dir, 'Figure_03');

% 4 representation space and domain distances
rep = readtable(fullfile(input_dir, 'representation_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 650 560]); gscatter(rep.pc1, rep.pc2, rep.system, [0.04 0.24 0.40; 0.01 0.56 0.53; 0.84 0.35 0.16], 'o', 5);
xlabel('PC1 (R4 scale-normalized delay features)'); ylabel('PC2'); title('Representation space: domain separation'); grid on; legend('Location', 'best');
save_fig(f, out_dir, 'Figure_04');

% 5 transfer and few-shot learning curves
fs = readtable(fullfile(input_dir, 'fewshot_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1000 420]);
tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  s = string(systems{si}); d = fs(fs.source == s, :); [lab, o] = sort(d.labels); nexttile; hold on;
  plot(lab, d.brier(o), '-o', 'Color', [0.04 0.24 0.40], 'MarkerFaceColor', [0.04 0.24 0.40]);
  yline(mean(m.brier(m.system == "S03" & m.arm == "R4_C1_" + s)), 'k:', 'zero-shot baseline');
  xlabel('target-dev labels (few-shot)'); ylabel('Brier on S03 SEALED'); title(['R5-R4 from source ' char(s)]); grid on;
end
save_fig(f, out_dir, 'Figure_05');

% 6 calibration reliability
cc = readtable(fullfile(input_dir, 'calibration_curve_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1000 430]);
tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  s = string(systems{si}); nexttile; hold on;
  for arm = ["R1_C1", "R4_C1"]
    d = cc(cc.system == s & cc.arm == arm, :); [pred, o] = sort(d.predicted);
    plot([0 1], [0 1], 'k--'); plot(pred, d.observed(o), '-o', 'MarkerFaceColor', 'auto');
  end
  xlabel('predicted probability'); ylabel('observed event rate'); xlim([0 1]); ylim([0 1]); title(['Calibration ' char(s) ' N0']); grid on;
  legend({'ideal', 'R1-C1', 'R4-C1'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_06');

% 7 risk-coverage-miss 3D
rk = readtable(fullfile(input_dir, 'risk_coverage_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1100 450]);
tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  s = string(systems{si}); nexttile; hold on; grid on; view(35, 25);
  for strat = ["U1", "U2", "U3"]
    d = rk(rk.system == s & rk.strategy == strat, :); [cov, o] = sort(d.coverage);
    plot3(cov, d.brier(o), d.missed(o), '-o', 'MarkerFaceColor', 'auto');
  end
  xlabel('coverage'); ylabel('Brier (full sample)'); zlabel('missed event fraction'); title(['N3 risk-coverage-miss ' char(s)]);
  legend({'U1', 'U2', 'U3'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_07');

% 8 lead-time before/after review
lt = readtable(fullfile(input_dir, 'leadtime_ee03a.csv'), 'TextType', 'string');
f = figure('Position', [60 60 1050 430]);
tiledlayout(1, 2, 'Padding', 'compact', 'TileSpacing', 'compact');
for si = 1:2
  s = string(systems{si}); d = lt(lt.system == s, :); nexttile; hold on;
  a = d.tau(d.U0_alarm == 1); b = d.tau(d.U3_alarm == 1);
  histogram(a, 0.5:1:16.5, 'FaceAlpha', 0.45, 'FaceColor', [0.84 0.35 0.16]);
  histogram(b, 0.5:1:16.5, 'FaceAlpha', 0.45, 'FaceColor', [0.01 0.56 0.53]);
  xlabel('lead time in future steps (tau of first exceedance)'); ylabel('event count'); title(['N3 alarms: U0 vs U3 ' char(s)]); grid on;
  legend({'before review (U0)', 'after review (U3)'}, 'Location', 'best');
end
save_fig(f, out_dir, 'Figure_08');
diary off;

    function save_fig(fig, out, name)
        exportgraphics(fig, fullfile(out, [name '.pdf']), 'ContentType', 'vector');
        exportgraphics(fig, fullfile(out, [name '.png']), 'Resolution', 600);
        savefig(fig, fullfile(out, [name '.fig']));
        fprintf('%s saved\n', name);
    end
end
