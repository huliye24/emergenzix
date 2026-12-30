function run_reho_qm01(mode)
% Reho QM01 v0.1 MATLAB reference vectors and figures.
% Usage: run_reho_qm01('reference') or run_reho_qm01('report')
if nargin < 1, mode = 'reference'; end
root = fileparts(mfilename('fullpath'));
if strcmp(mode, 'reference')
    outdir = fullfile(root, 'reference_vectors'); if ~exist(outdir,'dir'), mkdir(outdir); end
    A = [0.9 0.07 0.03; 0.08 0.84 0.08; 0.03 0.07 0.9];
    p = [0.2 0.5 0.3]; pred = p * A; lik = [0.2 0.5 2.0]; post = pred .* lik; post = post / sum(post);
    ledger = struct('final_wealth', 1.05, 'cash_benchmark', 1.0, 'overlapping_h4_extra_compounding', 0.0, ...
        'initial_risk', 10.0, 'remaining_risk', 0.0, 'locked_profit', 1.0, 'A0_remaining_risk', 1.0);
    ref = struct();
    ref.probability = struct('prior', p, 'transition', A, 'predicted', pred, 'likelihood', lik, 'posterior', post, 'posterior_sum', sum(post));
    ref.ledger = ledger; ref.fixed_hold_100_105 = ledger; ref.duplicate_event_count = 1; ref.invalid_input = 'UNKNOWN';
    f = fopen(fullfile(outdir, 'matlab_reference_vectors.json'), 'w'); fwrite(f, jsonencode(ref)); fclose(f);
    fprintf('QM01 MATLAB reference vectors written\n'); return;
end
if strcmp(mode, 'report')
    indir = fullfile(root, 'matlab', 'inputs'); outdir = fullfile(root, 'figures'); if ~exist(outdir,'dir'), mkdir(outdir); end
    diary(fullfile(outdir,'diary.txt')); tic;
    fprintf('Reho QM01 report | MATLAB %s | %s UTC\n', version, string(datetime('now','TimeZone','UTC')));
    set(groot,'DefaultAxesFontName','Arial','DefaultAxesFontSize',10,'DefaultAxesGridAlpha',0.18);
    colororder([0.04 0.24 0.40;0.01 0.56 0.53;0.84 0.35 0.16;0.53 0.34 0.63;0.30 0.30 0.30]);
    T = readtable(fullfile(indir,'qm01_state_prob_timeline.csv'),'TextType','string','VariableNamingRule','preserve');
    f = figure('Position',[60 60 1050 480]); hold on;
    plot(T.t,T.p_down,'-','LineWidth',1); plot(T.t,T.p_range,'-','LineWidth',1); plot(T.t,T.p_up,'-','LineWidth',1); plot(T.t,T.true_state/2,'k--','LineWidth',1); plot(T.t,T.failure_prob,'-.','LineWidth',1);
    xlabel('decision index'); ylabel('probability / normalized state'); title('QM01 state probability timeline (synthetic; true state normalized)'); legend({'p down','p range','p up','true state/2','failure prob'},'Location','best'); grid on; save_fig(f,outdir,'QM01_Figure_01_state_probability_timeline');
    M = readmatrix(fullfile(indir,'qm01_transition_64x64.csv')); f = figure('Position',[60 60 720 640]); imagesc(M); colorbar; xlabel('next State64 id'); ylabel('current State64 id'); title('QM01 synthetic State64 64x64 transition'); set(gca,'XTick',1:8:64,'YTick',1:8:64); save_fig(f,outdir,'QM01_Figure_02_transition_64x64');
    P = readtable(fullfile(indir,'qm01_persistence.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 900 430]); plot(P.duration,P.hazard,'-o','LineWidth',1.2); xlabel('state run length'); ylabel('estimated hazard'); title('QM01 duration-aware hypothesis failure boundary (TRAIN fit)'); grid on; save_fig(f,outdir,'QM01_Figure_03_persistence_failure');
    C = readtable(fullfile(indir,'qm01_calibration.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 850 560]); hold on; groups = unique(C.group); for i=1:numel(groups), m=C.group==groups(i); scatter(C.confidence_bin(m),C.accuracy(m),35,'filled'); end; plot([0 1],[0 1],'k--'); xlabel('confidence'); ylabel('empirical accuracy'); title('QM01 synthetic calibration curves'); legend(groups,'Location','best'); grid on; save_fig(f,outdir,'QM01_Figure_04_calibration');
    X = readtable(fullfile(indir,'qm01_counterexample.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 1000 430]); plot(X.t,X.true_state,'k-','LineWidth',1.4); hold on; plot(X.t,X.predicted_state,'-','LineWidth',1.2); plot(X.t,X.failure_prob,'-.','LineWidth',1.1); xlabel('time index'); ylabel('state / failure probability'); title('QM01 prediction vs true mechanism counterexample'); legend({'true state','predicted state','failure prob'},'Location','best'); grid on; save_fig(f,outdir,'QM01_Figure_05_counterexample');
    W = readtable(fullfile(indir,'qm01_net_wealth.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 950 450]); hold on; groups=unique(W.group); for i=1:numel(groups), m=W.group==groups(i); plot(W.t(m),W.wealth(m),'LineWidth',1.1); end; xlabel('event index'); ylabel('synthetic net wealth'); title('QM01 event-ledger net wealth (synthetic A1/B/C/F)'); legend(groups,'Location','best'); grid on; save_fig(f,outdir,'QM01_Figure_06_event_ledger_net_wealth');
    D = readtable(fullfile(indir,'qm01_drawdown.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 1000 450]); hold on; groups=unique(D.group); for i=1:numel(groups), m=D.group==groups(i); plot(D.t(m),D.drawdown(m),'LineWidth',1.0); end; xlabel('event index'); ylabel('drawdown'); title('QM01 drawdown and risk touch (synthetic)'); legend(groups,'Location','best'); grid on; save_fig(f,outdir,'QM01_Figure_07_drawdown_risk');
    K = readtable(fullfile(indir,'qm01_cost_sensitivity.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 900 450]); hold on; groups=unique(K.group); for i=1:numel(groups), m=K.group==groups(i); plot(K.cost_bps(m),K.net_wealth(m),'-o','LineWidth',1.1); end; xlabel('assumed cost bps per side'); ylabel('synthetic net wealth'); title('QM01 cost sensitivity'); legend(groups,'Location','best'); grid on; save_fig(f,outdir,'QM01_Figure_08_cost_sensitivity');
    MC = readtable(fullfile(indir,'qm01_mc_terminal.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 900 450]); hold on; groups=unique(MC.group); for i=1:numel(groups), m=MC.group==groups(i); histogram(MC.terminal_wealth(m),20,'DisplayStyle','stairs'); end; xlabel('terminal synthetic wealth'); ylabel('count'); title('QM01 Monte Carlo terminal wealth distribution'); legend(groups,'Location','best'); grid on; save_fig(f,outdir,'QM01_Figure_09_mc_terminal');
    U = readtable(fullfile(indir,'qm01_paired_utility.csv'),'TextType','string','VariableNamingRule','preserve'); f = figure('Position',[60 60 900 430]); hold on; bar(U.mean); errorbar(1:height(U),U.mean,U.mean-U.ci_low,U.ci_high-U.mean,'k.'); set(gca,'XTick',1:height(U),'XTickLabel',cellstr(U.comparison)); ylabel('paired synthetic net wealth difference'); title('QM01 paired net utility (95% CI)'); grid on; save_fig(f,outdir,'QM01_Figure_10_paired_net_utility');
    diary off;
end
end

function save_fig(fig,out,name)
    exportgraphics(fig,fullfile(out,[name '.pdf']),'ContentType','vector'); exportgraphics(fig,fullfile(out,[name '.png']),'Resolution',600); savefig(fig,fullfile(out,[name '.fig'])); fprintf('%s saved\n',name);
end
