import pytest

from emergenzix_api.evolution_campaign import (
    FITNESS, build_cpu_validation_export, candidate_record, pareto_front,
    qualification_gate, validate_campaign,
)


def config():
    return {
        "campaign": "tsmom-generation-2", "parent": "tsmom-range-vol15-540",
        "candidate_budget": 32, "generation_budget": 5, "gpu_node": "a10g",
        "fitness": list(FITNESS), "blind_validation": "cpu",
        "automatic_promotion": False,
    }


def record(campaign_id, ordinal, values):
    return candidate_record(
        campaign_id=campaign_id, generation=1, ordinal=ordinal,
        parent_ids=["tsmom-range-vol15-540"], parameters={"x": ordinal},
        fitness=dict(zip(FITNESS, values)), seed=ordinal,
        environment={"device": "cuda:0"},
    )


def test_campaign_is_research_only_and_content_addressed():
    first = validate_campaign(config())
    second = validate_campaign(config())
    assert first["campaign_id"] == second["campaign_id"]
    assert first["live_order_permission"] is False
    assert first["automatic_promotion"] is False


@pytest.mark.parametrize("field,value", [
    ("automatic_promotion", True), ("blind_validation", "gpu"),
    ("gpu_node", "cpu"), ("candidate_budget", 1),
])
def test_campaign_fails_closed(field, value):
    payload = config(); payload[field] = value
    with pytest.raises(ValueError):
        validate_campaign(payload)


def test_pareto_and_cpu_export_do_not_promote():
    campaign = validate_campaign(config())
    strong = record(campaign["campaign_id"], 0, (2, 1, 4, 3, .8))
    weak = record(campaign["campaign_id"], 1, (1, 0, 8, 4, .5))
    tradeoff = record(campaign["campaign_id"], 2, (3, -1, 6, 2, .7))
    assert {row["candidate_id"] for row in pareto_front([strong, weak, tradeoff])} == {
        strong["candidate_id"], tradeoff["candidate_id"],
    }
    export = build_cpu_validation_export(campaign, [strong, weak, tradeoff])
    assert weak["candidate_id"] not in export["candidate_packages"]
    assert export["status"] == "AWAITING_CPU_BLIND_VALIDATION"
    assert export["automatic_promotion"] is False


def test_qualification_rejects_inactive_candidate_even_with_low_risk():
    result = qualification_gate(
        fitness=dict(zip(FITNESS, (0, 0, 0, 0, 0))),
        diagnostics={"median_rebalances": 0, "active_path_rate": 0},
        parent_fitness=dict(zip(FITNESS, (-.02, -.1, .2, 4, .3))),
        min_median_rebalances=2, min_active_path_rate=.25,
        min_regime_coverage=2 / 9, min_parent_objectives_improved=2,
    )
    assert result["eligible_for_cpu_blind_validation"] is False
    assert result["checks"]["minimum_median_rebalances"] is False


def test_empty_export_does_not_request_blind_validation():
    campaign = validate_campaign(config())
    export = build_cpu_validation_export(campaign, [])
    assert export["status"] == "NO_QUALIFIED_CANDIDATES"
