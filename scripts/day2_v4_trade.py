import sys, json, httpx, math
from datetime import UTC, datetime, timedelta
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend'); sys.path.insert(0,'/home/ubuntu/iron-horizon/scripts')
from v3_backtest_30d import fetch_klines
from emergenzix_api.v4_signal import simple_4h_setup
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
from emergenzix_api.model_guard import ask_guarded
start=datetime(2026,11,18,12,tzinfo=UTC); end=start+timedelta(hours=24)
start_ms=int(start.timestamp()*1000); end_ms=int(end.timestamp()*1000); warm=int((start-timedelta(days=90)).timestamp()*1000)
def conv(raw): return [{'t':int(x[0]),'open':float(x[1]),'high':float(x[2]),'low':float(x[3]),'close':float(x[4])} for x in raw]
with httpx.Client(proxy='http://127.0.0.1:7890', timeout=30.0) as c:
    rows4=conv(fetch_klines(c,'BTCUSDT','4h',warm,end_ms)); rows15=conv(fetch_klines(c,'BTCUSDT','15m',int((start-timedelta(days=3)).timestamp()*1000),end_ms))
c15={r['t']:r['close'] for r in rows15}
sig=None
for i,r in enumerate(rows4):
    if not (start_ms<=r['t']<end_ms): continue
    close=r['t']+4*3600*1000
    closes=[c15.get(close-k*900000) for k in (4,3,2,1)]; closes=[x for x in closes if x is not None]
    out=simple_4h_setup(rows4[:i+1], closes)
    if out['setup'] in ('SHORT_ENTRY_SETUP','LONG_ENTRY_SETUP'):
        sig=(i,r,out); break
if not sig: print('NO_SIGNAL'); sys.exit()
i,r,setup=sig
state={'time':datetime.fromtimestamp(r['t']/1000,tz=UTC).isoformat(),'price':r['close'],'4h_trend':setup['regime']['trend'],'permission':setup['permission'],'setup':setup['setup'],'stop_distance':setup['stop_distance'],'account_equity':1495.42,'rules':'v4 simple 4h; over 1.5 ATR stop; 8% risk; model advisory only'}
g=ask_guarded(state,call_brain=call_brain,kind='4h',setup=True,has_position=False,calls_today=0,symbol_calls_today=0,position_side=None,price=r['close'],stop=None,risk_allows_add=False,url='http://127.0.0.1:18100',timeout=30,extract_json=_extract_json)
entry_raw=rows4[i+1]['open']; entry=entry_raw; stop=round(entry+setup['stop_distance'],2); d=stop-entry; risk=1495.42*0.08; qty=round(math.floor(risk/d/0.001+1e-9)*0.001,3); notional=qty*entry; actual=qty*d
daybars=[x for x in rows4 if start_ms<=x['t']<end_ms]; last=daybars[-1]['close']; unrl=(entry-last)*qty
out={'signal_time':state['time'],'setup':setup,'model_guarded':g,'entry_time':datetime.fromtimestamp(rows4[i+1]['t']/1000,tz=UTC).isoformat(),'entry':entry,'stop':stop,'stop_pct':round(d/entry*100,3),'qty':qty,'notional_usdt':round(notional,2),'margin_10x':round(notional/10,2),'risk_budget_8pct':round(risk,2),'actual_risk_at_stop':round(actual,2),'day_end_close':last,'unrealized':round(unrl,2),'equity_after_open_mark':round(1495.42+unrl,2),'status':'OPEN'}
open('/home/ubuntu/iron-horizon/data/research/day2-v4-trade.json','w').write(json.dumps(out,ensure_ascii=False,indent=1))
print('MODEL',json.dumps(g.get('validation') or g,ensure_ascii=False))
print('TRADE',json.dumps({k:out[k] for k in ('signal_time','entry_time','entry','stop','stop_pct','qty','notional_usdt','margin_10x','risk_budget_8pct','actual_risk_at_stop','day_end_close','unrealized','equity_after_open_mark','status')},ensure_ascii=False))
