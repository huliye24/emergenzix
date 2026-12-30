"""Publish measured, immutable records. No scientific decisions are made here."""
import os,sys,subprocess as sp,json,csv,shutil,zipfile
from pathlib import Path as P
from xml.etree import ElementTree as ET
r=P('results/sealed'); out=P('outputs/E04-20270104')
out.mkdir(exist_ok=True,parents=True)
f=out/'Reho_E04_科研数据.xlsx'
def atom(s):
    if s=='':return None
    try:return int(s)
    except ValueError:
        try:return float(s)
        except ValueError:return s
tables={}
for name,title,file in [
 ('路径评分','固定距离下的 ES 增益与状态误差','grid'),
 ('配对差异','同一原点的模型比较与状态 Brier 降幅','contrasts'),
 ('机制诊断','及时识别与误判次数，每组 32 条','diagnosis'),
 ('诊断差异','32 步内及时率差值，按整条轨迹配对','diagnostic_pairs'),
 ('混淆矩阵','窗口末次判断，8 表示 UNKNOWN','confusion'),
 ('距离选择','同距基线、覆盖率与效用，每格 160 个原点','policy'),
 ('风险覆盖','不同可信度门槛下的保留率与区间未覆盖率','risk'),
 ('状态校准','正状态概率分箱，空箱保留','state_calibration'),
 ('机制校准','最高后验概率分箱，空箱保留','mechanism_calibration'),
 ('协方差','理论协方差与已知零均值下的样本交叉矩','covariance')]:
    path=(r if file!='covariance' else P('validation'))/(file+'.csv')
    with path.open() as inp:
        rows=list(csv.reader(inp))
    tables[name]=[title,str(path).replace('\\','/'),rows[0],[[atom(v) for v in row] for row in rows[1:]]]
notes=[['H1','证据不足','快转换低噪声下，A3 增益区间上界仍超过 5%。'],
 ['H2','未获支持','M2 对 G1、G2、G6 的及时识别均低于 24/32。'],
 ['H3','未获支持','独立观测改善了状态估计，路径增益低于 5%。'],
 ['H4','未获支持','四个主格的主动覆盖率均低于 90%。']]
assert list(json.loads((r/'decisions.json').read_text()).values())==['INSUFFICIENT']+['NOT SUPPORTED']*3
with open('sheets.json','w',encoding='utf8') as fp:
    json.dump([str(f),notes,tables],fp,ensure_ascii=False)
node=P.home()/'.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node.exe'
sp.run([str(node) if node.exists() else 'node','tables.mjs'],check=True)
tools=P(os.getenv('E04_XLSX_TOOLS',P.home()/'.codex/plugins/cache/openai-primary-runtime/spreadsheets/26.1130.10127/skills/spreadsheets/container_tools'))
if tools.exists():
    roles=['--print-output','研究结果'];check=['--title','研究结果!B2:H2','--gutter','研究结果!A']
    def col(n):return (col((n-1)//26) if n>26 else '')+chr(65+(n-1)%26)
    for name,(_,_,hdr,_) in tables.items():
        roles+=['--print-support',name]
        check+=['--title',name+'!B2:'+col(len(hdr)+1)+'2','--gutter',name+'!A']
    for script,args in [('set_default_font',['--middle',*roles]),('check_style',['--middle',*roles,*check]),('check_formulas',[])]:
        compat="import os,sys,runpy;sys.argv.pop(0);sys.path.insert(0,os.path.dirname(sys.argv[0]));os.fchmod=getattr(os,'fchmod',lambda *_:None);runpy.run_path(sys.argv[0],run_name='__main__')"
        sp.run([sys.executable,'-c',compat,str(tools/(script+'.py')),str(f),*args],check=True)
with zipfile.ZipFile(f) as zipf:
    for j in range(1,12):
        doc=ET.fromstring(zipf.read('xl/worksheets/sheet%d.xml'%j))
        assert not doc.findall('.//{*}c[@t="e"]')
        if j==1:
            assert abs(float(doc.find('.//{*}c[@r="C13"]/{*}v').text)-.2925302518792854)<1e-10
        if j==2:
            vals=[float(c.find('{*}v').text) for c in doc.findall('.//{*}c') if c.attrib['r'][0]=='J' and int(c.attrib['r'][1:])>=6]
            assert len(vals)==720 and abs(sum(vals)-sum(row[8] for row in tables['路径评分'][3]))<1e-7
print(f)
