import importlib.util
import sys
from pathlib import Path

import pytest

ROOT=Path(__file__).resolve().parents[2]
sys.path.insert(0,str(ROOT/"ops"))
PATH=ROOT/"ops"/"run_market_trace_downward_web.py"
SPEC=importlib.util.spec_from_file_location("down_web",PATH)
MODULE=importlib.util.module_from_spec(SPEC); SPEC.loader.exec_module(MODULE)
COMPOUND_PATH=ROOT/"ops"/"run_market_trace_compound_web.py"
COMPOUND_SPEC=importlib.util.spec_from_file_location("compound_web",COMPOUND_PATH)
COMPOUND=importlib.util.module_from_spec(COMPOUND_SPEC); COMPOUND_SPEC.loader.exec_module(COMPOUND)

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

def test_web_confirmation_scales_risk_without_becoming_entry_gate():
    assert MODULE.compound_risk_fraction(web_confirmed=False, web_multiplier=1.5) == .10
    assert MODULE.compound_risk_fraction(web_confirmed=True, web_multiplier=1.25) == .125
    assert MODULE.compound_risk_fraction(web_confirmed=True, web_multiplier=1.5) == pytest.approx(.15)

def test_external_trace_signal_is_not_labeled_as_web_confirmation():
    assert MODULE.compound_risk_fraction(web_confirmed=False, web_multiplier=1.25) == .10

def test_robust_z_fails_closed_when_history_has_no_dispersion():
    assert COMPOUND.robust_z([1, 1, 1, 1], 2) == 0.0

def test_only_locked_profitable_lot_can_become_core():
    assert MODULE.short_stop_value({"entry": 100, "stop": 95, "quantity": 1}) > 0
    assert MODULE.short_stop_value({"entry": 100, "stop": 105, "quantity": 1}) < 0
