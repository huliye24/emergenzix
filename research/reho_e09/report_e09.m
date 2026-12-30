function report_e09(mode)
% Reho E09. Illustrate absolute error, matched transfer, slope uncertainty,
% negative transfer and extrapolation. Only a KTB-approved packet can publish.
root=fileparts(mfilename('fullpath'));
name='reho_e09_scaling_verified';
if strcmp(mode,'arm')
    if isempty(timerfindall('Name',name))
        t=timer('Name',name,'ExecutionMode','fixedSpacing','Period',120,...
            'StartDelay',10,'TimerFcn',@(~,~)report_e09('check'));
        start(t)
    end
    disp('E09 ARMED')
    return
end
if strcmp(mode,'fixture')
    src=fullfile(root,'fixture.json'); out=fullfile(root,'fixture');
    prefix='FIXTURE ONLY   /   ';
else
    src=fullfile(root,'validated.json'); out=fullfile(root,'report');
    prefix='';
    if ~isfile(src) || ~isfile(fullfile(root,'ktb_receipt.json'))
        if posixtime(datetime('now','TimeZone','UTC'))>1799138002
            disarm(name)
        end
        return
    end
    disarm(name)
end
if ~isfolder(out),mkdir(out),end
try
    d=jsondecode(fileread(src));
    C=d.cells; G=d.gains; F=d.fits; H=d.hold;
    labels={'Duffing','Lorenz','Van der Pol','Equal weight'};
    sizes={'7.2 M','21.8 M','44.5 M','87 M'};
    pools={'1,024','4,096','16,384','65,536'};
    colors=[.10 .28 .47;.11 .52 .53;.78 .37 .15;.46 .32 .61];
    f=page(260); lay=tiledlayout(f,1,3,'TileSpacing','compact');
    for j=0:2
        ax=nexttile(lay);hold(ax,'on')
        for v=0:4
            z=C(C(:,2)==v & C(:,3)==j,:);
            if v==0
                plot(ax,z(:,4)/1e6,z(:,9),'--','Color',[.35 .35 .35],'LineWidth',1.3)
            else
                plot(ax,z(:,4)/1e6,z(:,9),'.-','Color',colors(v,:),'LineWidth',1.3,'MarkerSize',11)
            end
        end
        set(ax,'XScale','log','XTick',[7.2 22 45 87])
        title(ax,labels{j+1});xlabel(ax,'Parameters (millions)');if j==0,ylabel(ax,'Energy score at 32');end
    end
    a=legend(ax,[{'Scratch'},pools],'Orientation','horizontal');a.Layout.Tile='south';
    emit(f,lay,out,1,prefix,'Absolute path error by source pool size')
    f=page(440);lay=tiledlayout(f,2,2,'TileSpacing','compact');
    for j=0:3
        ax=nexttile(lay);hold(ax,'on');yline(ax,0,':','Color',[.35 .35 .35],'HandleVisibility','off');
        for m=0:3
            z=G(G(:,1)==j & G(:,2)==m,:);
            errorbar(ax,z(:,3)+.052*(m-1.5),z(:,4),z(:,4)-z(:,5),z(:,6)-z(:,4),'o-',...
                'MarkerSize',3,'CapSize',3,'LineWidth',1,'Color',colors(m+1,:))
        end
        set(ax,'XLim',[.65 4.35],'XTick',1:4,'XTickLabel',pools);title(ax,labels{j+1})
        if mod(j,2)==0,ylabel(ax,'Log gain over scratch');end
        if j>1,xlabel(ax,'Independent trajectories');end
    end
    a=legend(ax,sizes,'Orientation','horizontal');a.Layout.Tile='south';
    emit(f,lay,out,2,prefix,'Transfer versus source diversity   /   pointwise 95% intervals')
    f=page(430);lay=tiledlayout(f,2,2,'TileSpacing','compact');
    scale=max(abs(G(:,4)));scale=max(1e-9,scale);
    for j=0:3
        ax=nexttile(lay);z=G(G(:,1)==j,:);
        a=reshape(z(:,4),4,4)';
        imagesc(ax,a,[-scale scale]);title(ax,labels{j+1})
        set(ax,'XTick',1:4,'XTickLabel',pools,'YTick',1:4,'YTickLabel',sizes)
        for u=1:4
            for v=1:4
                c=[.1 .15 .22];if abs(a(u,v))>.62*scale,c=[1 1 1];end
                text(ax,v,u,sprintf('%+.3g',a(u,v)),'Color',c,'FontSize',8,'HorizontalAlignment','center')
            end
        end
    end
    colormap(f,[linspace(.68,.98,90)' linspace(.24,.98,90)' linspace(.11,.98,90)';...
                linspace(.98,.04,90)' linspace(.98,.36,90)' linspace(.98,.43,90)'])
    emit(f,lay,out,3,prefix,'Signed transfer   /   negative values indicate higher error')
    f=page(280);lay=tiledlayout(f,1,3,'TileSpacing','compact');
    names={'Parameters','Trajectories','Interaction'};
    for j=1:3
        ax=nexttile(lay);hold(ax,'on');yline(ax,0,':','Color',[.4 .4 .4])
        z=F(F(:,2)==0 & F(:,3)==j,:);
        for i=1:4
            errorbar(ax,i,z(i,4),z(i,4)-z(i,5),z(i,6)-z(i,4),'o','Color',colors(i,:),...
                'MarkerFaceColor',colors(i,:),'LineWidth',1.2,'CapSize',5)
        end
        set(ax,'XLim',[.5 4.5],'XTick',1:4,'XTickLabel',labels,'XTickLabelRotation',32)
        title(ax,names{j});if j==1,ylabel(ax,'Log-gain coefficient');end
    end
    emit(f,lay,out,4,prefix,'Scaling coefficients   /   familywise 95% for pooled slopes')
    f=page(300);lay=tiledlayout(f,1,2,'TileSpacing','compact');
    names={'Largest model held out','Largest source pool held out'};
    for j=0:1
        ax=nexttile(lay);hold(ax,'on')
        z=H(H(:,2)==j,:);
        mn=min(z(:,4:5),[],'all');mx=max(z(:,4:5),[],'all');
        plot(ax,[mn mx],[mn mx],'k:','HandleVisibility','off')
        for u=0:3
            a=z(z(:,1)==u,:);
            plot(ax,a(:,5),a(:,4),'o','MarkerSize',5,'Color',colors(u+1,:))
        end
        pad=max(.000001,(mx-mn)*.13);axis(ax,'square');xlim(ax,[mn-pad mx+pad]);ylim(ax,[mn-pad mx+pad]);
        ax.XAxis.Exponent=0;ax.YAxis.Exponent=0;xtickformat(ax,'%.3g');ytickformat(ax,'%.3g');title(ax,names{j+1});xlabel(ax,'Predicted log gain');ylabel(ax,'Observed log gain')
    end
    a=legend(ax,labels,'Orientation','horizontal');a.Layout.Tile='south';
    emit(f,lay,out,5,prefix,'Extrapolation check   /   dashed line indicates agreement')
    f=page(265);lay=tiledlayout(f,1,3,'TileSpacing','compact');
    names={'State Brier','Log loss','Absolute coverage error'};
    cols=[10 11 14];
    for i=1:3
        ax=nexttile(lay);hold(ax,'on')
        for m=0:3
            z=C(C(:,1)==m,cols(i));plot(ax,0:4,mean(reshape(z,3,5),1),'.-',...
                'Color',colors(m+1,:),'LineWidth',1.2,'MarkerSize',11)
        end
        title(ax,names{i});set(ax,'XTick',0:4,'XTickLabel',[{'None'},pools],'XTickLabelRotation',32)
        xlabel(ax,'Source trajectories')
    end
    a=legend(ax,sizes,'Orientation','horizontal');a.Layout.Tile='south';
    emit(f,lay,out,6,prefix,'State and coverage diagnostics   /   lower is better')
    book=fullfile(out,'Reho_E09.xlsx');
    names={'Cells','Transfer','Fit','Extrapolation','Learning'};
    headers={{'Model','DataIndex','System','Parameters','Trajectories','ES4','ES8','ES16','ES32','Brier','LogLoss','ChangeBrier','Coverage80','AbsErr80','MAE4','MAE8','MAE16','MAE32'},...
        {'System','Model','DataIndex','LogGain','Lower95','Upper95'},...
        {'System','Metric','Coefficient','Value','Lower','Upper'},...
        {'System','Axis','Cell','Observed','Predicted'},...
        {'Task','Step','AdaptStep','TrainLoss','ValidLoss'}};
    values={C,G,F,H,d.curves};
    for i=1:5,writecell([headers{i};num2cell(values{i})],book,'Sheet',names{i}),end
    writecell({'System','0 Duffing, 1 Lorenz, 2 Van der Pol, 3 equal-weight';...
        'Model','0 through 3 in ascending parameter count';'DataIndex','0 scratch, 1 through 4 in ascending trajectory count';...
        'Metric','0 log gain, 1 log ES32';'Coefficient','0 intercept, 1 log2 parameters, 2 log2 trajectories, 3 interaction';...
        'Axis','0 largest model, 1 largest pool';'Task','20*model + 4*data index + seed index';...
        'Intervals','95% pointwise except pooled gain slopes with Bonferroni adjustment';'ValidLoss','-1 denotes no validation at that step'},book,'Sheet','Key')
    v=F(F(:,1)==3 & F(:,2)==0 & F(:,3)>0,:);
    pooled=G(G(:,1)==3,:);
    direct=H(H(:,1)==3,:);
    mae=arrayfun(@(k)mean(abs(direct(direct(:,2)==k,4)-direct(direct(:,2)==k,5))),0:1);
    for lang=1:2
        if lang==1
            titletext='Reho E09   /   Model scale and cross-system transfer';
            filename='Reho_E09_WorkingPaper.pdf';
            intro={'Do larger models or more distinct trajectories improve transfer at fixed training exposure?',...
                'Four model widths, four source pools and matched scratch controls give 80 fits across four seeds.',...
                'Every pretrained model receives 1,048,576 presentations and 800 adaptation updates.',...
                'The source mix is 50% periodic waves and 50% stochastic rotations. The target is a forced pendulum.',...
                'We evaluate 256 new worlds each for Duffing, Lorenz and Van der Pol dynamics.',...
                'The response is log (scratch ES32 / pretrained ES32). Positive values favor pretraining.',...
                'Slopes are per doubling about the geometric center. Interaction measures how the slopes change.'};
            terms={'Model size','Source diversity','Interaction'};
            flags={'negative','uncertain','positive'};
            foot={sprintf('Pooled cells with negative transfer    %d / 16',sum(pooled(:,4)<0)),...
                sprintf('Extrapolation MAE    largest model %.5f     largest pool %.5f',mae),...
                'Intervals use 10,000 paired world resamples and a familywise 95% correction for three slopes.',...
                'The intervals condition on four seeds. They do not cover new equations or seed variation.',...
                'Compute cost varies with parameter count. This is a local scaling fit on synthetic systems.',...
                'Figures 1–6 and the workbook retain all cells, including negative transfer.'};
        else
            titletext='Reho E09   /   模型规模、数据多样性与跨系统迁移';
            filename='Reho_E09_科研报告.pdf';
            intro={'研究问题　在训练样本呈现次数相同时，增加参数或独立轨迹能否提高跨系统迁移能力？',...
                '设计　四档参数、四档源域数据量和同规模从头训练对照，各四个配对种子，共八十次训练。',...
                '预算　每个预训练任务呈现 1,048,576 个样本。所有任务均在受迫摆上适配 800 步。',...
                '源域　周期波浪和随机旋转各半。数据越多，每条轨迹的重复次数越少。',...
                '封存检验　Duffing、Lorenz 和范德波尔三个系统各 256 个新世界。',...
                '主指标　从头训练与预训练的 32 步联合路径评分之比取自然对数。正值表示预训练有益。',...
                '系数　前两项表示几何中心处规模翻倍的效应。交互项刻画数据量对参数效应的影响。'};
            terms={'模型参数','独立轨迹','交互效应'};
            flags={'负向','不确定','正向'};
            foot={sprintf('平均迁移为负的组合　%d / 16',sum(pooled(:,4)<0)),...
                sprintf('留出外推的平均绝对误差　最大模型 %.5f　最大数据池 %.5f',mae),...
                '三项系数使用一万次按世界配对重抽样，整体区间置信水平为 95%。',...
                '区间以这四个种子为条件，不涵盖新方程或重新抽取训练种子造成的变化。',...
                '大模型的计算成本更高。拟合仅适用于本次合成实验范围，不能外推为普遍规律。',...
                '附图与工作簿列出所有条件，包括负迁移结果。'};
        end
        render_report(out,filename,[prefix titletext],intro,terms,flags,v,foot);
    end
    fid=fopen(fullfile(out,'success.txt'),'w');fprintf(fid,'%s %s %s',prefix,version,char(datetime('now','TimeZone','UTC')));fclose(fid);
catch err
    fid=fopen(fullfile(out,'failure.txt'),'w');fprintf(fid,'%s',getReport(err,'extended','hyperlinks','off'));fclose(fid);
end
end
function f=page(h)
f=figure('Visible','off','Color','w','Units','points','Position',[20 20 552 h]);
end
function emit(f,lay,out,i,prefix,name)
title(lay,[prefix name],'FontWeight','bold','FontSize',11)
set(findall(f,'Type','axes'),'Box','off','TickDir','out','FontSize',8)
p=fullfile(out,sprintf('Fig%02d',i));
savefig(f,[p '.fig']);exportgraphics(f,[p '.pdf'],'ContentType','vector')
exportgraphics(f,[p '.png'],'Resolution',600);close(f)
end
function disarm(name)
t=timerfindall('Name',name);
if ~isempty(t),stop(t);delete(t);end
end
