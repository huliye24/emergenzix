function qm_figures(out)
d=readtable(fullfile(out,'metrics.csv'),'TextType','string');
z=readtable(fullfile(out,'curve.csv'));
assert(isfile(fullfile(out,'summary.json')) && isfile(fullfile(out,'ktb_receipt.json')))
dest=fullfile(out,'figures');if ~isfolder(dest),mkdir(dest),end
arms=["A0" "A1" "B_risk" "B_R" "B" "C0_cash" "C0_hold"];
names={'A0','A1','Risk only','R only','B','Cash','Hold'};
cols=[.36 .43 .52;.06 .29 .46;.63 .3 .14;.52 .36 .59;.03 .52 .44;.48 .5 .52;.72 .45 .12];
s=d(d.phase=="synthetic" & d.split=="sealed",:);
m=d(d.phase=="monte-carlo",:);
assert(height(s)>0 && height(m)>0)
kinds=["trend" "range" "switch" "shock"];
a=zeros(7,4);effect=zeros(7,4);
for j=1:7
    t=s(s.arm==arms(j),:);
    for k=1:4
        a(j,k)=100*mean(t.capture(t.kind==kinds(k)));
    end
    effect(j,:)=[mean(t.before_costs) -mean(t.fees) -mean(t.slip) mean(t.pnl)];
end
f=page();ax=axes(f);ix=[2 5 7];
b=bar(ax,a(ix,:)','grouped');
for k=1:numel(ix),b(k).FaceColor=cols(ix(k),:);end
set(ax,'XTickLabel',{'Persistent','Range','Switching','Shock'});ylabel(ax,'Signed capture (%)')
title(ax,'Direction of carried exposure   /   Sealed worlds')
legend(ax,names(ix),'Location','southoutside','Orientation','horizontal')
emit(f,dest,1)
f=page();ax=axes(f);b=bar(ax,effect,'grouped');set(ax,'XTickLabel',names)
for k=1:4,b(k).FaceColor=cols(k+1,:);end
ylabel(ax,'Mean P&L (simulated units)');title(ax,'Attribution after liquidation   /   Sealed worlds')
legend(ax,{'Gross','Fees','Slippage','Net'},'Location','southoutside','Orientation','horizontal')
emit(f,dest,2)
for q=1:2
    f=page();ax=axes(f);hold(ax,'on')
    for j=ix
        t=z(z.arm==j,:);
        if q==1,y=t.net;else,y=t.dd*100;end
        plot(ax,t.step/6,y,'Color',cols(j,:),'LineWidth',1.3)
    end
    xlabel(ax,'Elapsed days from first close')
    if q==1,ylabel(ax,'Net equity');title(ax,'Net equity   /   First sealed trend world')
    else,ylabel(ax,'Drawdown (%)');title(ax,'Drawdown   /   First sealed trend world');end
    legend(ax,names(ix),'Location','southoutside','Orientation','horizontal')
    emit(f,dest,q+2)
end
f=page();ax=axes(f);hold(ax,'on')
t=z(z.arm==2,:);
plot(ax,t.step/6,t.distance,'Color',cols(3,:),'LineWidth',1.5)
plot(ax,t.step/6,t.remaining,'--','Color',cols(2,:),'LineWidth',1.5)
plot(ax,t.step/6,t.locked,':','Color',cols(5,:),'LineWidth',2)
xlabel(ax,'Elapsed days from first close');ylabel(ax,'Simulated units')
title(ax,'Risk reconciliation   /   First sealed trend world')
legend(ax,{'Absolute distance','Remaining loss','Locked gain'},'Location','southoutside','Orientation','horizontal')
emit(f,dest,5)
f=page();ax=axes(f);hold(ax,'on')
for j=ix
    v=sort(m.final(m.arm==arms(j)));
    stairs(ax,v,(1:numel(v))/numel(v),'LineWidth',1.4,'Color',cols(j,:))
end
ylabel(ax,'Cumulative probability');xlabel(ax,'Terminal net equity')
title(ax,sprintf('Monte Carlo   /   %d paired worlds per arm',numel(v)))
legend(ax,names(ix),'Location','southoutside','Orientation','horizontal')
emit(f,dest,6)
disp('MATLAB_REPORT_COMPLETE')
end
function f=page()
f=figure('Visible','off','Color','white','Units','points','Position',[0 0 570 330]);
end
function emit(f,out,id)
p=fullfile(out,sprintf('Fig%02d',id));
set(findall(f,'Type','axes'),'TickDir','out','FontSize',10,'Box','off')
savefig(f,[p '.fig']);exportgraphics(f,[p '.pdf'],'ContentType','vector');exportgraphics(f,[p '.png'],'Resolution',600);close(f)
end
