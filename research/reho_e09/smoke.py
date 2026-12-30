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
    for k in score.TEST:
        d=world('pilot',256)
        np.savez(k+'.npz',**d)
        for n in score.TASKS:
            np.savez(n+'_'+k+'.npz',uid=d['uid'],paths=rng.normal(size=(256,32,32)).astype('f'),
                     state=rng.random(256).astype('f'),change=rng.random(256).astype('f'))
            P(n+'.curve.json').write_text(json.dumps([[1,0,1,None],[1,1,.99,.9],[800,800,.8,.8]]))
    from design import queue,handoff
    assert not set(queue(0))&set(queue(1))
    assert set(queue(0)+queue(1))==set(score.TASKS)
    steps={f'{g}{i}':800 if g=='A' else 24800 for g in 'ABCD' for i in range(4)}
    d=dict(job='e8000000',status='SCORED',done=list(steps),steps=steps,
           manifest='b37dcc9130d149b23153866df9701f9e1b6f4ca2e943bb32f7f51d024287018c')
    assert handoff(d,True) and not handoff(d,False)
    for status in ('RUNNING','TRAINED','FAILED','INSUFFICIENT','HOLD_WINDOW'):
        assert not handoff(dict(d,status=status),True)
    assert not handoff(dict(d,done=d['done'][:-1]),True)
    score.score()
    def ask(role,*data):return channel.channel(role,['E09',*data])
    for i in range(640):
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
    if os.environ.get('E09_FIXTURE')=='1':
        shutil.copyfile('report.json',base/'fixture.json')
    os.chdir(base)
if __name__=='__main__':
    with tempfile.TemporaryDirectory() as folder:smoke(folder)
