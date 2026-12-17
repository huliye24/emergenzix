import sys, json, httpx, math
from datetime import UTC, datetime, timedelta
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend'); sys.path.insert(0,'/home/ubuntu/iron-horizon/scripts')
from v3_backtest_30d import fetch_klines, get, build_signals
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
start=datetime(2026,12,1,12,tzinfo=UTC); end=start+timedelta(hours=24)
start_ms=int(start.timestamp()*1000); end_ms=int(end.timestamp()*1000); warm=int((start-timedelta(days=90)).timestamp()*1000)
anchors=json.load(open('/home/ubuntu/iron-horizon/data/research/dvl-value-anchors.json'))
with httpx.Client(proxy='http://127.0.0.1:7890', timeout=30.0) as c:
    raw4=fetch_klines(c,'BTCUSDT','4h',warm,end_ms); raw15=fetch_klines(c,'BTCUSDT','15m',int((start-timedelta(hours=4)).timestamp()*1000),end_ms)
    hist={}
    for key,path in (('oi','/futures/data/openInterestHist'),('top_pos','/futures/data/topLongShortPositionRatio'),('top_acct','/futures/data/topLongShortAccountRatio'),('global','/futures/data/globalLongShortAccountRatio')):
        hist[key]=get(c,path,{'symbol':'BTCUSDT','period':'4h','limit':500})
    rawf=get(c,'/fapi/v1/fundingRate',{'symbol':'BTCUSDT','startTime':int((start-timedelta(days=2)).timestamp()*1000),'endTime':end_ms,'limit':1000}); funding=sorted([(int(x['fundingTime']),float(x['fundingRate'])) for x in rawf])
    signals,rows=build_signals('BTCUSDT',raw4,raw15,hist,funding,anchors.get('BTCUSDT'),start_ms,end_ms)
sig=next((s for s in signals if s.get('short_grade') in ('A','B')),None)
if not sig:
    print('NO_SHORT_SIGNAL'); sys.exit()
r=rows[sig['i']]; web=sig.get('web') or {}; v2=sig.get('v2') or {}
state={'time':datetime.fromtimestamp(sig['t']/1000,tz=UTC).isoformat(),'price':r['close'],'4h_trend':sig.get('trend'),'wave':sig.get('wave'),'E':sig.get('e_state'),'v_state':v2.get('v_state'),'v2_low':sig.get('v2_low'),'v2_mid':v2.get('mid'),'v2_high':sig.get('v2_high'),'web_state':web.get('web_state'),'nearest_resistance':web.get('nearest_resistance'),'short_grade':sig.get('short_grade'),'confirm':sig.get('confirm'),'account_equity':941.11,'rules':'4h V3 short B; normal risk 8%; stop min 3.5%; max 10x; model advisory only'}
system='你是Emergenzix交易助理，做4h模拟盘。只能建议HOLD、ENTER_SHORT、HIGH_RISK；不能决定数量/止损/杠杆。输出JSON:{"action":"HOLD|ENTER_SHORT|HIGH_RISK","confidence":0-1,"risk_flag":"normal|warning|high","reason":"中文"}'
try:
    res=call_brain('http://127.0.0.1:18100','qwen2.5-7b-instruct',system,json.dumps(state,ensure_ascii=False),timeout=60,max_tokens=180,temperature=0.1)
    raw=res.get('content') or ''; dec=_extract_json(raw) or {'_invalid':True,'action':'HOLD','reason':'invalid'}
except Exception as e:
    dec={'_invalid':True,'action':'HOLD','reason':repr(e)}; raw=''
entry_raw=rows[sig['i']+1]['open']; entry=entry_raw; resv=web.get('nearest_resistance'); stop=max((float(resv)*1.01 if resv else 0), entry*1.035)
d=stop-entry; risk=941.11*0.08; qty=round(math.floor(risk/d/0.001+1e-9)*0.001,3); notional=qty*entry
actual_risk=qty*d
# mark at day end 4h close within END
bars=[x for x in rows if start_ms<=x['t']<end_ms]; last=bars[-1]['close']
unrl=(entry-last)*qty
out={'signal_time':state['time'],'signal_close':r['close'],'short_grade':sig.get('short_grade'),'web_state':web.get('web_state'),'nearest_resistance':resv,'model':dec,'entry_time':datetime.fromtimestamp(rows[sig['i']+1]['t']/1000,tz=UTC).isoformat(),'entry':entry,'stop':round(stop,2),'stop_pct':round(d/entry*100,3),'qty':qty,'notional_usdt':round(notional,2),'margin_10x':round(notional/10,2),'risk_budget_8pct':round(risk,2),'actual_risk_at_stop':round(actual_risk,2),'actual_risk_pct':round(actual_risk/1000*100,2),'day_end_close':last,'unrealized':round(unrl,2),'equity_after_open_mark':round(941.11+unrl,2),'status':'OPEN'}
open('/home/ubuntu/iron-horizon/data/research/day15-4h-trade.json','w').write(json.dumps(out,ensure_ascii=False,indent=1))
print('MODEL',json.dumps(dec,ensure_ascii=False))
print('TRADE',json.dumps({k:out[k] for k in ('signal_time','entry_time','entry','stop','stop_pct','qty','notional_usdt','margin_10x','risk_budget_8pct','actual_risk_at_stop','day_end_close','unrealized','equity_after_open_mark','status')},ensure_ascii=False))
