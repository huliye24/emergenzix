import httpx, sys, bisect, time, json
from datetime import UTC, datetime, timedelta
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend'); sys.path.insert(0,'/home/ubuntu/iron-horizon/scripts')
from emergenzix_api.wave_filter import compute_series
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
BASE='https://fapi.binance.com'; PROXY='http://127.0.0.1:7890'
START=datetime(2026,11,30,12,tzinfo=UTC); END=START+timedelta(hours=24)
START_MS=int(START.timestamp()*1000); END_MS=int(END.timestamp()*1000); EQUITY=958.66; SLIP=0.0007; STEP=0.001
def fetch(c, interval, start, end):
    step={'15m':900000,'5m':300000}[interval]; out={}; cur=start
    while cur<end:
        r=c.get(BASE+'/fapi/v1/klines',params={'symbol':'BTCUSDT','interval':interval,'startTime':cur,'endTime':end,'limit':1500}); d=r.json()
        if not d: break
        for x in d: out[int(x[0])]=x
        cur=int(d[-1][0])+step; time.sleep(0.02)
    return [{'t':k,'open':float(out[k][1]),'high':float(out[k][2]),'low':float(out[k][3]),'close':float(out[k][4])} for k in sorted(out)]
def ema(vals,period):
    k=2/(period+1); e=vals[0]; out=[]
    for v in vals: e=v*k+e*(1-k); out.append(e)
    return out
def atr(rows,period=14):
    out=[]; trs=[]; prev=None
    for r in rows:
        tr=r['high']-r['low'] if prev is None else max(r['high']-r['low'],abs(r['high']-prev),abs(r['low']-prev))
        trs.append(tr); out.append(sum(trs[-period:])/min(len(trs),period)); prev=r['close']
    return out
def ask_model(state):
    system=("你是Emergenzix的24小时交易助理，现在做【15分钟模拟盘】。只能建议HOLD、ENTER_SHORT、ENTER_LONG、HIGH_RISK；"
            "不能决定数量/止损/杠杆。4h主趋势down，只允许15m做空。输出JSON:{\"action\":\"...\",\"confidence\":0-1,\"risk_flag\":\"normal|warning|high\",\"reason\":\"中文\"}")
    try:
        res=call_brain('http://127.0.0.1:18100','qwen2.5-7b-instruct',system,json.dumps(state,ensure_ascii=False),timeout=60,max_tokens=180,temperature=0.1)
        raw=res.get('content') or ''; p=_extract_json(raw)
        if isinstance(p,dict) and p.get('action') in ('HOLD','ENTER_SHORT','ENTER_LONG','HIGH_RISK'):
            return p,raw
    except Exception as e:
        pass
    return {'_invalid':True,'action':'HOLD','risk_flag':'unknown','confidence':0.0,'reason':'模型输出无效/调用失败'},''
with httpx.Client(proxy=PROXY,timeout=30.0) as c:
    raw15=fetch(c,'15m',int((START-timedelta(days=3)).timestamp()*1000),END_MS)
    raw5=fetch(c,'5m',int((START-timedelta(days=1)).timestamp()*1000),END_MS)
closes=[r['close'] for r in raw15]; ema200=ema(closes,200); atr15=atr(raw15); c5={r['t']:r['close'] for r in raw5}
def confirm(close):
    vals=[c5.get(close-k*300000) for k in (4,3,2,1)]
    if any(v is None for v in vals): return False
    diffs=[vals[i]-vals[i-1] for i in (1,2,3)]
    return all(d<0 for d in diffs)
# find the one short signal 18:00 on day14 (strict 4h down)
sig_i=None
for i,r in enumerate(raw15):
    if not (START_MS<=r['t']<END_MS): continue
    prior=closes[max(0,i-20):i]
    if r['close']<min(prior) and r['close']<ema200[i] and ema200[i]<ema200[max(0,i-20)] and confirm(r['t']+900000):
        sig_i=i; break
if sig_i is None:
    print('NO_SIGNAL'); sys.exit()
sig=raw15[sig_i]; entry_i=sig_i+1
entry_bar=raw15[entry_i]; entry_raw=entry_bar['open']; a=atr15[sig_i]; stop=entry_raw+1.5*a; r0=stop-entry_raw
qty=round(((EQUITY*0.02)/r0//STEP)*STEP,3)
print('SIGNAL',datetime.fromtimestamp(sig['t']/1000,tz=UTC).isoformat(),'entry_bar',datetime.fromtimestamp(entry_bar['t']/1000,tz=UTC).isoformat(),'entry_raw',entry_raw,'stop',round(stop,2),'atr',round(a,2),'qty',qty)
model_state={'time':datetime.fromtimestamp(sig['t']/1000,tz=UTC).isoformat(),'price':sig['close'],'4h_trend':'down','15m_signal':'Donchian20 breakdown + EMA200 bearish + 3x5m down','atr15m':round(a,2),'account_equity':EQUITY,'rule':'15m short only; 5 batches x 2% risk; total 10%'}
dec,raw=ask_model(model_state); print('MODEL',json.dumps(dec,ensure_ascii=False))
# simulation from entry bar through day14
entry_fill=entry_raw*(1-SLIP); cash=EQUITY+qty*entry_fill; avg=entry_fill; adds=0; low_water=entry_bar['low']; high_water=entry_bar['high']; realized=0.0; trade_events=[]
batch_qty=[{'qty':qty,'entry':entry_raw,'risk_pct':2.0,'stop':round(stop,2)}]
for j in range(entry_i, len(raw15)):
    r=raw15[j]
    if r['t']>=END_MS: break
    stop=max(stop,0) # placeholder
    hit=r['high']>=stop
    if hit:
        px=max(r['open'],stop)*(1+SLIP); cash-=qty*px; realized+=qty*(avg-px)
        trade_events.append({'event':'stop','time':datetime.fromtimestamp(r['t']/1000,tz=UTC).isoformat(),'px':px,'qty':qty,'realized':round(realized,2)})
        qty=0.0; avg=0.0; break
    # trailing stop
    low_water=min(low_water,r['low']); cand=low_water+2.5*atr15[j]
    if cand<stop and cand>r['close']: stop=cand
    # pyramid adds at -1R,-2R,-3R,-4R from initial raw entry; execute next open
    if adds<4 and r['close']<=entry_raw-(adds+1)*r0:
        nb=raw15[j+1] if j+1<len(raw15) else None
        if nb:
            add_px=nb['open']; d=stop-add_px
            if d>0:
                aq=round(((EQUITY*0.02)/d//STEP)*STEP,3)
                total_q=round(qty+aq,3); new_avg=(avg*qty+add_px*aq)/total_q
                loss_at_stop=total_q*(stop-new_avg)
                if aq>0 and loss_at_stop<=EQUITY*0.10:
                    # short: cash += aq*fill, qty+=aq; simple cash accounting
                    fill=add_px*(1-SLIP); cash+=aq*fill; qty=round(qty+aq,3); avg=new_avg; adds+=1
                    trade_events.append({'event':'add','time':datetime.fromtimestamp(nb['t']/1000,tz=UTC).isoformat(),'px':fill,'qty':aq,'adds':adds,'new_avg':round(avg,2),'stop':round(stop,2),'risk_at_stop':round(loss_at_stop,2)})
    if adds>=4:
        pass
# day end mark
last_close=raw15[-1]['close'] if len(raw15)>0 else 0
# only up to END_MS last bar
daybars=[r for r in raw15 if START_MS<=r['t']<END_MS]
last_close=daybars[-1]['close']
unrl=qty*(avg-last_close) if qty>0 else 0.0
print('MODEL_DEC',dec.get('action'),dec.get('reason'))
print('RESULT',json.dumps({'events':trade_events,'qty':qty,'avg':round(avg,2) if qty>0 else 0,'stop':round(stop,2) if qty>0 else 0,'last_close':last_close,'unrealized':round(unrl,2),'realized':round(realized,2)},ensure_ascii=False))
