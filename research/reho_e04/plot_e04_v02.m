function plot_e04(root,out,ids)
if nargin<3, ids=1:7; end
if ~isfolder(out), mkdir(out); end
diary(fullfile(out,'diary.txt')); guard=onCleanup(@()diary('off'));
tic; fprintf('Reho E04 v0.2 | MATLAB %s | %s UTC\n',version,string(datetime('now','TimeZone','UTC')));
reg=jsondecode(fileread(fullfile(root,'preregistration.json')));
fprintf('Source %s protocol %s\n',reg.git,reg.protocol);
[status,msg]=system(sprintf('python3 figure_inputs.py "%s" "%s"',root,out)); assert(status==0,msg);
read=@(name)readtable(fullfile(root,'sealed',[name '.csv']),'TextType','string');
a=read('grid'); d=read('diagnosis'); r=read('risk'); u=read('policy');
ps=[.025 .05 .10 .20]; names=["40 steps" "20 steps" "10 steps" "5 steps"];
colors=[.04 .24 .40;.01 .56 .53;.84 .35 .16;.53 .34 .63;.30 .30 .30];
for n=ids
 f=figure('Visible','off','Color','white','Units','inches','Position',[1 1 9.6 4.85],...
 'DefaultAxesFontSize',10,'DefaultAxesFontName','Arial','DefaultAxesColorOrder',colors,...
 'DefaultLineLineWidth',1.9,'DefaultAxesBox','off','DefaultAxesTickDir','out');
 set(f,'PaperPositionMode','auto','Renderer','painters');
 layout=tiledlayout(f,1+(n==2||n==4||n==7),2,'Padding','compact','TileSpacing','compact');
 switch n
 case 1
  for j=1:2
   nexttile; hold on
   for k=1:4
    b=a(a.p==ps(k)&a.sigma==1&a.arm=="A1",:);
    if j==1, t=0:64;plot(t,(1-2*ps(k)).^t);else, plot(b.h,100*b.gain,'-o');end
   end
   if j==1, title('Latent state memory');ylabel('Correlation');legend(names,'Box','off');else
    title('Filtered skill at \sigma = 1');ylabel('ES gain vs A0 (%)');yline(0,':');end
   xlabel('Horizon (steps)');grid on
  end
 case 2
  labels=["A1 gain (%)" "A3 gain (%)" "A4 gain (%)" "A4 minus A3 (ES)"];
  for j=1:4
   ax=nexttile; arms=["A1" "A3" "A4" "A4"]; b=a(a.arm==arms(j)&a.h==32,:);
   if j==4,v=b.id_gap;else,v=100*b.gain;end
   m=reshape(v,3,4); hold(ax,'on');axis([.5 4.5 .5 3.5]);set(ax,'YDir','reverse');
   for k=1:12
    [y,x]=ind2sub([3,4],k);w=(v(k)-min(v))/(max(v)-min(v));
    rectangle('Position',[x-.5 y-.5 1 1],'FaceColor',(1-w)*[.94 .97 .99]+w*[.22 .72 .67],'EdgeColor','none');
   end
   set(ax,'XTick',1:4,'XTickLabel',string(ps),'YTick',1:3,'YTickLabel',["1" "3" "5"]);
   for k=1:12, [y,x]=ind2sub([3,4],k);text(x,y,sprintf('%.2f',m(k)),'HorizontalAlignment','center');end
   ylabel('\sigma');xlabel('Switch probability');title(labels(j))
  end
 case 3
  for j=1:2
   nexttile; v=zeros(8,3);
   for k=1:3,v(:,k)=d.timely(d.method=="M"+string(j+1)&d.window==2^(4+k));end
   bar(0:7,v);yline(24,'--');xticks(0:7);ylim([0 34]);ylabel('Timely calls out of 32');xlabel('Mechanism group');
   ttl=["M2   Known candidates" "M3   Fitted candidates"];title(ttl(j))
   if j==1,legend("32 steps","64 steps","128 steps",'Location','southoutside','Orientation','horizontal','Box','off');end
  end
 case 4
  mat=readmatrix(fullfile(out,'post.csv')); groups=[1 2 3 6];
  for g=groups
   nexttile; v=mat(mat(:,1)==g,:);plot(v(:,2),v(:,[3 5 4]));xline(320,':');yline(.8,'--');ylim([0 1.04]);xlim([220 640]);
   ylabel('Mean posterior');title(sprintf('G%d   |   32 worlds',g));xlabel('Time step');
   if g==1,lg=legend('M2 true class','M3 true class','M2 stable','Orientation','horizontal','Box','off');lg.Layout.Tile='south';end
  end
 case 5
  ar=["A4" "C3" "C5_90" "C5_50" "C2" "C4"];labs=["C1" "Copy" "r=.9" "r=.5" "Pair" "Fusion"];
  b=a(a.sigma==3&a.p==.025&a.h==32,:);[~,id]=ismember(ar,b.arm);
  for j=1:2
   nexttile;if j==1, bar(b.brier(id));title('State Brier score');else
   bar(100*(1-b.es(id)/b.es(id(1))),'FaceColor',colors(2,:));title('ES gain vs C1 (%)');yline(5,'--','Gate');ylim([0 5.8]);end
   xticks(1:6);xticklabels(labs);xtickangle(30);xlabel('Slow switching, \sigma = 3');grid on
  end
 case 6
  nexttile;v=u(u.primary==1&u.policy=="D3",:);ax=gca;colororder(ax,colors);bar(table2array(v(:,10:14))/160,'stacked');
  labs=["40 / 1" "40 / 3" "5 / 1" "5 / 3"];xticklabels(labs);xlabel('Mean duration / noise SD');ylabel('Origin fraction');title('D3 horizons including fallback');
  legend('4','8','16','32','64','Location','southoutside','Orientation','horizontal','Box','off');
  nexttile;hold on
  for k=1:4,b=r(r.sigma==v.sigma(k)&r.p==v.p(k)&r.kept>0,:);plot(b.coverage,b.miss,'-o');end
  legend(labs,'Location','southoutside','Orientation','horizontal','Box','off');xlabel('Fraction retained');ylabel('Interval miss fraction');title('D2 risk under confidence cuts');grid on
 case 7
  mat=readmatrix(fullfile(out,'examples.csv')); labs=["Correct G1" "Wrong G2" "Unknown G3" "Missed G6 by 128"];
  for j=1:4
   nexttile;v=mat(mat(:,1)==j-1,:);plot(v(:,3),v(:,4),'LineWidth',.75);hold on;stairs(v(:,3),v(:,5));xline(320,':');xline(351,'--');
   xlim([256 447]);title(sprintf('%s  |  world %d',labs(j),v(1,2)));xlabel('Time step');ylabel('Observation / state')
  end
 end
 file=fullfile(out,sprintf('Figure_%02d',n)); savefig(f,[file '.fig']);
 print(f,[file '.png'],'-dpng','-r600');exportgraphics(f,[file '.pdf'],'ContentType','vector','BackgroundColor','white');
 fprintf('Figure %d saved at %.2fs\n',n,toc);close(f);
end
fprintf('REHO_E04_V02_MATLAB_OK\n'); fprintf('COMPLETE %d FIG PNG600 PDF | %.3f seconds\n',numel(ids),toc);
end
