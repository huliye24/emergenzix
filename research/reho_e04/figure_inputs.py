"""Deterministic post hoc illustrations, never used to set gates."""
import numpy as np,sys
from pathlib import Path
a=np.load(Path(sys.argv[1])/'sealed/diagnostics.npz')
out=Path(sys.argv[2])
c=a['clock'];i=np.where(c==351)[0][0];p=a['probs'][0];q=a['picks'][2,:,i]
sets=[]
for g in [1,2,3,6]:
    sets.append(np.column_stack([np.full(len(c),g),c,p[32*g:32*g+32,:,g].mean(0),
                           p[32*g:32*g+32,:,0].mean(0),a['probs'][1,32*g:32*g+32,:,g].mean(0)]))
np.savetxt(out/'post.csv',np.concatenate(sets),delimiter=',')
# First eligible world per category, ordered by ID. Failure = G6 never called through 128.
examples=[]
for j,(g,eligible) in enumerate([(1,q==1),(2,(q!=2)&(q!=8)),(3,q==8),(6,~(a['picks'][2,:,i-1:i+7]==6).any(1))]):
    w=32*g+np.flatnonzero(eligible[g*32:g*32+32])[0]
    t=np.arange(256,448)
    examples.append(np.column_stack([np.full(192,j),np.full(192,w%32),t,a['x'][w,t],a['s'][w,t],np.full(192,q[w])]))
np.savetxt(out/'examples.csv',np.concatenate(examples),delimiter=',')
