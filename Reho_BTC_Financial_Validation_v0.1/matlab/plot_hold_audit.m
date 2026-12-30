function plot_hold_audit(input_dir, out_dir)
% Preflight HOLD audit figures only. These are NOT financial performance figures.
if nargin < 1, input_dir = fullfile(fileparts(mfilename('fullpath')), '..', 'audit'); end
if nargin < 2, out_dir = fullfile(fileparts(mfilename('fullpath')), '..', 'figures'); end
if ~exist(out_dir, 'dir'), mkdir(out_dir); end
diary(fullfile(out_dir, 'diary.txt')); tic;
fprintf('Reho BTC-F preflight HOLD audit | MATLAB %s | %s UTC\n', version, string(datetime('now','TimeZone','UTC')));
set(groot,'DefaultAxesFontName','Arial','DefaultAxesFontSize',10,'DefaultAxesGridAlpha',0.18);
colororder([0.04 0.24 0.40; 0.01 0.56 0.53; 0.84 0.35 0.16; 0.53 0.34 0.63; 0.30 0.30 0.30]);

% 1 coverage by year
t = readtable(fullfile(input_dir,'year_counts.csv'),'TextType','string','VariableNamingRule','preserve'); f=figure('Position',[60 60 900 430]); bar(t.year,t.bars); xlabel('Year'); ylabel('4h bars'); title('HOLD audit: BTC 4h artifact coverage by year'); grid on; save_fig(f,out_dir,'Hold_Figure_01_coverage_years');

% 2 declared gaps
t = readtable(fullfile(input_dir,'gap_hist.csv'),'TextType','string','VariableNamingRule','preserve'); f=figure('Position',[60 60 850 430]); bar(t.gap_hours,t.count); xlabel('Gap length (hours)'); ylabel('Count'); title('HOLD audit: declared gaps > 4h (no fill)'); grid on; save_fig(f,out_dir,'Hold_Figure_02_declared_gaps');

% 3 availability lag
t = readtable(fullfile(input_dir,'availability_lag.csv'),'TextType','string','VariableNamingRule','preserve'); f=figure('Position',[60 60 850 430]); histogram(t.lag_hours); xlabel('available\_at minus close\_time (hours)'); ylabel('Bars'); title('HOLD audit: availability lag metadata'); grid on; save_fig(f,out_dir,'Hold_Figure_03_availability_lag');

% 4 gate status
t = readtable(fullfile(input_dir,'gate_status.csv'),'TextType','string','VariableNamingRule','preserve'); v=zeros(height(t),1); st=string(t{:,2}); for i=1:height(t), if st(i)=="HOLD", v(i)=0; elseif st(i)=="PASS_WITH_GAPS", v(i)=0.5; else, v(i)=1; end; end
f=figure('Position',[60 60 1050 430]); bar(v); set(gca,'XTick',1:height(t),'XTickLabel',cellstr(string(t{:,1})),'XTickLabelRotation',35); ylim([0 1]); ylabel('0=HOLD, 0.5=PASS_WITH_GAPS, 1=PASS'); title('HOLD audit: preflight gates'); grid on; save_fig(f,out_dir,'Hold_Figure_04_gate_status');

% 5 reference status
t = readtable(fullfile(input_dir,'reference_status.csv'),'TextType','string','VariableNamingRule','preserve'); f=figure('Position',[60 60 1050 430]); x=1:height(t); bar(x, contains(string(t{:,2}),'OPEN')); set(gca,'XTick',x,'XTickLabel',cellstr(string(t{:,1})),'XTickLabelRotation',35); ylabel('OPEN indicator'); title('HOLD audit: referenced issue/PR gates'); grid on; save_fig(f,out_dir,'Hold_Figure_05_reference_status');

% 6 stage status
t = readtable(fullfile(input_dir,'stage_status.csv'),'TextType','string','VariableNamingRule','preserve'); f=figure('Position',[60 60 800 430]); bar(ones(height(t),1)); set(gca,'XTick',1:height(t),'XTickLabel',cellstr(string(t{:,1}))); ylim([0 1.2]); ylabel('Executed indicator'); title('HOLD audit: F01-F04 not executed'); grid on; save_fig(f,out_dir,'Hold_Figure_06_stage_status');

% 7 quality counts
t = readtable(fullfile(input_dir,'quality_counts.csv'),'TextType','string','VariableNamingRule','preserve'); f=figure('Position',[60 60 900 430]); bar(t{:,2}); set(gca,'XTick',1:height(t),'XTickLabel',cellstr(string(t{:,1})),'XTickLabelRotation',35); set(gca,'YScale','log'); ylabel('Count (log scale)'); title('HOLD audit: artifact quality counts'); grid on; save_fig(f,out_dir,'Hold_Figure_07_quality_counts');

% 8 deliverable status
t = readtable(fullfile(input_dir,'deliverable_status.csv'),'TextType','string','VariableNamingRule','preserve'); f=figure('Position',[60 60 1000 430]); bar(ones(height(t),1)); set(gca,'XTick',1:height(t),'XTickLabel',cellstr(string(t{:,1})),'XTickLabelRotation',35); ylim([0 1.2]); ylabel('Artifact present indicator'); title('HOLD package: deliverables status'); grid on; save_fig(f,out_dir,'Hold_Figure_08_deliverables');
diary off;
    function save_fig(fig,out,name)
        exportgraphics(fig,fullfile(out,[name '.pdf']),'ContentType','vector');
        exportgraphics(fig,fullfile(out,[name '.png']),'Resolution',600);
        savefig(fig,fullfile(out,[name '.fig']));
        fprintf('%s saved\n',name);
    end
end
