import sys, json, httpx
from datetime import UTC, datetime, timedelta
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend'); sys.path.insert(0,'/home/ubuntu/iron-horizon/scripts')
from v3_backtest_30d import fetch_klines
from emergenzix_api.v4_signal import simple_4h_setup
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
from emergenzix_api.model_guard import ask_guarded
from emergenzix_api.model_brake import evaluate_entry_model_brake
start=datetime(2026,12,2,12,tzinfo=UTC); end=start+timedelta(hours=24)
start_ms=int(start.timestamp()*1000); end_ms=int(end.timestamp()*1000); warm=int((start-timedelta(days=90)).timestamp()*1000)
def conv(raw): return [{'t':int(x[0]),'open':float(x[1]),'high':float(x[2]),'low':float(x[3]),'close':float(x[4])} for x in raw]
with httpx.Client(proxy='http://127.0.0.1:7890', timeout=30.0) as c:
    rows4=conv(fetch_klines(c,'BTCUSDT','4h',warm,end_ms)); rows15=conv(fetch_klines(c,'BTCUSDT','15m',int((start-timedelta(days=3)).timestamp()*1000),end_ms))
c15={r['t']:r['close'] for r in rows15}
for i,r in enumerate(rows4):
    if not (start_ms<=r['t']<end_ms): continue
    close=r['t']+4*3600*1000
    closes=[c15.get(close-k*900000) for k in (4,3,2,1)]; closes=[x for x in closes if x is not None]
    out=simple_4h_setup(rows4[:i+1], closes)
    if out['setup'] in ('SHORT_ENTRY_SETUP','LONG_ENTRY_SETUP'):
        state={'time':datetime.fromtimestamp(r['t']/1000,tz=UTC).isoformat(),'price':r['close'],'4h_trend':out['regime']['trend'],'permission':out['permission'],'setup':out['setup'],'stop_distance':out['stop_distance'],'account_equity':1426.56,'risk_governor':'HALF_RISK 4%','rules':'entry model risk brake active; model advisory only'}
        g=ask_guarded(state,call_brain=call_brain,kind='4h',setup=True,has_position=False,calls_today=0,symbol_calls_today=0,position_side=None,price=r['close'],stop=None,risk_allows_add=False,url='http://127.0.0.1:18100',timeout=30,extract_json=_extract_json)
        val=g.get('validation') or {}
        brake=evaluate_entry_model_brake(val.get('effective_action'),(val.get('clean') or {}).get('confidence'))
        print(json.dumps({'signal':state,'model':val,'entry_brake':brake,'next_open':rows4[i+1]['open'],'next_time':datetime.fromtimestamp(rows4[i+1]['t']/1000,tz=UTC).isoformat()},ensure_ascii=False))
        break