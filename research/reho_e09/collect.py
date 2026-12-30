"""CPU report node, finite poll. Inputs are numeric synthetic predictions only."""
from pathlib import Path as P
import time,sys,subprocess as sp,hashlib,json,base64,zipfile,os
from ktb import verify
from channel import check_report
def sha(f):return hashlib.sha256(P(f).read_bytes()).hexdigest()
def fetch(*args):
    return json.loads(sp.check_output(['sudo','-n','/usr/bin/python3','-IB','/opt/jl-cloud/e09_fetch.py',*args],timeout=45))
def archive():
    files=[p for p in P('.').iterdir() if p.suffix in ('.py','.m','.npz','.json','.bin','.jsonl') and p.name!='fixture.json']
    files+=[P('run_reho_e09')]+list(P('report').glob('*'))
    with zipfile.ZipFile('E09.partial','w',zipfile.ZIP_DEFLATED) as z:
        for p in files:z.write(p)
        z.writestr('SHA256SUMS',''.join(sha(p)+'  '+str(p)+'\n' for p in files))
    with zipfile.ZipFile('E09.partial') as z:assert z.testzip() is None
    P('E09.partial').replace('Reho_E09_Evidence.zip')
    P('zip.sha256').write_text(sha('Reho_E09_Evidence.zip'))
def main(deadline):
    manifest=json.loads(P('manifest.json').read_bytes())
    assert all(sha(k)==v for k,v in manifest.items())
    assert sha('manifest.json')==json.loads(P('launch.json').read_bytes())['manifest']
    fails=0
    while time.time()<deadline:
        try:
            if P('report/success.txt').exists():
                archive()
                print('ARCHIVED',time.time())
                return
            if P('report/failure.txt').exists():raise SystemExit('HOLD MATLAB')
            if not P('validated.json').exists():
                resp=fetch()
                if resp:
                    h,r=resp
                    doc=base64.b64decode(r,validate=True)
                    assert hashlib.sha256(doc).hexdigest()==h[1]
                    check_report(json.loads(doc))
                    with open('bundle.tmp','wb') as f:
                        for i in range(640):
                            j,part=fetch(str(i))
                            assert i==j
                            f.write(base64.b64decode(part,validate=True))
                    assert sha('bundle.tmp')==h[0]
                    P('bundle.tmp').replace('paths.bin')
                    audit=verify(P('paths.bin').read_bytes(),json.loads(doc))
                    P('ktb_receipt.json').write_text(json.dumps(dict(hashes=h,cpu_crosscheck=audit)))
                    P('report.tmp').write_bytes(doc)
                    P('report.tmp').replace('validated.json')
            fails=0
        except Exception as exc:
            fails+=1
            print(time.time(),type(exc).__name__)
            if fails>=3:raise
        time.sleep(120)
    print('INSUFFICIENT')
if __name__=='__main__':main(float(sys.argv[1]))
