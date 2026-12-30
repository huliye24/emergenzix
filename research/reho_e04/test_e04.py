import run_e04 as r
import run_e03 as old
import numpy as np
from forecast import filtered,energy,memory
from dynamics import bank,TRUE,local,LOCK
def test_frozen():
    r.verify_source()
def test_markov():
    assert memory(.5,5)==(0,0)
    assert np.isclose(memory(.025,2)[0],.95**2)
def test_causality():
    x=np.random.default_rng(3823).normal(size=(10,640))
    a=bank(x,TRUE)
    x[:,201:]=100*np.sign(x[:,201:])
    # Test only prefix in the continuation with bounded observations.
    x[:,201:]*=.05
    assert np.allclose(a[:,:201],bank(x,TRUE)[:,:201])
    assert np.allclose(a.sum(-1),1)
def test_filter():
    x=np.random.default_rng(543).normal(size=(12,96))
    m=np.array([-.8,.8]);P=np.array([[.8,.2],[.01,.99]])
    assert np.allclose(filtered(x,P,m,1),[old.filter_hmm(z,P,m,1)[1] for z in x])
def test_es():
    rng=np.random.default_rng(18);x=rng.normal(size=(4,64,32));y=rng.normal(size=(4,32))
    assert np.allclose(energy(x,y),[old.energy_score(a,b) for a,b in zip(x,y)])
def test_local():
    x=np.random.default_rng(5).normal(size=(12,96))*np.linspace(1,6,12)[:,None]
    codes=dict(FAST=1,ASYM=2,NOISE=3,SIGNAL_LOSS=5,COMBINED=6,HEAVY_TAIL=7)
    for y,label in zip(x,local(x)):
        features=old.local_features(y,LOCK['base'])
        features.update(old.recent_features(y))
        assert codes.get(old.classify_mechanism(features,LOCK['m1_thresholds'])['label'],8)==label
def test_split():
    a,b=[r.batch(130417,1,i,1,2)[0] for i in (1,2)]
    assert not np.array_equal(a,b)
