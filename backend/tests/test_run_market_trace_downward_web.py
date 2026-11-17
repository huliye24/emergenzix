import importlib.util
import sys
from pathlib import Path

ROOT=Path(__file__).resolve().parents[2]
sys.path.insert(0,str(ROOT/"ops"))
PATH=ROOT/"ops"/"run_market_trace_downward_web.py"
SPEC=importlib.util.spec_from_file_location("down_web",PATH)
MODULE=importlib.util.module_from_spec(SPEC); SPEC.loader.exec_module(MODULE)

def test_short_stop_profit_and_loss_are_mirrored():
    profitable={"entry":100,"stop":90,"quantity":1}
    losing={"entry":100,"stop":110,"quantity":1}
    assert MODULE.short_stop_value(profitable)>0
    assert MODULE.short_stop_value(losing)<0

def test_short_stop_requires_two_steps_to_cross_cost():
    lot={"entry":100,"stop":110,"stage":0}
    assert MODULE.apply_short_zone(lot,101)
    assert lot["stop"]>100
    assert MODULE.apply_short_zone(lot,98)
    assert lot["stop"]<100
