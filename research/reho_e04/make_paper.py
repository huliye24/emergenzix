"""Typeset the sealed v0.1 findings, embedding original MATLAB vectors."""
import csv, json,io,hashlib
from pathlib import Path as P
import fitz
from reportlab.pdfgen.canvas import Canvas
from reportlab.pdfbase import pdfmetrics as fm
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.lib.colors import HexColor
from reportlab.lib.utils import simpleSplit
dest=P('outputs/E04-20270104');dest.mkdir(exist_ok=True,parents=True)
z=P('results/sealed')
def load(f):
    with (z/(f+'.csv')).open() as h:return list(csv.DictReader(h))
def percent(x):return f'{100*float(x):.2f}%'
def cell(r):return str(round(1/float(r['p'])))+' / '+r['sigma']
assert json.loads((z/'decisions.json').read_bytes())==dict(H1='INSUFFICIENT',H2='NOT SUPPORTED',H3='NOT SUPPORTED',H4='NOT SUPPORTED')
for path in ['valid_files.json','sealed_files.json']:
    assert (P('results')/path).read_bytes()==(P('ktb/results')/path).read_bytes()
assert hashlib.sha256(P('results/sealed_files.json').read_bytes()).hexdigest()=='e9eb9071d116af728808daa09812a58ec32aa81e45e6b25f3ed59041e3d8d0a1'
for f,h in json.loads(P('results/sealed_files.json').read_bytes()).items():
    if f.endswith(('.csv','.json')):assert hashlib.sha256(P(f).read_bytes()).hexdigest()==h
a=[v for v in load('grid') if v['primary']=='1' and v['h']=='32']
grid=[]
for x,y,w in zip(*[[v for v in a if v['arm']==ar] for ar in ['A1','A3','A4']]):
    grid.append([cell(x),percent(x['gain']),percent(y['gain']),percent(w['gain']),percent(y['low'])+' to '+percent(y['high']),y['wins']+'/32'])
pol=[[cell(x),x['covered']+'/160',percent(x['coverage']),percent(x['gain']),percent(x['miss']),f"{float(x['util_gain']):+.3f}"] for x in load('policy') if x['primary']=='1' and x['policy']=='D3']
diags=[]
for g in range(8):
    def count(m,h=32,key='timely'):
        return next(x[key] for x in load('diagnosis') if int(x['group'])==g and x['method']==m and int(x['window'])==h)
    diags.append(['G'+str(g),count('M0',32,'alarm'),count('M1'),count('M2'),count('M3'),count('M2',32,'unknown'),count('M2',64),count('M2',128)])
ink='#12314A';sea='#02776E';muted='#476279';rust='#9B4022'
for key,file in [('zh','msyh.ttc'),('zhb','msyhbd.ttc')]:fm.registerFont(TTFont(key,'C:/Windows/Fonts/'+file,subfontIndex=0))
def begin(zh):
    global buf,c,plots,num,cn,B,R
    buf=io.BytesIO();plots=[];num=0;cn=zh
    B,R=('zhb','zh') if cn else ('Helvetica-Bold','Helvetica')
    c=Canvas(buf,pagesize=(595,842));c.setTitle('Reho E04 | '+('信息寿命与状态可辨识性边界' if cn else 'Information lifetime and state identifiability'));c.setAuthor('Reho Research')
def put(x,y,v,size=11,font=None,color=ink):
    c.setFillColor(HexColor(color));c.setFont(font or R,size);c.drawString(x,842-y,v)
def rect(x,y,w,h,fill):c.setFillColor(HexColor(fill));c.rect(x,842-y-h,w,h,fill=1,stroke=0)
def page(tag,title):
    global num,y
    if num:c.showPage()
    num+=1
    put(42,40,'REHO    /    E04     +     v0.1',10,'Helvetica-Bold',sea)
    put(345,40,'RESEARCH REPORT' if cn else 'WORKING PAPER     /     SYNTHETIC SYSTEMS',8,'Helvetica-Bold',muted)
    rect(42,51,510,1,sea);put(42,82,tag,10,B,rust);put(42,116,title,21 if cn else 22,B)
    rect(42,797,510,.7,'#C9D9E0');put(42,817,'SYNTHETIC ONLY     /     SEED 20270104     /     bd7be4e',8,'Helvetica',muted)
    put(534,817,f'{num:02d}',10,'Helvetica-Bold',sea);y=145
def p(v,head=False):
    global y
    size=12 if head else 10.7; font=B if head else R
    if cn:
        lines=['']
        for ch in v:
            if fm.stringWidth(lines[-1]+ch,font,size)>503:lines.append('')
            lines[-1]+=ch
    else:lines=simpleSplit(v,font,size,506)
    for line in lines:put(42,y,line,size,font,sea if head else ink);y+=17 if cn else 15
    y+=7
    assert y<806,(num,y,v)
def table(head,rows,widths):
    global y
    y-=5
    for i,row in enumerate([head]+rows):
        rect(42,y,510,19,ink if not i else ('#EBF4F5' if i%2 else '#F7FAFA'))
        x=49
        for v,w in zip(row,widths):
            assert fm.stringWidth(v,B if not i else R,9)<w-3,v
            put(x,y+13,v,9,B if not i else R,ink if i else '#FFFFFF');x+=w
        y+=19
    y+=23
def fig(id,caption,h=235):
    global y
    plots.append((num-1,id,y-8,h));y+=h+6;put(42,y,caption,9,B,muted);y+=26;assert y<793,(num,y)
def save(name):
    c.save();doc=fitz.open(stream=buf.getvalue(),filetype='pdf')
    for i,id,top,h in plots:
        v=fitz.open(f'figures_matlab/Figure_{id:02}.pdf')
        assert not v[0].get_images()
        doc[i].show_pdf_page(fitz.Rect(42,top,553,top+h),v,0)
    doc.save(dest/name,garbage=4,deflate=True);print(name,len(doc))
begin(False)
page('01   /   RESEARCH QUESTION','Information lifetime and state identifiability')
p('What limits a forecast when the state is hard to see?')
p('A noisy observation can conceal a useful state. A fast transition can erase its influence before the forecast ends. A change can also be visible long before its cause is clear. We separated these explanations using 640 sealed synthetic worlds, with no empirical market observations.')
p('Main results at 32 steps',True)
table(['Mean / SD','A1','A3','A4','A3 gain, 95% CI','A3 wins'],grid,[80,71,71,71,145,72])
p('Each entry compares joint path Energy Score (ES) with A0 at the same origin and horizon. Mean denotes expected state duration in steps. A1 has frozen E03 parameters, A3 observes the state and mechanism, and A4 knows the mechanism but filters observations. A3 and A4 are research references.')
p('H1   /   Insufficient evidence',True)
p('At a mean duration of 40 and noise SD 3, A3 improved on A1 by 12.65% [7.35%, 17.85%] with 25 of 32 wins. At duration 5 and SD 1, the upper bound of 5.80% still includes a relevant effect. The predeclared equivalence condition fails to resolve the fast case.')
p('H2, H3 and H4   /   Not supported',True)
p('Known candidate mechanisms rarely yielded a timely structural diagnosis. An independent sensor reduced state error but fell short of the 5% ES criterion. Selective horizon forecasts retained too few origins. These conjunctions were assessed separately. Sensitivity results cannot replace a failed primary outcome.')
p('Design and inference',True)
p('Each grid cell and mechanism group has 24 TRAIN, 16 VALID and 32 SEALED trajectories of 640 steps. A separate labeled TRAIN bank supplies 192 pure-regime worlds. All windows of one world remain together. For paired ES gains we average within worlds, then bootstrap whole worlds 10,000 times with a fixed seed. Intervals are pointwise percentiles. No family-wide significance claim is made.')
p('Study scope    /    Two-state synthetic generator. No deployment or financial inference.',True)
page('02   /   H1     +     MEMORY','How long can an observed state matter?')
p('At each step a symmetric binary state switches with probability p. The signal is 0.8 times the state plus independent Gaussian noise. At lag h the state correlation is (1 - 2p)^h. The half-life is log(0.5) / log|1 - 2p|, with zero lagged memory at p = 0.5.')
fig(1,'Figure 1. Each color denotes one expected duration. Left and right use different vertical scales.')
p('At p = 0.025 the half-life is 13.51 steps. At p = 0.20 it is 1.36 steps. At positive lag k the observation covariance is 0.64 times the state correlation. At SD 1, measured lag-one cross moments were 0.589 and 0.379 against 0.608 and 0.384. The population mean is zero.')
p('Scoring a path',True)
p('At origins 255, 335, 415, 495 and 575, each arm generated 64 cumulative paths scaled by the frozen E03 training standard deviation. ES equals the mean Euclidean distance to the realized path minus half the mean distance between distinct ensemble members. Lower is better. Gain equals one minus the ratio of mean scores.')
p('A0 resamples contiguous TRAIN blocks. The other arms share random innovations. State memory at the endpoint can be negligible even when earlier increments still affect the cumulative path. Reading a correlation directly as an ES gain would discard that distinction.')
page('03   /   H1     +     INFORMATION LOSS','What improved when the state was revealed?')
fig(2,'Figure 2. At 32 steps, each panel has its own color scale. Only the lower right reports raw ES.')
p('Separating two costs',True)
p('At duration 40 and SD 3, the scores were 19.267 (A1), 18.915 (A4) and 16.829 (A3). The observed identifiability gap A4 minus A3 was 2.085. The parameter gap A1 minus A4 was 0.352. Revealing the current state mattered much more than supplying the model parameters in this cell.')
p('Extending history from 64 to 96, 128 or 256 observations produced the same 32-step gain of 4.76% at that setting. Equal finite ensemble scores need not imply identical posteriors. At duration 5 and SD 3, the observed A4 minus A3 gap was slightly negative. A finite estimate can cross zero.')
p('Decision rule',True)
p('Both fast A3 upper bounds must fall below 5%. The slow noisy A3 versus A1 comparison and the slow quiet A1 versus A0 comparison must each attain at least 5% gain, 24 wins and a positive lower bound. Only the fast low-noise interval is unresolved. The intermediate durations and SD 5 remain sensitivity checks.')
page('04   /   H2     +     ATTRIBUTION','An alarm can precede a diagnosis')
table(['Group','Alarm','M1','M2','M3','M2 unknown','M2 at 64','M2 at 128'],diags,[53,48,43,43,43,99,85,96])
p('Every denominator is 32. Alarm counts any rolling M0 NLL alarm. M1 to M3 count timely correct diagnoses without a prior structural call. Unknown counts M2 endpoint abstentions. The first six columns use 32 steps.')
fig(3,'Figure 3. Counts for M2 and M3. The dotted line marks the 24-world threshold.',202)
p('Groups in order are stable, faster switching, asymmetric switching, sustained noise, transient noise, signal loss, faster switching with noise and heavy tails. G4 recovers after 16 steps. The scoring clock starts at t = 320, hidden from all methods. Attribution runs every 16 steps, giving two chances at the primary window.')
p('M2 made zero structural calls within 32 steps in G0, G3 and G4. This met the false-call limits of 2, 4 and 4. It missed the required 24 timely calls in all three structural groups. The longer-window recovery in G1 is a separate result. M0 offers no cause label. M1 has no dedicated transient class.')
page('05   /   H2     +     EVIDENCE','What kept the posterior uncertain?')
fig(4,'Figure 4. Group means across 32 trajectories. Dashed horizontal line marks 0.80.')
p('M2 marginalizes one possible break with per-step hazard 1/512. It tracks the unchanged mechanism, six permanent alternatives, 16 transient ages and a recovered state. M3 uses transition and emission estimates from independent labeled TRAIN worlds with the same candidate families. Neither receives the scoring time or the test label.')
p('At maximum class probability below 0.80, the call is UNKNOWN. Credible stable predictions can still be wrong. In G1 and G2, M2 made at least one wrong confident call in 24 and 21 worlds. In G6, all 32 ended UNKNOWN even though M0 alarmed on every world. At that point, detectability and attribution differ sharply.')
p('For G1, the paired timely-rate difference M2 minus M1 was -3.13 percentage points [−15.63, 6.25]. M2 and M3 each scored 2, 0 and 0 timely calls on G1, G2 and G6. This experiment cannot separate an overly persistent prior from limited evidence or prove absolute non-identifiability.')
page('06   /   H3     +     SECOND CHANNEL','A better state estimate had a smaller path effect')
fig(5,'Figure 5. Single channel, duplicate, correlated pairs, independent pair and equivalent fusion.')
p('At fixed latent state, two synchronous sensors have error correlation r and equal variance. Their mean has variance equal to the single-channel variance times (1 + r) / 2. The target stays the future of the first channel. C2 combines likelihoods and C4 uses the equivalent mean observation.')
p('Slow transitions, noise SD 3',True)
p('The state Brier score fell from 0.16710 to 0.11705. The reduction was 0.05005 [0.02427, 0.07758]. With r = 0.5 and 0.9, the reduction shrank to 0.02052 and 0.00384. Duplication yielded zero gain. C2 and C4 agreed.')
p('Over 32 steps C2 improved ES against C1 by 3.42% [1.28%, 5.86%] with 25 wins. Its positive interval and the Brier result do not meet the full joint criterion because the ES point estimate is below 5%. The evidence distinguishes a measurable improvement from one meeting the prespecified minimum.')
page('07   /   H4     +     COVERAGE','Abstention changes the denominator at risk')
table(['Mean / SD','Active','Coverage','ES gain','Miss','Utility vs D1'],pol,[80,80,90,75,70,115])
fig(6,'Figure 6. D3 assignments and the D2 threshold sweep. Small retained sets can have unstable risks.',190)
p('D0 scores 4, 8, 16, 32 and 64 steps. D1 selects on VALID. D2 stratifies VALID by state and mechanism confidence. D3 uses A0 when state confidence is below 0.65 or mechanism evidence below 0.80. All 640 primary origins were scored, including 238 fallbacks.')
p('Utility equals the paired ES saving divided by mean VALID baseline ES at the chosen horizon, plus 0.05 log2(h/4), less 0.25 for a central 80% endpoint interval miss. Utility comparisons use D1. ES gains always use A0 at the same horizon. Raw ES across unequal horizons is not ranked.')
p('Active coverage fell below 90% in every primary cell. No lower bound on the miss-rate reduction versus D1 was positive. The stable slow low-noise gain cleared the degradation constraint. A positive gain in one cell could not pass H4.')
page('08   /   REPRODUCIBILITY','Failure cases and limits of inference')
fig(7,'Figure 7. Observations and latent states. Vertical markers show onset and the 32-step endpoint.')
p('Examples are descriptive. We used the first eligible world by index for each category, classified by the M2 endpoint or by absence of a G6 call through 128 steps. The hidden trace is displayed only for scoring and explanation. All failures, pre-alarms and fallbacks remain in the archived denominators.')
p('Evidence trail',True)
p('The KHS run and an independent KTB execution shared a frozen implementation and seed. All 52 development and 38 sealed file hashes matched. A separate checker recomputed 2,160 path scores by direct distances, 816 paired intervals and 864 confusion cells. Agreement tests reproducibility. The implementations still share assumptions.')
p('A non-implementing AI reviewer examined the protocol and summary records before the path transfer completed. There was no human peer review. Intervals condition on the trained models, candidate family, fixed scenario budget and choice of origins. A new study would need an independent seal to test different priors or more observations.')
p('Archive guide    /    PROTOCOL.md, results/freeze.json, results/sealed_files.json, ktb/ and validation/.')
save('Reho_E04_WorkingPaper_v0.1.pdf')
begin(True)
page('研究结论    /    01','信息寿命与状态可辨识性边界')
p('同样是预测乏力，原因可能不同。慢转换、高噪声时，直接提供真实状态能明显改善未来路径预测。快转换时，即便提供真实状态，改善也很小。现在还不能断言快转换下的优势已经小到可以忽略。')
table(['持续步数 / σ','A1 增益','A3 增益','A4 增益','A3 的 95% 区间','获益数'],grid,[80,71,71,71,145,72])
p('主检验固定在 32 步。A1 使用冻结滤波器，A3 已知真实状态和参数，A4 已知参数但仍需推断状态。三者均与同一原点、同一距离的 A0 比较。A3 与 A4 只用于研究。')
p('H1    信息寿命与观测不足能否分开？    证据不足',True)
p('慢转换、高噪声下，A3 相对 A1 改善 12.65%，25/32 条获益。快转换、低噪声下，A3 相对 A0 的区间上界仍有 5.80%，超过预设的 5% 界线。')
p('H2    能否在 32 步内判断变化原因？    未获支持',True)
p('已知候选机制的 M2 对快速转换、非对称转换、加速且增噪分别识别 2、0、0 条，要求各至少 24 条。快速转换延长至 128 步才达到 27 条。')
p('H3    第二路观测是否足够有用？    未获支持',True)
p('独立观测使状态 Brier 从 0.1671 降到 0.1171。路径 ES 改善 3.42%，区间为 1.28% 至 5.86%。25 条轨迹获益，但点估计没有达到 5%。重复观测没有改善。')
p('H4    自适应选距能否兼顾覆盖与风险？    未获支持',True)
p('四个主格全部保留配对记录，但 D3 只主动处理 402/640 个原点。回退到 A0 的 238 个原点仍计入评分。四格主动覆盖均低于 90%。')
page('科学验收    /    02','为何不能把报警当成识别成功')
fig(4,'图 4    同一组 32 条轨迹的平均后验。蓝、绿线为正确机制，橙线为稳定机制。')
p('在加速且增噪的 G6 组，M0 对 32 条轨迹全部报警。到第 32 步时，M2 对 32 条都给出 UNKNOWN。系统可以察觉变化，却暂时无法确定是哪一种机制。把 UNKNOWN 算成稳定会掩盖这种区别。')
p('复验记录',True)
p('两台独立 CPU 节点均通过 8 项测试。KHS 完成开发和封存分别耗时 8.12 秒、13.44 秒，KTB 分别耗时 8.48 秒、14.35 秒。两次运行共用冻结代码，逐项核对的 90 个文件哈希一致。')
p('共检查 1,632 条独立轨迹，其中封存 640 条。复核程序用不同的距离求和方式抽查 2,160 个路径分数，核对 816 组区间及 864 个混淆矩阵单元。独立 AI 审查覆盖协议与汇总表，未作人工同行评审。')
p('解释边界',True)
p('本次只有合成数据。状态相关性、路径得分和实际收益含义不同。现有证据不足以证明数学上不可辨识，也不支持扩大自动适应范围。若另行研究先验强度或延长观察时间，应重新预注册并使用新的封存样本。')
save('Reho_E04_工作报告.pdf')
