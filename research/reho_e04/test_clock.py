import run_e04
import numpy as np
from dynamics import trace,TRUE
def test_clocks():
    clock,roll,prob,pick=trace(np.random.default_rng(940).normal(size=(3,640)),TRUE)
    assert roll.shape==(3,640) and np.isfinite(roll[:,15:]).all()
    assert np.array_equal(clock,np.arange(95,640,16))
    assert pick.shape==(4,3,len(clock)) and prob.shape==(2,3,len(clock),8)
