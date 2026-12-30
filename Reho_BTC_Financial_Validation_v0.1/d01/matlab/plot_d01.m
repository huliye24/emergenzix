function plot_d01(input_dir, out_dir)
if nargin<1, input_dir=fullfile(fileparts(mfilename('fullpath')),'inputs'); end
if nargin<2, out_dir=fullfile(fileparts(mfilename('fullpath')),'..','figures'); end
if ~exist(out_dir,'dir'), mkdir(out_dir); end
diary(fullfile(out_dir,'diary.txt')); tic;
fprintf('Reho BTC-D01 audit figures | MATLAB %s | %s UTC\n',version,string(datetime('now','TimeZone','UTC')));
set(groot,'DefaultAxesFontName','Arial','DefaultAxesFontSize',10,'DefaultAxesGridAlpha',0.18); colororder([0.04 0.24 0.40;0.01 0.56 0.53;0.84 0.35 0.16;0.53 0.34 0.63]);
S=readtable(fullfile(input_dir,'coverage_segments.csv'),'TextType','string','VariableNamingRule','preserve');
f=figure('Position',[60 60 1100 430]); hold on;
for i=1:height(S), barh(i,S.end_day(i)-S.start_day(i),1,'FaceColor',[0.04 0.24 0.40]); end
G=readtable(fullfile(input_dir,'gap_events_matlab.csv'),'TextType','string','VariableNamingRule','preserve'); scatter(G.gap_day,interp1(1:height(S),1:height(S),G.gap_day,'nearest','extrap'),25,[0.84 0.35 0.16],'filled');
xlabel('days since 2017-08-17'); ylabel('continuous segment id'); title('D01-B historical coverage timeline with declared gaps'); grid on;
save_fig(f,out_dir,'D01_Figure_01_coverage_timeline');
f=figure('Position',[60 60 900 430]); histogram(G.gap_hours,0:4:64); xlabel('gap length (hours)'); ylabel('count'); title('D01-B declared gap distribution (no fill)'); grid on; save_fig(f,out_dir,'D01_Figure_02_gap_distribution');
L=readtable(fullfile(input_dir,'late_events_matlab.csv'),'TextType','string','VariableNamingRule','preserve');
f=figure('Position',[60 60 900 430]); bar(L.order,L.delay_hours); xlabel('late record'); ylabel('available\_at - close\_time (hours)'); title('D01-B late availability distribution (11 records)'); grid on; save_fig(f,out_dir,'D01_Figure_03_late_availability');
Y=readtable(fullfile(input_dir,'synthetic_sensitivity.csv'),'TextType','string','VariableNamingRule','preserve');
f=figure('Position',[60 60 1100 760]); tiledlayout(3,1,'Padding','compact','TileSpacing','compact');
k=string(Y.kind); x=Y.parameter; u=Y.unknown_fraction; kinds=["random_missing","contiguous_gap","delay_bars"]; titles=["random missing rate","contiguous gap length (bars)","delay lag (bars)"];
for j=1:3
 nexttile; hold on; m=k==kinds(j); [xx,o]=sort(x(m)); um=u(m); plot(xx,um(o),'-o','MarkerFaceColor','auto'); xlabel(titles(j)); ylabel('unknown fraction'); title('Synthetic-only D01-C sensitivity'); grid on;
end
save_fig(f,out_dir,'D01_Figure_04_synthetic_sensitivity'); diary off;
    function save_fig(fig,out,name)
        exportgraphics(fig,fullfile(out,[name '.pdf']),'ContentType','vector'); exportgraphics(fig,fullfile(out,[name '.png']),'Resolution',600); savefig(fig,fullfile(out,[name '.fig'])); fprintf('%s saved\n',name);
    end
end
