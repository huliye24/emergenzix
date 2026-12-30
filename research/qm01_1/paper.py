"""Build owner-held papers from verified metrics and MATLAB exports."""
from pathlib import Path
from reportlab.pdfgen import canvas
from reportlab.lib import colors
from reportlab.lib.utils import simpleSplit
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
import os
import json
from contract import OUT,require,sha

def read(n):
    return json.loads((OUT/n).read_bytes())

def generate():
    font=Path(os.environ.get('QM011_CJK','C:/Windows/Fonts/msyh.ttc'))
    pdfmetrics.registerFont(TTFont('CJK',str(font),subfontIndex=0))
    s=read('summary.json'); r=read('ktb_receipt.json')
    require(sha(OUT/'frozen.json')==s['freeze_sha256'] and r['events']==s['events'])
    a=s['phases']['synthetic'];m=s['phases']['monte-carlo']
    blue='#122C43';teal='#006E72';red='#9E411D'
    def label(x,y,value,size=10,face='Helvetica',color=blue):
        p.setFillColor(colors.HexColor(color));p.setFont(face,size)
        p.drawString(x,842-y,str(value))
    def body(y,t,cn=False):
        f='CJK' if cn else 'Times-Roman'
        lines=[]
        if cn:
            line=''
            for ch in t:
                if pdfmetrics.stringWidth(line+ch,f,11)>492:
                    lines.append(line)
                    line=''
                line+=ch
            lines.append(line)
        else:
            lines=simpleSplit(t,f,11,495)
        for line in lines:
            label(50,y,line,11,f)
            y+=16
        return y+9
    def page(num,title,desc,cn=False):
        p.setStrokeColor(colors.HexColor(teal));p.setLineWidth(1.6)
        p.line(50,794,545,794)
        label(50,35,'EMERGENZIX     /     QUANTITATIVE RESEARCH                                      QM01.1     /     '+str(num),9,'Helvetica-Bold',teal)
        label(50,86,title,21,'CJK' if cn else 'Times-Bold')
        label(50,108,desc,10,'CJK' if cn else 'Helvetica',teal)
        label(50,810,'SYNTHETIC ONLY     /     D01 HOLD                                    NO LIVE PROMOTION     /     2026-12-30',8,'Helvetica-Bold',red)
    def fig(i,y,h):
        p.drawImage(str(OUT/'figures'/f'Fig{i:02d}.png'),48,842-y-h,498,h,preserveAspectRatio=True,anchor='c')
    def table(y):
        keys=['A0','A1','B_risk','B_R','B','C0_cash','C0_hold']
        for j,row in enumerate([['Arm','Net E02','Net E03','DD E03','Tail E03','Breach E03']]+[
                [k,f"{a['means'][k]['pnl']:+.4f}",f"{m['means'][k]['pnl']:+.4f}",
                 f"{m['means'][k]['drawdown']:.2%}",f"{m['means'][k]['tail_loss']:.3%}",
                 'n/a' if k.startswith('C0') else f"{m['means'][k]['breach']:.2%}"] for k in keys]):
            if j%2==0:
                p.setFillColor(colors.HexColor('#E9F3F4'));p.rect(49,842-y-5,494,19,stroke=0,fill=1)
            for x,v in zip((55,139,222,300,380,464),row):
                label(x,y,v,9,'Helvetica-Bold' if j in (0,5) else 'Helvetica',teal if j==5 else blue)
            y+=19
    p=canvas.Canvas(str(OUT/'QM01_1_paper.pdf'),pagesize=(595,842))
    p.setTitle('Separating risk bookkeeping from trading behavior')
    page(1,'Separating risk bookkeeping from trading behavior','State64 Ladder   /   Paired synthetic execution   /   Working paper')
    y=body(148,"An accounting correction can change an exposure statistic without generating wealth. We separate these effects by replaying a frozen policy on paired stochastic paths. The two accounting systems reconcile to floating-point precision. A two-factor candidate fails the joint return and risk gate.")
    y=body(y,"The daily BTC and four-hour ETH signals share capital but use separate encodings. Entries, protection and exits use the original pure planning blocks, with discrete simulated fills. No learned forecast enters the policy. All arms see the same paths. The two passive references are cash and a minimum-lot basket.")
    y=body(y,"A0 measures absolute stop distance. A1 rebooks identical fills using the signed downside. B_risk feeds the correction back into planning. B_R instead fixes the take-profit denominator at the original per-unit distance. B combines the two interventions. Caps are invariant.")
    table(360)
    y=body(528,"Table 1. Mean net changes in simulated units. E02 uses 48 sealed worlds. E03 uses 64 new worlds. DD is mean maximum drawdown. Tail is the mean of within-world worst 5% net returns expressed as loss. Breach is the share of worlds with at least one closing limit exceedance.")
    for title,panel in [('E02',a),('E03',m)]:
        d=panel['paired']['B-A1']
        y=body(y,f"{title} changed {d['changed']} of {panel['n']} action or fill tapes. The mean paired terminal difference was {d['mean']:+.4f} with a 95% world-bootstrap interval of [{d['lower']:+.4f}, {d['upper']:+.4f}].")
    body(y,"Both intervals include zero. Stress reduced the candidate's cost burden, yet its mean terminal result remained negative and its breach rate increased. The hold basket incurred substantially larger drawdown. These comparisons cannot establish a real-market edge.")
    p.showPage()
    page(2,'Mechanism, uncertainty and limitations','Ablations use the same fee schedules, path innovations and execution draws')
    fig(2,120,205)
    y=body(343,"Figure 1. Gross variation, commissions, adverse execution and terminal net P&L. Execution prices include slippage exactly once. Liquidation is mandatory even when an exit request is pending.")
    fig(6,388,190)
    y=body(597,"Figure 2. Empirical terminal wealth under four stress cells. Independent worlds are the sampling unit. Replays of the same world do not increase the denominator. The interval uses 10,000 paired draws with fixed seed 510311.")
    y=body(y,"The two historical state encodings were checked against 31 source fixtures. KTB verified numerical accounting and cash-flow identity, not private policy choices. Drift, jumps and execution failures are synthetic. Intrabar stop times, funding, market depth and exchange outages are not reconstructed.")
    body(y,"Evidence lineage. Emergenzix #1586, parent fdfdfc2, retained as a negative result. See the bundled mathematical contract, frozen protocol, D01 hold record, MATLAB diary and KTB receipt for reproduction.")
    p.showPage();p.save()
    p=canvas.Canvas(str(OUT/'QM01_1_engineering_CN.pdf'),pagesize=(595,842))
    p.setTitle('QM01.1 离线量化模型工程验收')
    page(1,'第一代离线量化模型工程验收','执行链已跑通    /    交易候选未通过    /    真实历史回放仍冻结',True)
    y=body(145,'原始压缩包哈希与 S64 冻结记录一致。研究器只提取纯计算代码、配置及精度规则。初始状态为空仓，按配置本金模拟。原始持仓、审批、账户接口和 GPU 训练均不参与。',True)
    y=body(y,'两币共用一个账户。每个时点先更新开盘价与跳空止损，再模拟待成交动作、盘中保护和收盘估值。缺失记录保留时间戳，重置观察窗口。成交价已含滑点，归因时避免重复扣除。',True)
    y=body(y,f"MATLAB 构造 15 行反例。Python 核对了 180 个数值。KTB 复算 {r['jobs']} 条路径和 {r['events']:,} 个事件，最大绝对误差 {r['max_abs_error']:.3g}。验收范围限于合成账本和同成交带复算。",True)
    fig(3,355,220)
    y=body(600,'上图展示预先按编号选定的第一条封存趋势路径。单条盈利路径不代表总体表现。A0 与 A1 的财富曲线重合，因为两者的成交完全相同。',True)
    y=body(y,'工程修正保留了两个失败版本。第一版存在跨品种开盘与收盘的处理顺序风险。第二版的 KTB 验证器误用事件行覆盖了路径参数。最终版本重新冻结并复跑，三次数值审计输入哈希相同。',True)
    body(y,'已知边界包括四小时权益采样、强制末端清算、未建模资金费和订单簿。SN8 细粒度生存诊断不完整。D01 缺少许可、实际可用时间和跨机同哈希证据，因此不报告真实收益。',True)
    p.showPage();p.save()

if __name__=='__main__':
    generate()
