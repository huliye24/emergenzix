function run_qm01_1(stage)
root=fileparts(mfilename('fullpath'));out=fullfile(root,'out');
if ~isfolder(out),mkdir(out),end
diary(fullfile(out,[stage '.log']));cleanup=onCleanup(@()diary('off'));
disp(version);disp(datetime('now','TimeZone','UTC'))
switch stage
    case 'reference'
        % id, new signed quantity, effective price, observable mark, protection, valid
        x=[1 2 100 100 95 1;2 0 100 100 95 1;3 0 102 102 99 1;
           4 0 108 108 104 1;5 -1 108 108 104 1;6 0 108 108 104 0;
           7 -1 107 107 104 -1;7 -1 107 107 104 1;8 -1 91 91 0 1;
           9 -2 100 100 105 1;10 0 94 94 97 1;11 1 94 94 97 1;
           12 1 109 109 0 1;13 1 80 80 75 1;14 -1 80 80 0 1];
        x(1,5)=100-2.5*2;x(9,5)=min(104,91);
        % Keep gap fills distinct from the old stop. Row 8 repeats the rejected ID.
        ids=[];cash=1000;qty=0;entry=0;initial=0;px=0;stop=0;fees=0;
        y=zeros(size(x,1),18);
        for j=1:size(x,1)
            row=x(j,:);qty0=qty;dq=0;
            if ~ismember(row(1),ids)
                ids(end+1)=row(1);
                if row(6)~=0,px=row(4);end
                if row(6)==1
                    dq=row(2);qty=qty+dq;stop=row(5);
                    if qty0==0 && qty~=0,entry=row(3);initial=abs(entry-stop);end
                end
            end
            fee=.0005*abs(dq)*row(3);fees=fees+fee;cash=cash-dq*row(3)-fee;
            g=qty*(entry-stop);
            y(j,:)=[row dq qty cash cash+qty*px fee fees abs(qty)*initial max(0,g) abs(g) max(0,-g) abs(qty*(px-stop)) px];
        end
        writematrix(y,fullfile(out,'reference.csv'))
        disp('REFERENCE WRITTEN')
    case 'report'
        qm_figures(out)
    otherwise
        error('Unsupported stage')
end
end
