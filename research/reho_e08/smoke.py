"""Throwaway fixtures only; never open production predictions."""
import os,tempfile,json,shutil
from pathlib import Path as P
import numpy as np
import channel,ktb,score
from worlds import world

base=P.cwd()
def smoke(folder):
    os.chdir(folder)
    channel.R=P.cwd()
    shutil.copyfile(base/'protocol.json','protocol.json')
    rng=np.random.default_rng(87)
    for k in ('duffing','lorenz'):
        d=world('pilot',256)
        np.savez(k+'.npz',**d)
        for n in score.names:
            np.savez(n+'_'+k+'.npz',uid=d['uid'],paths=rng.normal(size=(256,32,32)).astype('f'),
                     **({} if n=='Chronos' else dict(state=rng.random(256).astype('f'),change=rng.random(256).astype('f'))))
            if len(n)==2:
                P(n+'.curve.json').write_text(json.dumps([[1,0,1,None],[1,1,.99,.9],[800,800,.8,.8]]))
    score.score()
    def ask(role,*data):return channel.channel(role,['E08',*data])
    for i in range(96):
        part=ask(0,'get',i)
        assert ask(4,'put',*part)==[i]
    assert ask(4,'commit',*ask(0,'stats'))==[1]
    assert not ask(6,'verified')
    ktb.main(0)
    assert ask(0,'accept',ask(4,'receipt'))==[1]
    assert ask(6,'verified')[1] and ask(6,'archive',0)==ask(0,'get',0)
    try:ask(4,'put',-1,'bad')
    except ValueError:pass
    else:raise AssertionError()
    print('PASS fixture only',P('report.json').stat().st_size)
    if os.environ.get('E08_FIXTURE')=='1':
        shutil.copyfile('report.json',base/'fixture.json')
    os.chdir(base)
if __name__=='__main__':
    with tempfile.TemporaryDirectory() as folder:smoke(folder)
