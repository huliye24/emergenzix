"""Offline Chronos-Bolt marginal quantiles, coupled by neighbor path ranks."""
import os
os.environ.update(HF_HUB_OFFLINE='1',CUDA_VISIBLE_DEVICES='',HF_HUB_DISABLE_TELEMETRY='1')
from pathlib import Path
import torch
import numpy as np
from chronos import BaseChronosPipeline
from worlds import load,TEST
torch.set_num_threads(1)
model=Path.home()/'emergenzix-chronos-v2.3.2/hf-cache/hub/models--amazon--chronos-bolt-small/snapshots/772f3d25d38aec6d914c8949dab4462e2d46f5d8'
pipe=BaseChronosPipeline.from_pretrained(str(model),device_map='cpu',local_files_only=True)
for k in TEST:
    a=load(k)
    ranks=np.argsort(np.argsort(load('NN_'+k)['paths'],axis=1),axis=1)
    levels=np.arange(1,10)/10
    q=torch.cat([pipe.predict_quantiles(x,prediction_length=32,quantile_levels=levels.tolist())[0]
                 for x in torch.from_numpy(a['x'][:,:128]).split(32)]).numpy()
    assert q.shape==(256,32,9) and np.isfinite(q).all()
    v=np.clip(((ranks+.5)/32)*10-1,0,8)
    paths=np.zeros_like(v)
    q.sort(axis=-1)
    for j in range(9):paths+=np.maximum(1-abs(v-j),0)*q[:,None,:,j]
    np.savez('Chronos_'+k+'.npz',paths=paths.astype('f'),uid=a['uid'])
    print(k,paths.shape)
