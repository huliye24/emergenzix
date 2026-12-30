import json, pathlib
ROOT = pathlib.Path(__file__).resolve().parents[1]
D01 = ROOT / "d01"


def test_inventory_verified():
    inv = json.loads((D01 / "audit/inventory.json").read_text())
    assert inv["status"] == "PASS"
    assert inv["local_checks"]["local_sha_match"] is True


def test_rights_hold_no_valid_credential():
    r = json.loads((D01 / "rights_clearance.json").read_text())
    assert r["status"] == "HOLD"
    assert r["valid_credentials"] == []
    assert r["can_model_train"] is False and r["can_automated_trade"] is False


def test_temporal_metadata_only():
    t = json.loads((D01 / "audit/temporal_audit.json").read_text())
    assert t["rows"] == 20108 and t["gaps_gt_4h"] == 31 and t["late_available_after_close"] == 11
    assert t["price_values_exported"] is False
    assert t["status"] == "AUDIT_ONLY_WITH_DECLARED_GAPS"


def test_synthetic_invariants_pass():
    s = json.loads((D01 / "audit/synthetic_gap_results.json").read_text())
    assert s["status"] == "SYNTHETIC_ONLY"
    assert s["overall_invariants_pass"] is True
    for v in s["cases"].values():
        assert v["duplicates"] == 0 and v["leakage"] == 0 and v["erroneous_fills"] == 0


def test_verify_blocks_f01():
    v = json.loads((D01 / "audit/verification.json").read_text())
    assert v["status"] == "HOLD" and v["F01_started"] is False
    assert v["D01_D_independent_verify"] == "HOLD"
