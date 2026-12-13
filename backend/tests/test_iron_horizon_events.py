"""Offline tests for Iron Horizon event collection and filtering."""

from __future__ import annotations

import json
from datetime import UTC, date, datetime
from pathlib import Path

import pytest

from emergenzix_api import iron_horizon_events as events

NOW = datetime(2026, 12, 13, 12, 0, tzinfo=UTC)
SINCE = date(2026, 12, 1)

SUBMISSIONS = {
    "name": "MICRON TECHNOLOGY INC",
    "filings": {"recent": {
        "form": ["8-K", "10-Q", "8-K"],
        "filingDate": ["2026-12-10", "2026-12-05", "2026-12-01"],
        "accessionNumber": [
            "0000723125-26-000010", "0000723125-26-000009", "0000723125-26-000008",
        ],
        "items": ["2.02,9.01", "", "1.01"],
        "primaryDocument": ["mu-8k.htm", "mu-10q.htm", "mu-agreement.htm"],
        "acceptanceDateTime": [
            "2026-12-10T16:05:00.000Z", "2026-12-05T17:10:00.000Z",
            "2026-12-01T13:30:00.000Z",
        ],
        "reportDate": ["2026-12-10", "2026-10-31", "2026-12-01"],
    }},
}

YAHOO_RSS = b"""<?xml version="1.0"?><rss version="2.0"><channel>
<item><title>Micron says HBM capacity is sold out into 2027</title>
<link>https://finance.yahoo.com/x1</link><guid>y1</guid>
<description>Micron Technology raised capex guidance for HBM.</description>
<pubDate>Fri, 11 Dec 2026 14:00:00 +0000</pubDate></item>
<item><title>Unrelated retailer beats earnings</title>
<link>https://finance.yahoo.com/x2</link><guid>y2</guid>
<description>No semiconductor content.</description>
<pubDate>Fri, 11 Dec 2026 13:00:00 +0000</pubDate></item>
</channel></rss>"""

PRNEWSWIRE_RSS = b"""<?xml version="1.0"?><rss version="2.0"><channel>
<item><title>Micron Technology announces HBM4 sampling</title>
<link>https://www.prnewswire.com/x1</link><guid>p1</guid>
<description>Micron begins sampling HBM4 to AI accelerator customers.</description>
<pubDate>Thu, 10 Dec 2026 12:00:00 +0000</pubDate></item>
<item><title>Une societe energetique leve des fonds</title>
<link>https://www.prnewswire.com/x2</link><guid>p2</guid>
<description>Aucun rapport avec les semiconducteurs.</description>
<pubDate>Thu, 10 Dec 2026 11:00:00 +0000</pubDate></item>
</channel></rss>"""

SEEKINGALPHA_RSS = b"""<?xml version="1.0"?><rss version="2.0"><channel>
<item><title>AMD downgraded as DRAM pricing pressure spreads</title>
<link>https://seekingalpha.com/x1</link><guid>s1</guid>
<description>Analyst cites memory pricing risk for AMD.</description>
<pubDate>Wed, 09 Dec 2026 09:30:00 +0000</pubDate></item>
</channel></rss>"""


def test_sec_filings_map_items_to_chain_categories(monkeypatch) -> None:
    monkeypatch.setattr(events, "_http_get", lambda url, **kwargs: json.dumps(SUBMISSIONS).encode())
    made, status = events.collect_sec_filings("MU", 723125, since=SINCE, collected_at=NOW)
    assert status["ok"] and status["accepted"] == 3
    by_form = {}
    for event in made:
        by_form[f"{event['form']}:{','.join(event['items'])}"] = event
    earnings = by_form["8-K:2.02,9.01"]
    agreement = by_form["8-K:1.01"]
    quarterly = by_form["10-Q:"]
    assert earnings["category"] == "LAGGING"      # financial confirmation
    assert agreement["category"] == "LEADING"     # material agreement
    assert quarterly["form"] == "10-Q"
    assert earnings["source"] == "sec_submissions"
    assert earnings["published_at"].startswith("2026-12-10")
    assert earnings["raw_sha256"]


def test_rss_keeps_only_watched_companies(monkeypatch) -> None:
    monkeypatch.setattr(events, "_http_get", lambda url, **kwargs: YAHOO_RSS)
    made, status = events.collect_rss(
        "yahoo_rss", "https://fixture.invalid", since=SINCE, tickers=("MU",),
        collected_at=NOW,
    )
    assert status["rows"] == 2
    assert len(made) == 1
    assert "HBM" in made[0]["topics"]
    assert made[0]["category"] == "LEADING"
    assert made[0]["relevance"] >= 0.55


def test_topic_rules_classify_leading_and_lagging_evidence() -> None:
    topics, category, bonus = events._topics("HBM capacity sold out, capex raised")
    assert "HBM" in topics and "CAPACITY" in topics and "CAPEX" in topics
    assert category == "LEADING" and bonus > 0
    topics, category, _ = events._topics("DRAM contract pricing rises again")
    assert "MEMORY_PRICING" in topics and category == "COINCIDENT"
    topics, category, _ = events._topics("New export controls hit memory shipments")
    assert "POLICY" in topics and category == "LEADING"
    topics, category, _ = events._topics("Quarterly revenue and gross margin beat")
    assert category == "LAGGING"


def test_store_is_append_only_and_dedupes(monkeypatch, tmp_path: Path) -> None:
    monkeypatch.setattr(events, "_http_get", lambda url, **kwargs: YAHOO_RSS)
    made, _ = events.collect_rss(
        "yahoo_rss", "https://fixture.invalid", since=SINCE, tickers=("MU",),
        collected_at=NOW,
    )
    store = events.EventStore(tmp_path)
    first = store.append(made)
    second = store.append(made)
    assert first["written"] == 1 and first["duplicates"] == 0
    assert second["written"] == 0 and second["duplicates"] == 1
    lines = list((tmp_path / "events").glob("events-*.jsonl"))
    assert len(lines) == 1
    assert len(lines[0].read_text(encoding="utf-8").strip().splitlines()) == 1
    raw = list((tmp_path / "raw").rglob("*.json"))
    assert len(raw) == 1


def test_failed_source_is_recorded_and_other_sources_survive(monkeypatch, tmp_path: Path) -> None:
    monkeypatch.setattr(events, "_http_get", lambda url, **kwargs: YAHOO_RSS)
    fetchers = events.default_fetchers()
    fetchers["sec_submissions"] = lambda *args, **kwargs: (_ for _ in ()).throw(
        events.SourceError("provider down")
    )
    report = events.run_collection(
        root=tmp_path, tickers=("MU",), since_days=7, fetchers=fetchers,
        collected_at=NOW,
    )
    assert report["failed_sources"] >= 1
    assert report["collected"] >= 1


def test_unknown_ticker_and_bad_window_fail_closed(tmp_path: Path) -> None:
    with pytest.raises(ValueError, match="unknown tickers"):
        events.run_collection(root=tmp_path, tickers=("NVDA",), fetchers={})
    with pytest.raises(ValueError, match="since_days"):
        events.run_collection(root=tmp_path, tickers=("MU",), since_days=0, fetchers={})


def test_cik_mismatch_fails_closed(monkeypatch) -> None:
    payload = {"0": {"cik_str": 999999, "ticker": "MU", "title": "MICRON TECHNOLOGY INC"}}
    monkeypatch.setattr(events, "_http_get", lambda url, **kwargs: json.dumps(payload).encode())
    with pytest.raises(events.SourceError, match="CIK changed"):
        events.resolve_ciks()


def test_category_priority_prefers_leading_evidence() -> None:
    topics, category, _ = events._topics("DRAM contract pricing rises as capex expands")
    assert "DRAM" in topics and "CAPEX" in topics
    assert category == "LEADING", "a leading signal must outrank coincident pricing"
    event = events._event(
        source="sec_submissions", source_id="a9", ticker="MU",
        title="Micron Technology filed 8-K (items 2.02, 9.01)",
        summary="8-K filed 2026-12-10", url="https://sec.gov/a9",
        published_at=NOW, event_type="FILING", form="8-K",
        items=("2.02", "9.01"), payload={}, collected_at=NOW,
    )
    assert event["category"] == "LAGGING", "9.01 must not dilute the earnings item"
    policy = events._topics("US closes three China AI chip loopholes")
    assert "POLICY" in policy[0] and policy[1] == "LEADING"


def test_digest_collapses_duplicate_filings() -> None:
    first = events._event(
        source="sec_submissions", source_id="b1", ticker="SHAZ",
        title="SharonAI Holdings filed 424B3", summary="", url="https://sec.gov/b1",
        published_at=NOW, event_type="FILING", form="424B3", items=(),
        payload={"n": 1}, collected_at=NOW,
    )
    second = events._event(
        source="sec_submissions", source_id="b2", ticker="SHAZ",
        title="SharonAI Holdings filed 424B3", summary="", url="https://sec.gov/b2",
        published_at=NOW, event_type="FILING", form="424B3", items=(),
        payload={"n": 2}, collected_at=NOW,
    )
    assert first["event_id"] != second["event_id"]
    assert first["title_fingerprint"] == second["title_fingerprint"]
    unique = events.unique_events([first, second])
    assert len(unique) == 1
    digest = events.build_digest(unique, tickers=("SHAZ",), min_relevance=0.5)
    assert digest["counts"]["SHAZ"] == 1


def test_digest_threshold_and_markdown() -> None:
    high = events._event(
        source="sec_submissions", source_id="a1", ticker="MU",
        title="Micron 8-K", summary="HBM capacity capex guidance",
        url="https://sec.gov/a1", published_at=NOW, event_type="FILING",
        form="8-K", items=("1.01",), payload={"form": "8-K"}, collected_at=NOW,
    )
    low = events._event(
        source="seekingalpha_rss", source_id="a2", ticker="AMD",
        title="AMD mentioned in passing", summary="",
        url="https://sa/a2", published_at=NOW, event_type="NEWS",
        form=None, items=(), payload={}, collected_at=NOW,
    )
    digest = events.build_digest([high, low], tickers=("MU", "AMD"), min_relevance=0.5)
    assert digest["counts"]["MU"] == 1
    assert digest["counts"]["AMD"] == 0
    text = events.render_digest_markdown(digest)
    assert "## MU" in text and "## AMD" in text
    assert "no order permission" in text
    assert digest["order_permission"] is False
