"""Iron Horizon event intake: collect, normalise and filter company events.

This is the "Event Collection + Event Filtering" slice of the Long-term Causal
Intelligence system. It watches three instruments (MU, SHAZ, AMD) and writes an
append-only, provenance-carrying event store plus a filtered daily digest.

Sources are public and each one keeps its raw payload:

* SEC EDGAR submissions — every filing a company made (form, item codes, date);
* Yahoo Finance headline RSS — market headlines per ticker;
* Google News RSS — per-company search, reached through the local proxy;
* PR Newswire releases RSS — filtered to the three companies;
* Seeking Alpha market currents RSS — filtered to the three companies.

When ``proxy`` (or ``IRON_HORIZON_PROXY``) is set, every request is routed
through it. The node's mihomo listens on 127.0.0.1:7890; without it Google News
is unreachable from that network.

Nothing here places orders, promotes a strategy or calls an exchange. The store
is research evidence: raw payload hash, source, source id, publish time, collect
time, topic tags and a relevance score are all retained so a later model can be
re-checked against the same evidence.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET
from datetime import UTC, date, datetime, timedelta
from email.utils import parsedate_to_datetime
from pathlib import Path
from typing import Any, Callable, Iterable, Mapping, Sequence

USER_AGENT = "IronHorizon-Research/0.1 (research@example.invalid)"
TICKERS = ("MU", "SHAZ", "AMD", "BTC", "ETH")
# Bump when the taxonomy or scoring changes, so stored events can be told apart
# from a later re-classification of the same raw payload.
CLASSIFIER_VERSION = "iron-horizon-events-v1.3"

# Pinned so a provider outage cannot silently change the watch list. The CIK is
# re-verified against company_tickers.json on every run.
COMPANIES: dict[str, dict[str, Any]] = {
    "MU": {
        "name": "Micron Technology",
        "cik": 723125,
        "aliases": ("micron", r"\bmu\b"),
    },
    "SHAZ": {
        "name": "SharonAI Holdings",
        "cik": 2068385,
        "aliases": ("sharonai", "sharon ai", r"\bshaz\b"),
    },
    "AMD": {
        "name": "Advanced Micro Devices",
        "cik": 2488,
        "aliases": ("advanced micro devices", r"\bamd\b"),
    },
    "BTC": {
        "name": "Bitcoin",
        "cik": None,
        "aliases": ("bitcoin", r"\bbtc\b"),
        "yahoo_symbol": "BTC-USD",
    },
    "ETH": {
        "name": "Ethereum",
        "cik": None,
        "aliases": ("ethereum", r"\beth\b"),
        "yahoo_symbol": "ETH-USD",
    },
}

# 8-K item codes that carry a direction for the causal chain.
ITEM_RULES: dict[str, tuple[str, str]] = {
    "1.01": ("AGREEMENT", "LEADING"),
    "2.01": ("M_AND_A", "LEADING"),
    "2.02": ("EARNINGS", "LAGGING"),
    "2.03": ("DEBT", "COINCIDENT"),
    "2.05": ("RESTRUCTURING", "LEADING"),
    "2.06": ("IMPAIRMENT", "LAGGING"),
    "3.01": ("DELISTING", "LAGGING"),
    "5.02": ("GOVERNANCE", "COINCIDENT"),
    "7.01": ("DISCLOSURE", "COINCIDENT"),
    "8.01": ("OTHER_EVENT", "COINCIDENT"),
    "9.01": ("EXHIBITS", "COINCIDENT"),
}

# Topic taxonomy: (topic, pattern, category, weight).
TOPIC_RULES: tuple[tuple[str, str, str, float], ...] = (
    ("HBM", r"\bhbm[\s-]?\d?[a-z]?\b|\bhigh bandwidth memory\b", "LEADING", 0.12),
    ("DRAM", r"\bdram\b", "COINCIDENT", 0.08),
    ("NAND", r"\bnand\b", "COINCIDENT", 0.08),
    ("MEMORY_PRICING", r"\b(price|pricing|contract price|spot price|asp)\w*\b.{0,30}"
                       r"\b(memory|dram|nand|hbm)\b|\b(memory|dram|nand|hbm)\b.{0,30}"
                       r"\b(price|pricing|asp)\w*\b", "COINCIDENT", 0.12),
    ("CAPEX", r"\b(capex|capital expenditure|capital spending|capital budget)\b",
     "LEADING", 0.12),
    ("CAPACITY", r"\b(capacity|fab|wafer|cleanroom|expansion|ramp)\b", "LEADING", 0.08),
    ("DEMAND", r"\b(demand|order|orders|backlog|bookings|book-to-bill|allocation)\b",
     "LEADING", 0.10),
    ("GUIDANCE", r"\b(guidance|outlook|forecast|raises?|cuts?|sees?)\b.{0,40}"
                 r"\b(revenue|sales|margin|eps|earnings)\b|\b(revenue|sales|margin)\b"
                 r".{0,20}\b(guidance|outlook)\b", "LEADING", 0.12),
    ("EARNINGS", r"\b(earnings|quarterly results|revenue|gross margin|eps|profit)\b",
     "LAGGING", 0.06),
    ("POLICY", r"\b(export control\w*|export restriction\w*|chip loophole\w*|"
               r"export loophole\w*|tariff\w*|subsid\w+|chips act|sanction\w*|ban|"
               r"regulation\w*|entity list)\b", "LEADING", 0.12),
    ("DEAL", r"\b(deal|agreement|award\w*|win\w*|lands?|"
             r"purchase order|supply agreement)\b", "LEADING", 0.10),
    ("CAPITAL_RETURN", r"\b(buyback\w*|repurchase\w*|dividend\w*|capital return)\b",
     "COINCIDENT", 0.08),
    ("OWNERSHIP", r"\b(stake|ownership|13d|13g|activist)\b", "COINCIDENT", 0.08),
    ("SUPPLY", r"\b(shortage|oversupply|supply|allocation)\b", "COINCIDENT", 0.08),
    ("AI_DEMAND", r"\b(ai (server|datacenter|data center|accelerator)|h100|h200|b200|"
                  r"gpu|inference|training cluster)\b", "LEADING", 0.10),
    ("PRODUCT", r"\b(roadmap|sampling|mass production|tape.?out|process node|"
                r"1[0-9]a?[- ]?nm|hbm4|ddr5|lpddr)\b", "LEADING", 0.08),
    ("COMPETITION", r"\b(competitor|market share|price war|oversupply|shortage|crown)\b",
     "COINCIDENT", 0.08),
    ("ANALYST", r"\b(upgrade[sd]?|downgrade[sd]?|price target|initiat\w+ coverage)\b",
     "COINCIDENT", 0.04),
    ("LEGAL", r"\b(lawsuit|litigation|investigation|subpoena|settlement|sec probe)\b",
     "COINCIDENT", 0.06),
)

SOURCE_WEIGHT = {
    "sec_submissions": 0.55,
    "yahoo_rss": 0.40,
    "google_news_rss": 0.38,
    "coindesk_rss": 0.40,
    "prnewswire_rss": 0.45,
    "seekingalpha_rss": 0.32,
}

FORM_PRIORITY = {"8-K": 0.10, "10-Q": 0.08, "10-K": 0.08, "S-1": 0.05, "424B3": 0.02}

# Filings whose meaning is decided by the form itself rather than by keywords.
FORM_CATEGORIES: dict[str, tuple[str, str]] = {
    "3": ("INSIDER", "COINCIDENT"),
    "4": ("INSIDER", "COINCIDENT"),
    "5": ("INSIDER", "COINCIDENT"),
    "144": ("INSIDER", "COINCIDENT"),
    "S-1": ("FINANCING", "LEADING"),
    "S-3": ("FINANCING", "COINCIDENT"),
    "S-3ASR": ("FINANCING", "COINCIDENT"),
    "424B3": ("FINANCING", "COINCIDENT"),
    "424B5": ("FINANCING", "COINCIDENT"),
    "SC 13D": ("OWNERSHIP", "LEADING"),
    "SC 13G": ("OWNERSHIP", "COINCIDENT"),
    "DEF 14A": ("GOVERNANCE", "COINCIDENT"),
    "10-Q": ("EARNINGS", "LAGGING"),
    "10-K": ("EARNINGS", "LAGGING"),
    "8-K": ("DISCLOSURE", "COINCIDENT"),
}


class SourceError(RuntimeError):
    """A provider failed; the run records it and keeps other sources."""


def resolve_ciks(timeout: float = 30.0, proxy: str | None = None) -> dict[str, int]:
    """Verify the pinned CIKs against the SEC ticker map."""
    raw = _http_get(
        "https://www.sec.gov/files/company_tickers.json", timeout=timeout, proxy=proxy,
    )
    try:
        table = json.loads(raw)
    except json.JSONDecodeError as error:
        raise SourceError("sec ticker map was not JSON") from error
    by_ticker = {
        str(item["ticker"]).upper(): int(item["cik_str"])
        for item in table.values()
        if isinstance(item, dict) and item.get("ticker") and item.get("cik_str")
    }
    resolved: dict[str, int] = {}
    for ticker, meta in COMPANIES.items():
        if meta.get("cik") is None:
            # BTC / ETH have no SEC filer identity; their events come from news feeds.
            continue
        cik = by_ticker.get(ticker)
        if cik is None:
            raise SourceError(f"{ticker} is not in the SEC ticker map")
        if cik != int(meta["cik"]):
            raise SourceError(
                f"{ticker} CIK changed from {meta['cik']} to {cik}; review before collecting"
            )
        resolved[ticker] = cik
    return resolved


def _http_get(
    url: str, *, timeout: float = 30.0, proxy: str | None = None,
    retries: int = 2,
) -> bytes:
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})
    if proxy:
        opener = urllib.request.build_opener(
            urllib.request.ProxyHandler({"http": proxy, "https": proxy})
        )
    else:
        opener = None
    attempt = 0
    while True:
        try:
            if opener is not None:
                with opener.open(request, timeout=timeout) as response:
                    return response.read()
            with urllib.request.urlopen(request, timeout=timeout) as response:
                return response.read()
        except urllib.error.HTTPError as error:
            retryable = error.code in (429, 500, 502, 503, 504)
            if not retryable or attempt >= retries:
                raise SourceError(
                    f"request failed (HTTP {error.code})"
                ) from error
        except (urllib.error.URLError, TimeoutError) as error:
            if attempt >= retries:
                raise SourceError(
                    f"request failed ({type(error).__name__})"
                ) from error
        attempt += 1
        time.sleep(1.5 * attempt)


def _sha256(text: str) -> str:
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def _iso_utc(value: datetime) -> str:
    return value.astimezone(UTC).replace(microsecond=0).isoformat()


def _rss_items(raw: bytes) -> list[dict[str, str]]:
    try:
        root = ET.fromstring(raw)
    except ET.ParseError as error:
        raise SourceError("rss payload was not parseable") from error
    items = []
    for node in root.findall("./channel/item"):
        items.append({
            "title": (node.findtext("title") or "").strip(),
            "link": (node.findtext("link") or "").strip(),
            "guid": (node.findtext("guid") or "").strip(),
            "description": (node.findtext("description") or "").strip(),
            "published": (node.findtext("pubDate") or "").strip(),
        })
    return items


def _parse_published(text: str) -> datetime | None:
    if not text:
        return None
    try:
        parsed = parsedate_to_datetime(text)
    except (TypeError, ValueError):
        return None
    if parsed.tzinfo is None:
        parsed = parsed.replace(tzinfo=UTC)
    return parsed


def _strip_html(text: str) -> str:
    return re.sub(r"<[^>]+>", " ", text or "").replace("&amp;", "&").strip()


def _match_tickers(text: str) -> list[str]:
    lowered = text.lower()
    matched = []
    for ticker, meta in COMPANIES.items():
        for alias in meta["aliases"]:
            if re.search(alias, lowered):
                matched.append(ticker)
                break
    return matched


CATEGORY_PRIORITY = {"LEADING": 3, "COINCIDENT": 2, "LAGGING": 1, "UNCLASSIFIED": 0}
# 9.01 is attached to almost every 8-K and says nothing about the substance.
NON_SUBSTANTIVE_ITEMS = {"9.01"}


def _topics(text: str) -> tuple[list[str], str, float]:
    """Return matched topics, the strongest category and the score bonus."""
    lowered = text.lower()
    matches: list[tuple[str, str, float]] = []
    for topic, pattern, topic_category, weight in TOPIC_RULES:
        if re.search(pattern, lowered):
            matches.append((topic, topic_category, weight))
    topics = [topic for topic, _, _ in matches]
    bonus = min(0.30, sum(weight for _, _, weight in matches))
    category = "UNCLASSIFIED"
    if matches:
        category = max(
            matches,
            key=lambda item: (CATEGORY_PRIORITY[item[1]], item[2]),
        )[1]
    return topics, category, bonus


def _event(
    *, source: str, source_id: str, ticker: str, title: str, summary: str,
    url: str, published_at: datetime | None, event_type: str,
    form: str | None, items: Sequence[str], payload: Mapping[str, Any],
    collected_at: datetime,
) -> dict[str, Any]:
    text = f"{title} {summary}"
    topics, category, bonus = _topics(text)
    if category == "UNCLASSIFIED":
        item_categories = [
            ITEM_RULES[item][1] for item in items
            if item in ITEM_RULES and item not in NON_SUBSTANTIVE_ITEMS
        ]
        if item_categories:
            category = max(item_categories, key=lambda value: CATEGORY_PRIORITY[value])
        else:
            form_rule = FORM_CATEGORIES.get((form or "").upper())
            if form_rule:
                category = form_rule[1]
    if source != "sec_submissions" and ticker in _match_tickers(title):
        bonus += 0.12
    relevance = SOURCE_WEIGHT[source] + bonus + FORM_PRIORITY.get(form or "", 0.0)
    relevance = round(max(0.0, min(1.0, relevance)), 4)
    fingerprint = re.sub(r"[^a-z0-9 ]", " ", title.lower())
    fingerprint = " ".join(sorted(word for word in fingerprint.split() if len(word) > 2))
    event_id = _sha256(
        "|".join([source, source_id, ticker, _iso_utc(published_at or collected_at), title])
    )
    return {
        "event_id": event_id,
        "tickers": [ticker],
        "source": source,
        "source_id": source_id,
        "event_type": event_type,
        "form": form,
        "items": list(items),
        "title": title.strip()[:400],
        "summary": _strip_html(summary)[:1200],
        "url": url,
        "published_at": _iso_utc(published_at) if published_at else None,
        "collected_at": _iso_utc(collected_at),
        "category": category,
        "topics": topics,
        "relevance": relevance,
        "classifier_version": CLASSIFIER_VERSION,
        "materiality": "HIGH" if relevance >= 0.75 else "MEDIUM" if relevance >= 0.55 else "LOW",
        "title_fingerprint": _sha256(f"{ticker}|{fingerprint}") if fingerprint else None,
        "raw_sha256": _sha256(json.dumps(payload, sort_keys=True, default=str)),
        "payload": dict(payload),
    }


def collect_sec_filings(
    ticker: str, cik: int, *, since: date, timeout: float = 30.0,
    collected_at: datetime | None = None, proxy: str | None = None,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """Every filing the company made since ``since``."""
    now = collected_at or datetime.now(UTC)
    url = f"https://data.sec.gov/submissions/CIK{cik:010d}.json"
    raw = _http_get(url, timeout=timeout, proxy=proxy)
    try:
        payload = json.loads(raw)
        recent = payload["filings"]["recent"]
    except (json.JSONDecodeError, KeyError, TypeError) as error:
        raise SourceError("sec submissions schema was not recognized") from error
    fields = ("form", "filingDate", "accessionNumber", "items", "primaryDocument",
              "acceptanceDateTime", "reportDate")
    counts = {name: len(recent.get(name, [])) for name in fields}
    if len(set(counts.values())) > 1:
        raise SourceError("sec submissions arrays were inconsistent")
    events = []
    for index in range(counts["form"]):
        filing_day = recent["filingDate"][index]
        try:
            filed = date.fromisoformat(filing_day)
        except (TypeError, ValueError):
            continue
        if filed < since:
            continue
        form = str(recent["form"][index])
        accession = str(recent["accessionNumber"][index])
        items = [item.strip() for item in str(recent["items"][index] or "").split(",") if item.strip()]
        document = str(recent["primaryDocument"][index] or "")
        accepted = str(recent["acceptanceDateTime"][index] or "")
        published = None
        if accepted:
            try:
                published = datetime.fromisoformat(accepted.replace("Z", "+00:00"))
            except ValueError:
                published = datetime.combine(filed, datetime.min.time(), tzinfo=UTC)
        else:
            published = datetime.combine(filed, datetime.min.time(), tzinfo=UTC)
        title = f"{COMPANIES[ticker]['name']} filed {form}"
        if items:
            title += f" (items {', '.join(items)})"
        document_url = (
            "https://www.sec.gov/Archives/edgar/data/"
            f"{cik}/{accession.replace('-', '')}/{document}" if document else
            f"https://www.sec.gov/cgi-bin/browse-edgar?action=getcompany&CIK={cik}"
        )
        events.append(_event(
            source="sec_submissions", source_id=accession, ticker=ticker,
            title=title, summary=f"{form} filed {filing_day}",
            url=document_url, published_at=published, event_type="FILING",
            form=form, items=items,
            payload={"form": form, "filing_date": filing_day, "acceptance": accepted,
                     "accession": accession, "primary_document": document,
                     "items": items, "report_date": str(recent["reportDate"][index] or "")},
            collected_at=now,
        ))
    status = {"source": "sec_submissions", "ticker": ticker, "ok": True,
              "url": url, "bytes": len(raw), "rows": counts["form"],
              "accepted": len(events)}
    return events, status


def collect_rss(
    source: str, url: str, *, since: date, tickers: Sequence[str] = TICKERS,
    timeout: float = 30.0, collected_at: datetime | None = None,
    require_ticker_match: bool = True, proxy: str | None = None,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """Fetch one RSS feed and keep only items that mention a watched ticker."""
    now = collected_at or datetime.now(UTC)
    raw = _http_get(url, timeout=timeout, proxy=proxy)
    items = _rss_items(raw)
    events: list[dict[str, Any]] = []
    for item in items:
        published = _parse_published(item["published"])
        if published is not None and published.date() < since:
            continue
        text = f"{item['title']} {_strip_html(item['description'])}"
        matched = [ticker for ticker in tickers if ticker in _match_tickers(text)]
        if require_ticker_match and not matched:
            continue
        for ticker in matched or [tickers[0]]:
            events.append(_event(
                source=source, source_id=item["guid"] or item["link"] or item["title"],
                ticker=ticker, title=item["title"], summary=item["description"],
                url=item["link"], published_at=published,
                event_type="NEWS" if source != "prnewswire_rss" else "PRESS_RELEASE",
                form=None, items=(),
                payload={"title": item["title"], "link": item["link"],
                         "guid": item["guid"], "published": item["published"]},
                collected_at=now,
            ))
    status = {"source": source, "ticker": None, "ok": True, "url": url,
              "bytes": len(raw), "rows": len(items), "accepted": len(events)}
    return events, status


def collect_google_news(
    ticker: str, *, since: date, timeout: float = 30.0,
    collected_at: datetime | None = None, proxy: str | None = None,
    limit: int = 60,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """Per-company Google News RSS search, routed through the proxy."""
    now = collected_at or datetime.now(UTC)
    query = urllib.parse.quote_plus(f'"{COMPANIES[ticker]["name"]}"')
    url = (
        "https://news.google.com/rss/search?q="
        f"{query}&hl=en-US&gl=US&ceid=US:en"
    )
    raw = _http_get(url, timeout=timeout, proxy=proxy)
    items = _rss_items(raw)[:limit]
    events: list[dict[str, Any]] = []
    for item in items:
        published = _parse_published(item["published"])
        if published is not None and published.date() < since:
            continue
        title = item["title"]
        if ticker not in _match_tickers(title):
            continue
        events.append(_event(
            source="google_news_rss",
            source_id=item["guid"] or item["link"] or item["title"],
            ticker=ticker, title=title, summary=item["description"],
            url=item["link"], published_at=published, event_type="NEWS",
            form=None, items=(),
            payload={"title": title, "link": item["link"], "guid": item["guid"],
                     "published": item["published"]},
            collected_at=now,
        ))
    status = {"source": "google_news_rss", "ticker": ticker, "ok": True, "url": url,
              "bytes": len(raw), "rows": len(items), "accepted": len(events)}
    return events, status


def default_fetchers() -> dict[str, Callable[..., tuple[list[dict[str, Any]], dict[str, Any]]]]:
    return {
        "sec_submissions": collect_sec_filings,
        "yahoo_rss": lambda ticker, **kwargs: collect_rss(
            "yahoo_rss",
            "https://feeds.finance.yahoo.com/rss/2.0/headline?s="
            f"{COMPANIES[ticker].get('yahoo_symbol', ticker)}&region=US&lang=en-US",
            **kwargs,
        ),
        "google_news_rss": lambda ticker, **kwargs: collect_google_news(
            ticker, since=kwargs["since"], timeout=kwargs["timeout"],
            collected_at=kwargs["collected_at"], proxy=kwargs.get("proxy"),
        ),
        "coindesk_rss": lambda ticker, **kwargs: collect_rss(
            "coindesk_rss",
            "https://www.coindesk.com/arc/outboundfeeds/rss/",
            **kwargs,
        ),
        "prnewswire_rss": lambda ticker, **kwargs: collect_rss(
            "prnewswire_rss",
            "https://www.prnewswire.com/rss/news-releases-list.rss",
            **kwargs,
        ),
        "seekingalpha_rss": lambda ticker, **kwargs: collect_rss(
            "seekingalpha_rss",
            "https://seekingalpha.com/market_currents.xml",
            **kwargs,
        ),
    }

# Ticker-specific sources need the ticker; the rest are global feeds fetched once.
TICKER_SOURCES = ("sec_submissions", "yahoo_rss", "google_news_rss")
GLOBAL_SOURCES = ("coindesk_rss", "prnewswire_rss", "seekingalpha_rss")


class EventStore:
    """Append-only JSONL event store with raw payloads and a dedupe index."""

    def __init__(self, root: Path) -> None:
        self.root = Path(root)
        self.events_dir = self.root / "events"
        self.raw_dir = self.root / "raw"
        self.state_dir = self.root / "state"
        self.digest_dir = self.root / "digest"
        for directory in (self.events_dir, self.raw_dir, self.state_dir, self.digest_dir):
            directory.mkdir(parents=True, exist_ok=True)
        self.index_path = self.state_dir / "seen.json"

    def _load_index(self) -> dict[str, Any]:
        if not self.index_path.exists():
            return {"event_ids": [], "title_fingerprints": {}}
        try:
            return json.loads(self.index_path.read_text(encoding="utf-8"))
        except json.JSONDecodeError as error:
            raise ValueError("dedupe index is corrupt; refusing to append") from error

    def append(self, events: Sequence[Mapping[str, Any]], *, keep_days: int = 60) -> dict[str, int]:
        index = self._load_index()
        seen = set(index.get("event_ids", []))
        fingerprints: dict[str, str] = dict(index.get("title_fingerprints", {}))
        cutoff = (datetime.now(UTC) - timedelta(days=keep_days)).date().isoformat()
        fingerprints = {key: value for key, value in fingerprints.items() if value >= cutoff}
        written = duplicates = 0
        by_month: dict[str, list[dict[str, Any]]] = {}
        for event in events:
            event_id = event["event_id"]
            fingerprint = event.get("title_fingerprint")
            if event_id in seen or (fingerprint and fingerprint in fingerprints):
                duplicates += 1
                continue
            seen.add(event_id)
            if fingerprint:
                fingerprints[fingerprint] = (event.get("published_at") or "")[:10]
            by_month.setdefault(str(event["published_at"] or event["collected_at"])[:7], []).append(dict(event))
            written += 1
        for month, rows in by_month.items():
            path = self.events_dir / f"events-{month}.jsonl"
            with path.open("a", encoding="utf-8") as handle:
                for event in rows:
                    handle.write(json.dumps(event, sort_keys=True) + "\n")
        raw_written = 0
        for event in events:
            digest = event["raw_sha256"]
            target = self.raw_dir / digest[:2] / f"{digest}.json"
            if target.exists():
                continue
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(json.dumps({
                "source": event["source"], "source_id": event["source_id"],
                "tickers": event["tickers"], "payload": event["payload"],
            }, indent=1, sort_keys=True), encoding="utf-8")
            raw_written += 1
        self.index_path.write_text(json.dumps({
            "event_ids": sorted(seen), "title_fingerprints": fingerprints,
        }, indent=1), encoding="utf-8")
        return {"written": written, "duplicates": duplicates, "raw_written": raw_written}


def unique_events(events: Iterable[Mapping[str, Any]]) -> list[dict[str, Any]]:
    """Collapse duplicate ids and duplicate titles before building a digest."""
    seen_ids: set[str] = set()
    seen_titles: set[str] = set()
    unique: list[dict[str, Any]] = []
    for event in events:
        event_id = str(event.get("event_id"))
        fingerprint = event.get("title_fingerprint")
        if event_id in seen_ids:
            continue
        if fingerprint and fingerprint in seen_titles:
            continue
        seen_ids.add(event_id)
        if fingerprint:
            seen_titles.add(str(fingerprint))
        unique.append(dict(event))
    return unique


def build_digest(
    events: Iterable[Mapping[str, Any]], *, tickers: Sequence[str] = TICKERS,
    min_relevance: float = 0.5, per_ticker: int = 12,
) -> dict[str, Any]:
    grouped: dict[str, list[dict[str, Any]]] = {ticker: [] for ticker in tickers}
    for event in events:
        if float(event.get("relevance", 0)) < min_relevance:
            continue
        for ticker in event.get("tickers", []):
            if ticker in grouped:
                grouped[ticker].append(dict(event))
    for ticker, rows in grouped.items():
        rows.sort(key=lambda item: (item.get("published_at") or "", item["relevance"]), reverse=True)
        grouped[ticker] = rows[:per_ticker]
    return {
        "generated_at": _iso_utc(datetime.now(UTC)),
        "classifier_version": CLASSIFIER_VERSION,
        "tickers": list(tickers),
        "min_relevance": min_relevance,
        "counts": {ticker: len(rows) for ticker, rows in grouped.items()},
        "events": grouped,
        "research_only": True,
        "order_permission": False,
    }


def render_digest_markdown(digest: Mapping[str, Any]) -> str:
    lines = [
        "# Iron Horizon — event digest",
        "",
        f"- generated: {digest['generated_at']}",
        f"- min relevance: {digest['min_relevance']}",
        f"- classifier: {digest.get('classifier_version')}",
        "- status: research only; no order permission",
        "- note: the event store is append-only; this digest re-classifies the "
        "current collection window, so it may be newer than the stored rows",
        "",
    ]
    for ticker in digest["tickers"]:
        rows = digest["events"].get(ticker, [])
        lines.append(f"## {ticker} — {COMPANIES[ticker]['name']} ({len(rows)} events)")
        lines.append("")
        if not rows:
            lines.append("_No event above the relevance threshold._")
            lines.append("")
            continue
        lines.append("| published | source | type | category | topics | rel | title |")
        lines.append("|---|---|---|---|---|---|---|")
        for event in rows:
            title = (event["title"] or "").replace("|", "/")[:110]
            topics = ", ".join(event.get("topics", [])) or "—"
            lines.append(
                f"| {(event.get('published_at') or '')[:10]} | {event['source']} | "
                f"{event['event_type']} | {event['category']} | {topics} | "
                f"{event['relevance']:.2f} | [{title}]({event['url']}) |"
            )
        lines.append("")
    return "\n".join(lines)


def run_collection(
    *,
    root: Path, tickers: Sequence[str] = TICKERS, since_days: int = 7,
    min_relevance: float = 0.5, per_ticker: int = 12, timeout: float = 30.0,
    dry_run: bool = False, proxy: str | None = None,
    fetchers: Mapping[str, Callable[..., tuple[list[dict[str, Any]], dict[str, Any]]]] | None = None,
    collected_at: datetime | None = None,
) -> dict[str, Any]:
    unknown = [ticker for ticker in tickers if ticker not in COMPANIES]
    if unknown:
        raise ValueError(f"unknown tickers: {', '.join(unknown)}")
    if since_days < 1 or since_days > 90:
        raise ValueError("since_days must sit in [1, 90]")
    now = collected_at or datetime.now(UTC)
    since = (now - timedelta(days=since_days)).date()
    table = fetchers or default_fetchers()
    ciks = (
        resolve_ciks(timeout=timeout, proxy=proxy) if fetchers is None
        else {
            ticker: int(meta["cik"]) for ticker, meta in COMPANIES.items()
            if meta.get("cik") is not None
        }
    )
    collected: list[dict[str, Any]] = []
    statuses: list[dict[str, Any]] = []
    for ticker in tickers:
        for name in TICKER_SOURCES:
            if name == "sec_submissions" and ticker not in ciks:
                continue
            fetcher = table[name]
            try:
                if name == "sec_submissions":
                    events, status = fetcher(
                        ticker, ciks[ticker], since=since, timeout=timeout,
                        collected_at=now, proxy=proxy,
                    )
                else:
                    events, status = fetcher(
                        ticker, since=since, tickers=(ticker,), timeout=timeout,
                        collected_at=now, proxy=proxy,
                    )
            except SourceError as error:
                statuses.append({"source": name, "ticker": ticker, "ok": False,
                                 "error": str(error)})
                continue
            status = dict(status)
            status["ticker"] = ticker
            collected.extend(events)
            statuses.append(status)
            time.sleep(0.2)
    for name in GLOBAL_SOURCES:
        fetcher = table[name]
        try:
            events, status = fetcher(
                None, since=since, tickers=tuple(tickers), timeout=timeout,
                collected_at=now, proxy=proxy,
            )
        except SourceError as error:
            statuses.append({"source": name, "ticker": None, "ok": False,
                             "error": str(error)})
            continue
        status = dict(status)
        collected.extend(events)
        statuses.append(status)
        time.sleep(0.2)
    store = EventStore(root)
    if dry_run:
        summary = {"written": 0, "duplicates": 0, "raw_written": 0}
    else:
        summary = store.append(collected)
    digest = build_digest(
        unique_events(collected), tickers=tickers, min_relevance=min_relevance,
        per_ticker=per_ticker,
    )
    if not dry_run:
        stamp = (digest["generated_at"] or "")[:10].replace("-", "")
        (store.digest_dir / f"digest-{stamp}.json").write_text(
            json.dumps(digest, indent=1, sort_keys=True), encoding="utf-8",
        )
        (store.digest_dir / f"digest-{stamp}.md").write_text(
            render_digest_markdown(digest), encoding="utf-8",
        )
    failed = [status for status in statuses if not status.get("ok")]
    report = {
        "generated_at": _iso_utc(now),
        "classifier_version": CLASSIFIER_VERSION,
        "tickers": list(tickers),
        "since": since.isoformat(),
        "since_days": since_days,
        "collected": len(collected),
        "store": summary,
        "sources": statuses,
        "failed_sources": len(failed),
        "digest_counts": digest["counts"],
        "proxy": proxy,
        "research_only": True,
        "order_permission": False,
    }
    if not dry_run:
        (store.state_dir / f"run-{_iso_utc(now).replace(':', '')}.json").write_text(
            json.dumps(report, indent=1, sort_keys=True), encoding="utf-8",
        )
    return report


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path("data/iron-horizon"))
    parser.add_argument("--tickers", default=",".join(TICKERS))
    parser.add_argument("--since-days", type=int, default=7)
    parser.add_argument("--min-relevance", type=float, default=0.5)
    parser.add_argument("--per-ticker", type=int, default=12)
    parser.add_argument("--timeout", type=float, default=30.0)
    parser.add_argument(
        "--proxy", default=os.environ.get("IRON_HORIZON_PROXY") or None,
        help="HTTP/HTTPS proxy, e.g. http://127.0.0.1:7890 (mihomo)",
    )
    parser.add_argument("--dry-run", action="store_true")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    tickers = [item.strip().upper() for item in args.tickers.split(",") if item.strip()]
    try:
        report = run_collection(
            root=args.root, tickers=tickers, since_days=args.since_days,
            min_relevance=args.min_relevance, per_ticker=args.per_ticker,
            timeout=args.timeout, dry_run=args.dry_run, proxy=args.proxy,
        )
    except (ValueError, SourceError) as error:
        print(f"event collection failed: {error}", file=sys.stderr)
        return 2
    print(
        f"collected={report['collected']} written={report['store']['written']} "
        f"duplicates={report['store']['duplicates']} "
        f"failed_sources={report['failed_sources']}"
    )
    for ticker, count in report["digest_counts"].items():
        print(f"  {ticker}: {count} events above threshold")
    if report["failed_sources"] and report["collected"] == 0:
        print("all sources failed; no event store was written", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
