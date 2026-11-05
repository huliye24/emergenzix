"""Run one five-stage experiment for the BTC/ETH residual-z-score pair."""

from __future__ import annotations

import argparse
from datetime import datetime, timedelta, timezone
import hashlib
import json
import math
from pathlib import Path
import random
from statistics import fmean, median
from types import SimpleNamespace
from typing import Any

import pyarrow.parquet as pq

from emergenzix_api.cointegration_pairs import run_cointegration_pair
from emergenzix_api.overfitting_tribunal import judge_candidate_matrix
from emergenzix_api.stationary_bootstrap import stationary_bootstrap_indices


PROFILES = ("MEAN_REVERTING", "WEAK_REVERSION", "RANDOM_WALK", "STRUCTURAL_BREAK",
            "VOLATILITY_SHOCK", "TREND_DIVERGENCE", "FAST_REVERSAL", "COMMON_CRASH", "DISORDER")
WINDOWS = (540, 1080, 1620, 2160)


def _sha(payload: bytes) -> str: return hashlib.sha256(payload).hexdigest()
def _canonical(value: Any) -> str: return _sha(json.dumps(value, sort_keys=True, separators=(",", ":")).encode())


def _load(asset: Path, manifest_path: Path):
    manifest=json.loads(manifest_path.read_text(encoding="utf-8"))
    if _sha(asset.read_bytes()) != manifest.get("asset_sha256"): raise ValueError("universe checksum mismatch")
    grouped={}
    for row in pq.read_table(asset).to_pylist():
        grouped.setdefault(row["symbol"],[]).append(SimpleNamespace(**{
            key:row[key] for key in ("timestamp","open","high","low","close","volume")}))
    return grouped,manifest


def _synthetic(seed:int,profile:str,count:int=3000):
    rng=random.Random(seed); start=datetime(2045,1,1,tzinfo=timezone.utc)
    x=100.0; spread=0.0; left=[]; right=[]
    phi={"MEAN_REVERTING":.92,"WEAK_REVERSION":.99,"RANDOM_WALK":1.0,
         "STRUCTURAL_BREAK":.94,"VOLATILITY_SHOCK":.94,"TREND_DIVERGENCE":1.0,
         "FAST_REVERSAL":.55,"COMMON_CRASH":.92,"DISORDER":rng.uniform(.7,1.02)}[profile]
    for index in range(count):
        common=rng.gauss(.0001,.009)
        if profile=="COMMON_CRASH" and 1500<=index<1580: common-=.025
        shock=rng.gauss(0,.018 if profile=="VOLATILITY_SHOCK" and index>2000 else .008)
        spread=phi*spread+shock
        if profile=="STRUCTURAL_BREAK" and index==2200: spread+=.8
        if profile=="TREND_DIVERGENCE" and index>1800: spread+=.0015
        if profile=="DISORDER" and index%240==0: phi=rng.uniform(.65,.995)
        spread=max(-6.0,min(6.0,spread))
        x_open=x; x*=math.exp(common); y_open=100*math.exp(math.log(x_open/100)+max(-6.0,min(6.0,spread-shock)))
        y=100*math.exp(math.log(x/100)+spread)
        timestamp=start+timedelta(hours=4*index)
        left.append(SimpleNamespace(timestamp=timestamp,open=x_open,close=x,high=max(x_open,x)*1.002,low=min(x_open,x)*.998,volume=1000))
        right.append(SimpleNamespace(timestamp=timestamp,open=y_open,close=y,high=max(y_open,y)*1.002,low=min(y_open,y)*.998,volume=1000))
    return left,right


def _run(left,right,**overrides):
    settings={"regression_bars":2160,"entry_z":2.0,"exit_z":.5,"fee_bps":10,"slippage_bps":5,**overrides}
    return run_cointegration_pair(left,right,left_symbol="BTCUSDT",right_symbol="ETHUSDT",
        initial_cash=10000,evaluation_start_index=2161,**settings)


def _aggregate(rows):
    returns=sorted(row["total_return_pct"] for row in rows); dds=sorted(row["max_drawdown_pct"] for row in rows)
    def p(v,q):
        z=(len(v)-1)*q;a=int(z);b=min(a+1,len(v)-1);w=z-a;return v[a]*(1-w)+v[b]*w
    return {"runs":len(rows),"profitable_rate_pct":round(100*sum(x>0 for x in returns)/len(rows),6),
        "mean_return_pct":round(fmean(returns),6),"median_return_pct":round(median(returns),6),
        "p05_return_pct":round(p(returns,.05),6),"worst_return_pct":round(min(returns),6),
        "median_max_drawdown_pct":round(median(dds),6),"p95_max_drawdown_pct":round(p(dds,.95),6)}


def _path(source,indices):
    result={symbol:[] for symbol in ("BTCUSDT","ETHUSDT")}; previous={symbol:100. for symbol in result}
    start=datetime(2055,1,1,tzinfo=timezone.utc)
    for target,origin in enumerate(indices):
        for symbol in result:
            row=source[symbol][origin]; opening=previous[symbol]; closing=opening*row.close/row.open
            result[symbol].append(SimpleNamespace(timestamp=start+timedelta(hours=4*target),open=opening,
                close=closing,high=opening*row.high/row.open,low=opening*row.low/row.open,volume=row.volume))
            previous[symbol]=closing
    return result


def main():
    parser=argparse.ArgumentParser();parser.add_argument("--stage",choices=("six-state","random-stress","path-distribution","tribunal","execution"),required=True)
    parser.add_argument("--input",type=Path,required=True);parser.add_argument("--manifest",type=Path,required=True);parser.add_argument("--output",type=Path,required=True)
    args=parser.parse_args();output=args.output.resolve();output.mkdir(parents=True,exist_ok=False)
    universe,source_manifest=_load(args.input,args.manifest); left,right=universe["BTCUSDT"],universe["ETHUSDT"]
    if args.stage=="six-state":
        selected=("MEAN_REVERTING","RANDOM_WALK","STRUCTURAL_BREAK","VOLATILITY_SHOCK","TREND_DIVERGENCE","FAST_REVERSAL")
        rows=[]
        for i,profile in enumerate(selected):
            a,b=_synthetic(20261109000+i,profile);r=_run(a,b);rows.append({"profile":profile,"total_return_pct":r["total_return_pct"],"max_drawdown_pct":r["max_drawdown_pct"]})
        payload={"summary":{"overall":_aggregate(rows),"profiles":rows}}
    elif args.stage=="random-stress":
        rows=[]
        for pi,profile in enumerate(PROFILES):
            for si in range(128):
                a,b=_synthetic(20261110000+pi*1000+si,profile);r=_run(a,b)
                rows.append({"profile":profile,"total_return_pct":r["total_return_pct"],"max_drawdown_pct":r["max_drawdown_pct"]})
        payload={"summary":{"overall":_aggregate(rows),"danger":{p:_aggregate([r for r in rows if r["profile"]==p]) for p in ("RANDOM_WALK","STRUCTURAL_BREAK","TREND_DIVERGENCE","DISORDER")}}}
    elif args.stage=="path-distribution":
        rows=[];length=len(left)
        for i in range(256):
            sample=stationary_bootstrap_indices(source_length=length,output_length=3000,mean_block_length=42,seed=20261111000+i,source_cutoff_index=length-1)
            u=_path(universe,sample.indices);r=_run(u["BTCUSDT"],u["ETHUSDT"])
            rows.append({"total_return_pct":r["total_return_pct"],"max_drawdown_pct":r["max_drawdown_pct"]})
        payload={"summary":_aggregate(rows)}
    elif args.stage=="tribunal":
        matrix={};ledger=[]
        for window in WINDOWS:
            r=run_cointegration_pair(left,right,left_symbol="BTCUSDT",right_symbol="ETHUSDT",regression_bars=window,
                entry_z=2,exit_z=.5,initial_cash=10000,fee_bps=10,slippage_bps=5,evaluation_start_index=2161,include_equity_curve=True)
            equity=[x["equity"] for x in r["equity_curve"]];name=f"window-{window}"
            matrix[name]=[math.log(b/a) for a,b in zip(equity,equity[1:])];ledger.append({"candidate":name,"total_return_pct":r["total_return_pct"],"max_drawdown_pct":r["max_drawdown_pct"]})
        judgement=judge_candidate_matrix(matrix,group_count=12,purge_observations=1,embargo_fraction=.01);judgement.pop("splits")
        payload={"summary":{"candidate_ledger":ledger},"judgement":judgement}
    else:
        cells=[]
        for fee,slippage in ((10,5),(20,10),(40,20),(80,40)):
            r=_run(left,right,fee_bps=fee,slippage_bps=slippage)
            cells.append({"fee_bps":fee,"slippage_bps":slippage,"total_return_pct":r["total_return_pct"],
                          "max_drawdown_pct":r["max_drawdown_pct"],"turnover":r["turnover"],"rebalance_count":r["rebalance_count"]})
        payload={"summary":{"cost_stress":cells,"limitation":"historical L2 depth and borrow costs are not modeled"}}
    payload["configuration"]={"experiment":f"COINTEGRATION_PAIR_{args.stage.upper().replace('-','_')}_V1","stage":args.stage,
        "pair":["BTCUSDT","ETHUSDT"],"source_asset_sha256":source_manifest["asset_sha256"],"point_in_time_pair_selection":False,
        "execution_mode":"RESEARCH_ONLY","automatic_strategy_promotion":False,"order_permission":False}
    payload["result_sha256"]=_canonical(payload);(output/"result.json").write_text(json.dumps(payload,indent=2),encoding="utf-8")
    print(json.dumps({"result_sha256":payload["result_sha256"],"summary":payload.get("summary")}))


if __name__=="__main__":main()
