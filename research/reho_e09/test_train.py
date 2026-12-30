"""Small synthetic CPU check. No access to research outputs or actual sealed inputs."""
import tempfile,os,time
from pathlib import Path
from unittest.mock import patch
import numpy as np
import torch
import train
from worlds import world

def run():
    torch.set_num_threads(2)
    for w in train.spec['width']:
        m=train.Reho(w)
        assert sum(p.numel() for p in m.parameters())==train.size(w)
        x=torch.randn(4,162)
        x[:,160:]=0
        loss=train.loss(m,x)
        loss.backward()
        assert torch.isfinite(loss)
        del m,loss
    here=Path.cwd()
    with tempfile.TemporaryDirectory() as work:
        os.chdir(work)
        try:
            for k in ['wave','other','pilot','adapt','valid','cal',*train.TEST]:
                np.savez(k+'.npz',**world('pilot',512 if k in ('wave','other') else 8))
            train.spec.update(pre=2,adapt=1,probe_steps=6)
            cfg={'version':'fixture'}
            def fit():
                return train.work('m0d1s0',cfg,time.time()+360,'cpu')
            r=fit()
            assert r['step']==3
            expect=np.load('m0d1s0_vdp.npz')['paths']
            Path('m0d1s0.pt').rename('reference.pt')
            start=time.time()
            calls=iter([start,start,start+400,start+400,start+400])
            with patch('train.time') as clock:
                clock.time.side_effect=lambda:next(calls,start+400)
                train.work('m0d1s0',cfg,start+360,'cpu')
            result=fit()
            assert result['start']==1 and result['step']==3
            np.testing.assert_allclose(expect,np.load('m0d1s0_vdp.npz')['paths'],rtol=0,atol=0)
            assert train.work('m0d0s0',cfg,time.time()+360,'cpu')['step']==1
            print('PASS widths, scratch, pretrain, exact CPU resumed scenarios')
        finally:os.chdir(here)
if __name__=='__main__':run()
