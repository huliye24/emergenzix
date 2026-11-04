import pytest

from emergenzix_api.eami_contract_universe import rank_usdt_perpetuals


def test_ranks_only_safe_trading_usdt_perpetuals():
    info = {
        "symbols": [
            {"symbol": "BTCUSDT", "contractType": "PERPETUAL", "status": "TRADING", "quoteAsset": "USDT", "marginAsset": "USDT", "onboardDate": 1},
            {"symbol": "ETHUSDT", "contractType": "PERPETUAL", "status": "TRADING", "quoteAsset": "USDT", "marginAsset": "USDT", "onboardDate": 2},
            {"symbol": "牛USDT", "contractType": "PERPETUAL", "status": "TRADING", "quoteAsset": "USDT", "marginAsset": "USDT", "onboardDate": 3},
            {"symbol": "OLDUSDT", "contractType": "PERPETUAL", "status": "SETTLING", "quoteAsset": "USDT", "marginAsset": "USDT", "onboardDate": 4},
            {"symbol": "BTCUSDC", "contractType": "PERPETUAL", "status": "TRADING", "quoteAsset": "USDC", "marginAsset": "USDC", "onboardDate": 5},
        ]
    }
    tickers = [
        {"symbol": "ETHUSDT", "quoteVolume": "200", "count": 20},
        {"symbol": "BTCUSDT", "quoteVolume": "300", "count": 10},
        {"symbol": "牛USDT", "quoteVolume": "999", "count": 99},
    ]
    result = rank_usdt_perpetuals(info, tickers, limit=2)
    assert [item["symbol"] for item in result["contracts"]] == [
        "BTCUSDT", "ETHUSDT"
    ]
    assert result["eligible_contracts"] == 2
    assert result["total_quote_volume_24h"] == 500.0
    assert result["contracts"][0]["onboard_date_ms"] == 1


def test_rejects_invalid_or_unavailable_limit():
    with pytest.raises(ValueError, match="between 1 and 100"):
        rank_usdt_perpetuals({}, [], limit=101)
    with pytest.raises(ValueError, match="only 0"):
        rank_usdt_perpetuals({"symbols": []}, [], limit=1)
