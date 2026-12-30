import json, pathlib, zipfile
import pandas as pd
ROOT = pathlib.Path(__file__).resolve().parents[1]


def test_a0_release_hash_and_repro():
    m = json.loads((ROOT / "repro/ee02_manifest.json").read_text())
    r = json.loads((ROOT / "repro/ee02_repro.json").read_text())
    assert m["status"] == "PASS" and m["release_zip"]["match"] is True
    assert m["historical_gap"]["freeze_manifest_code_count"] == 4
    assert m["historical_gap"]["final_code_manifest_count"] == 22
    assert r["all_primary_metric_checks_pass"] is True
    assert r["labels_reconstructed"] is True


def test_event_adequacy_and_hold():
    ev = json.loads((ROOT / "data/frozen/event_stats.json").read_text())
    for s in ["S01", "S02", "S03"]:
        assert ev[s]["sealed_processes"] >= 30
    h = json.loads((ROOT / "results/h_decisions_ee03a.json").read_text())
    assert h["hold"]["R2"].startswith("HOLD")
    assert h["hold"]["R3"].startswith("HOLD")


def test_predictions_have_complete_labels_and_selection():
    for s in ["S01", "S02"]:
        d = pd.read_csv(ROOT / f"results/predictions_ee03a_{s}.csv", usecols=["setting", "label", "U0", "U1", "U2", "U3"])
        for c in ["U0", "U1", "U2", "U3"]:
            assert d[c].notna().all()
        assert set(["N0", "N5", "N10", "N25", "N50", "M_mild", "M_severe"]).issubset(set(d.setting.unique()))
    for s in ["S01", "S02"]:
        for k in ["R1_C1", "R4_C1"]:
            d = pd.read_csv(ROOT / f"results/predictions_ee03a_{s}.csv", usecols=[k])
            assert d[k].between(0, 1).all()


def test_h_decisions_are_frozen_negative():
    h = json.loads((ROOT / "results/h_decisions_ee03a.json").read_text())
    assert h["H1"]["decision"] == "NOT SUPPORTED"
    assert h["H2"]["decision"] == "NOT SUPPORTED"
    assert h["H3"]["decision"] == "NOT SUPPORTED"
    assert h["H2"]["R2_R3"] == "HOLD"
