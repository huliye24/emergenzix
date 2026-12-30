"""Bounded relay on KIL using the existing fixed research connector."""
import hashlib,json,runpy,sys,time
from pathlib import Path as P
cfg=runpy.run_path('/opt/ksl-kil-v1/coordinator.py')
ask=runpy.run_path('/opt/jl-cloud/bridge.py')['ask']
def call(host,*data):
    return ask(cfg['HOSTS'][host],cfg['KEYS']/host,cfg['KEYS']/'known_hosts',['E09',*data])
def run(deadline):
    consecutive=0
    while time.time()<deadline:
        try:
            hashes=call('a10','ready')
            if not hashes:
                time.sleep(150)
                consecutive=0
                continue
            if not P('sent').exists():
                for j in range(640):
                    if P('sent-%02d'%j).exists():continue
                    r=call('a10','get',j)
                    assert r[0]==j and call('ktb','put',*r)==[j]
                    P('sent-%02d'%j).touch()
                h,b=call('a10','stats')
                assert h==hashes and call('ktb','commit',h,b)==[1]
                P('sent').touch()
            r=call('ktb','receipt')
            if r:
                assert r==hashes and call('a10','accept',r)==[1]
                print('KTB',r,time.time())
                return
            consecutive=0
            time.sleep(30)
        except Exception as e:
            print(time.time(),type(e).__name__)
            consecutive+=1
            if consecutive>=3:raise
            time.sleep(45)
    print('INSUFFICIENT')
if __name__=='__main__':
    if sys.argv[1]=='probe':print(call('a10','ping'),call('ktb','ping'))
    else:run(float(sys.argv[1]))
