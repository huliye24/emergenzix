function report_e08(mode)
root=fileparts(mfilename('fullpath'));
if strcmp(mode,'arm')
    if isempty(timerfindall('Name','reho_e08_verified'))
        t=timer('Name','reho_e08_verified','ExecutionMode','fixedSpacing','Period',120,...
          'StartDelay',10,'TimerFcn',@(~,~)report_e08('check'));
        start(t)
    end
    disp('E08 ARMED')
    return
end
if strcmp(mode,'fixture')
    src=fullfile(root,'fixture.json'); out=fullfile(root,'fixture');
    prefix='FIXTURE ONLY   /   ';
else
    src=fullfile(root,'validated.json'); out=fullfile(root,'report');
    prefix='';
    if ~isfile(src)
        if posixtime(datetime('now','TimeZone','UTC'))>1798868002
            disarm()
        end
        return
    end
    if ~isfile(fullfile(root,'ktb_receipt.json')),return,end
    disarm()
end
if ~isfolder(out),mkdir(out),end
try
    d=jsondecode(fileread(src));
    colors=[.31 .34 .4;.03 .37 .64;.84 .36 .07;.05 .54 .41];
    labels={'A   Scratch','B   Rotation','C   Wave','D   Mixed'};
    systems={'Duffing','Lorenz'};
    g=zeros(4,2,13);
    for j=1:4,g(j,:,:)=mean(d.summary(4*j-3:4*j,:,:),1);end
    f=newfig();
    for j=1:2
        ax=subplot(1,2,j,'Parent',f); hold(ax,'on');
        for u=0:3
            z=d.curves(d.curves(:,1)==4*u,:); z=z(z(:,2)>0,:);
            plot(ax,z(:,2),z(:,3),'Color',colors(u+1,:),'LineWidth',1.3)
        end
        if j==1
            title(ax,'Full training schedule')
        else
            xlim(ax,[0 800]);title(ax,'First 800 updates')
        end
        xlabel(ax,'Optimizer step');ylabel(ax,'Training objective');
    end
    legend(ax,labels,'Location','best'); emit(f,out,1,prefix,'Optimization   /   first paired seed')
    f=newfig();
    for j=1:2
        ax=subplot(1,2,j,'Parent',f);
        b=bar(ax,squeeze(g(:,j,[4 5 9]))','grouped');
        for u=1:4,b(u).FaceColor=colors(u,:);end
        set(ax,'XTickLabel',{'ES 32','Brier','Coverage error'})
        title(ax,systems{j});ylabel(ax,'Loss (lower is better)')
    end
    legend(ax,labels,'Location','best');emit(f,out,2,prefix,'Source ablation   /   four-seed means')
    f=newfig();ax=axes(f);hold(ax,'on')
    for u=0:3
        z=d.curves(floor(d.curves(:,1)/4)==u & d.curves(:,3)>0,:);
        [x,~,idx]=unique(z(:,3));
        plot(ax,x,accumarray(idx,z(:,5),[],@mean),'.-','Color',colors(u+1,:),'LineWidth',1.6,'MarkerSize',13)
    end
    xlabel(ax,'Adaptation updates');ylabel(ax,'Validation objective');legend(ax,labels);emit(f,out,3,prefix,'Learning efficiency   /   pendulum validation')
    f=newfig();
    ids=[4 5 9];titles={'ES 32','State Brier','Coverage error'};
    for j=1:3
        ax=subplot(1,3,j,'Parent',f);
        m=g(1,:,ids(j))-g(2:4,:,ids(j));lim=max(1e-8,max(abs(m(:))));
        imagesc(ax,m,[-lim lim]);colorbar(ax,'southoutside')
        set(ax,'XTick',1:2,'XTickLabel',systems,'YTick',1:3,'YTickLabel',{'B','C','D'})
        title(ax,titles{j})
        for a=1:3
            for b=1:2
                text(ax,b,a,sprintf('%+.3g',m(a,b)),'HorizontalAlignment','center','BackgroundColor','w','FontSize',8)
            end
        end
    end
    colormap(f,[linspace(.85,1,64)' linspace(.33,1,64)' linspace(.16,1,64)';linspace(1,.03,64)' linspace(1,.46,64)' linspace(1,.58,64)'])
    emit(f,out,4,prefix,'Transfer relative to A   /   negative values indicate harm')
    f=newfig();names={'A','B','C','D','NN','Chronos + ranks'};
    for j=1:6
        ax=subplot(2,3,j,'Parent',f);
        plot(ax,reshape(d.paths(j,2:end),32,4),'Color',[.43 .68 .82]);hold(ax,'on')
        plot(ax,d.truth,'Color',[.12 .14 .17],'LineWidth',1.4);title(ax,names{j});xlim(ax,[1 32])
        xlabel(ax,'Lead');ylabel(ax,'Normalized y')
    end
    emit(f,out,5,prefix,'Duffing world 1   /   four scenarios and observed path')
    f=newfig();
    for j=1:2
        ax=subplot(1,2,j,'Parent',f); hold(ax,'on');
        for u=0:3
            z=d.cal(d.cal(:,1)==j-1 & d.cal(:,2)==u,:);
            plot(ax,z(:,5),z(:,6),'o-','Color',colors(u+1,:),'MarkerSize',4)
        end
        plot(ax,[0 1],[0 1],'k:');axis(ax,'square');xlim(ax,[0 1]);ylim(ax,[0 1]);title(ax,systems{j})
        xlabel(ax,'Predicted state probability');ylabel(ax,'Observed frequency')
    end
    legend(ax,labels,'Location','best');emit(f,out,6,prefix,'State reliability   /   ten fixed bins')
    f=newfig();
    for j=1:2
        ax=subplot(1,2,j,'Parent',f);hold(ax,'on')
        for u=0:3
            z=d.noise(d.noise(:,1)==j-1 & d.noise(:,2)==u,:);
            plot(ax,z(:,3),z(:,5),'o-','Color',colors(u+1,:),'LineWidth',1.6)
        end
        xlabel(ax,'Observation noise scale');ylabel(ax,'Energy score at 32');title(ax,systems{j})
    end
    legend(ax,labels,'Location','best');emit(f,out,7,prefix,'Stress test   /   sensitivity to sensor noise')
    book=fullfile(out,'Reho_E08.xlsx');
    fields={'ES4','ES8','ES16','ES32','Brier','LogLoss','NoiseChangeBrier','Coverage80','AbsErr80','MAE4','MAE8','MAE16','MAE32'};
    rows={'A0','A1','A2','A3','B0','B1','B2','B3','C0','C1','C2','C3','D0','D1','D2','D3','NN','Chronos'};
    for j=1:2
        m=squeeze(d.summary(:,j,:)); m(18,5:7)=NaN;
        writecell([{'Model'} fields;rows' num2cell(m)],book,'Sheet',systems{j})
    end
    writecell([{'System0','Group0','Reference0','Metric0','Gain','Lower','Upper'};num2cell(d.effects)],book,'Sheet','Paired')
    writematrix(d.curves,book,'Sheet','Learning');writematrix(d.cal,book,'Sheet','Reliability');writematrix(d.noise,book,'Sheet','Stress')
    v=d.effects(d.effects(:,2)==2 & d.effects(:,3)==1,:);
    decision="NOT SUPPORTED"; zh="未获支持";
    if all(v(:,6)>0),decision="SUPPORTED";zh="获得支持";end
    for lang=1:2
        if lang==1
            titletext='Reho E08   |   Transfer from synthetic waves';
            filename='Reho_E08_WorkingPaper.pdf';
            body={'Question   Does wave pretraining improve transfer relative to stochastic rotation?',...
              'Design   Four seeds per arm, identical forced-pendulum adaptation. Two held-out systems.',...
              'A  scratch     B  rotation     C  wave     D  equal mixture.  Each system has 256 worlds.',...
              'Methods   A patch transformer generates correlated Gaussian paths and two binary scores.',...
              'Reference forecasts use phase neighbors and Chronos-Bolt with empirical rank coupling.',...
              'Results   B minus C loss. Positive values favor waves. Paired world bootstrap, 10,000 draws.',...
              'Metric order   joint ES at 32, state Brier, absolute error of within-world 80% coverage.'};
            foot={['Primary test   ' char(decision)],'All six lower bounds must exceed zero. Intervals condition on four seeds.',...
                'Transfer is limited to the simulated equations. Noise shifts do not establish structural change.',...
                'No financial data or inference. See the workbook for negative effects and all controls.'};
        else
            titletext='Reho E08   |   合成波浪预训练与跨系统迁移';
            filename='Reho_E08_科研报告.pdf';
            body={'问题　波浪预训练能否比非波浪预训练更好地迁移到未见系统？',...
              '设计　四组各四个种子，在相同的受迫摆样本上适配。两个封存系统各含 256 个世界。',...
              '分组　A 从头训练，B 随机旋转，C 周期波浪，D 两种源域等量混合。',...
              '方法　分块时序模型输出相关高斯路径、状态方向概率与观测噪声改变概率。',...
              '对照　相空间近邻及采用近邻轨迹秩结构的 Chronos-Bolt 分位数预测。',...
              '结果　以世界为单位配对重抽样一万次。正值表示 C 比 B 的损失低。',...
              '次序　32 步联合路径评分、状态 Brier、各世界的 80% 覆盖率绝对误差。'};
            foot={['主要假设　' char(zh)],'六项区间下界须全部大于零，区间以本次四个种子为条件。',...
              '推断限于合成系统。观测噪声改变不能证明物理机制改变。',...
              '未使用金融数据，不能据此判断交易能力。完整负迁移结果和对照见工作簿。'};
        end
        f=figure('Visible','off','Color','w','Position',[50 50 810 1040]);
        ax=axes(f,'Position',[0 0 1 1]);axis(ax,'off')
        text(ax,.06,.94,[prefix titletext],'FontName','Noto Sans CJK SC','FontSize',15,'FontWeight','bold','Interpreter','none')
        for j=1:7,text(ax,.06,.9-j*.043,body{j},'FontName','Noto Sans CJK SC','FontSize',10,'Interpreter','none');end
        for j=1:6
            t=sprintf('%-10s  %-16s  %+.5f    [ %+.5f, %+.5f ]',systems{v(j,1)+1},titles{mod(j-1,3)+1},v(j,5:7));
            text(ax,.06,.56-j*.043,t,'FontName','DejaVu Sans Mono','FontSize',10)
        end
        for j=1:4,text(ax,.06,.26-j*.042,foot{j},'FontName','Noto Sans CJK SC','FontSize',10,'Interpreter','none');end
        exportgraphics(ax,fullfile(out,filename),'ContentType','vector');close(f)
    end
    fid=fopen(fullfile(out,'success.txt'),'w');fprintf(fid,'%s %s %s',prefix,version,char(datetime('now','TimeZone','UTC')));fclose(fid);
catch err
    fid=fopen(fullfile(out,'failure.txt'),'w');fprintf(fid,'%s',getReport(err,'extended','hyperlinks','off'));fclose(fid)
end
end
function f=newfig()
f=figure('Visible','off','Color','w','Position',[20 20 1000 500]);
end
function emit(f,out,i,prefix,name)
sgtitle(f,[prefix name],'FontWeight','bold')
set(findall(f,'Type','axes'),'Box','off','TickDir','out','FontSize',10)
p=fullfile(out,sprintf('Fig%02d',i));
savefig(f,[p '.fig']);exportgraphics(f,[p '.pdf'],'ContentType','vector')
exportgraphics(f,[p '.png'],'Resolution',600);close(f)
end
function disarm()
t=timerfindall('Name','reho_e08_verified');
if ~isempty(t),stop(t);delete(t);end
end
