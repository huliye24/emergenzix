from pathlib import Path

import yaml

from emergenzix_api.evolution_campaign import validate_campaign


ROOT = Path(__file__).resolve().parents[2]


def test_market_making_campaign_is_cpu_blind_and_never_auto_promotes():
    path = ROOT / "ops" / "campaigns" / "avellaneda-stoikov-generation-1.yaml"
    campaign = validate_campaign(yaml.safe_load(path.read_text(encoding="utf-8")))
    assert campaign["blind_validation"] == "cpu"
    assert campaign["automatic_promotion"] is False
    assert campaign["live_order_permission"] is False
    assert campaign["qualification"]["min_median_rebalances"] == 20
