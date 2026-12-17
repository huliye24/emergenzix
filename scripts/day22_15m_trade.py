"""Day18 BTC 15m simulation (strict 4h down; short only; 5 batches x 2%, cap 10%)."""
import sys, json, time, math, httpx
from datetime import UTC, datetime, timedelta
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend'); sys.path.insert(0,'/home/ubuntu/iron-horizon/scripts')
from v3_backtest_30d import fetch_klines, rows_ohlc
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
START=datetime(2026,12,8,12,tzinfo=UTC); END=START+timedelta(hours=24)
START_MS=int(START.timestamp()*1000); END_MS=int(END.timestamp()*1000); EQUITY0=1403.73; SLIP=0.0007; STEP=0.001
BASE='https://fapi.binance.com'; PROXY='http://127.0.0.1:7890'
def fetch5(c,start,end):
    out={}; cur=start
    while cur<end:
        d=c.get(BASE+'/fapi/v1/klines',params={'symbol':'BTCUSDT','interval':'5m','startTime':cur,'endTime':end,'limit':1500}).json()
        if not d: break
        for x in d: out[int(x[0])]=x
        cur=int(d[-1][0])+300000; time.sleep(0.02)
    return [{'t':k,'open':float(out[k][1]),'high':float(out[k][2]),'low':float(out[k][3]),'close':float(out[k][4])} for k in sorted(out)]
def ema(vals,p):
    k=2/(p+1); e=vals[0]; out=[]
    for v in vals: e=v*k+e*(1-k); out.append(e)
    return out
def atr(rows,p=14):
    out=[]; trs=[]; prev=None
    for r in rows:
        tr=r['high']-r['low'] if prev is None else max(r['high']-r['low'],abs(r['high']-prev),abs(r['low']-prev)); trs.append(tr); out.append(sum(trs[-p:])/min(len(trs),p)); prev=r['close']
    return out
def ask(state):
    system='你是Emergenzix的24小时交易助理，做15分钟模拟盘。4h主趋势down，只做空；5批×2%风险、总10%。只能建议HOLD/ENTER_SHORT/HIGH_RISK，不能决定数量/止损/杠杆。输出JSON:{"action":"HOLD|ENTER_SHORT|HIGH_RISK","confidence":0-1,"risk_flag":"normal|warning|high","reason":"中文"}'
    try:
        res=call_brain('http://127.0.0.1:18100','qwen2.5-7b-instruct',system,json.dumps(state,ensure_ascii=False),timeout=60,max_tokens=160,temperature=0.1)
        raw=res.get('content') or ''; p=_extract_json(raw)
        if isinstance(p,dict) and p.get('action') in ('HOLD','ENTER_SHORT','HIGH_RISK'): return p,raw
    except Exception: pass
    return {'_invalid':True,'action':'HOLD','confidence':0.0,'risk_flag':'unknown','reason':'模型输出无效/调用失败'},''
with httpx.Client(proxy=PROXY,timeout=30.0) as c:
    raw15=rows_ohlc(fetch_klines(c,'BTCUSDT','15m',int((START-timedelta(days=3)).timestamp()*1000),END_MS))
    raw5=fetch5(c,int((START-timedelta(days=1)).timestamp()*1000),END_MS)
closes=[r['close'] for r in raw15]; ema200=ema(closes,200); atr15=atr(raw15); c5={r['t']:r['close'] for r in raw5}
def confirm(close):
    vals=[c5.get(close-k*300000) for k in (4,3,2,1)]
    if any(v is None for v in vals): return False
    diffs=[vals[i]-vals[i-1] for i in (1,2,3)]
    return all(d<0 for d in diffs)
# signals strictly during day18; 4h trend down all day
signals=[]
for i,r in enumerate(raw15):
    if not (START_MS<=r['t']<END_MS): continue
    prior=closes[max(0,i-20):i]
    if r['close']<min(prior) and r['close']<ema200[i] and ema200[i]<ema200[max(0,i-20)] and confirm(r['t']+900000):
        signals.append(i)
period=[r for r in raw15 if START_MS<=r['t']<END_MS]
# simulation
realized=0.0; qty=0.0; avg=0.0; stop=0.0; entry0=0.0; r0=0.0; adds=0; low_water=0.0; bars_in=0; tp4=False
pending_entry=None; pending_add=False; pending_exit=None; trades=[]; model_logs=[]
def mark_equity(price):
    if qty<=0: return EQUITY0+realized
    return EQUITY0+realized+qty*(avg-price)
for gi,r in enumerate(raw15):
    t=r['t']
    if t<START_MS: continue
    if t>=END_MS: break
    # execute pending exit at open
    if pending_exit and qty>0:
        px=r['open']*(1+SLIP); realized+=qty*(avg-px)
        trades.append({'type':'exit','t':t,'px':px,'qty':qty,'reason':pending_exit}); qty=0; pending_exit=None
    # execute pending pyramid add at this bar open (scheduled from prior close)
    if qty>0 and pending_add:
        pending_add=False
        add_px=r['open']; d=stop-add_px
        if d>0 and adds<4:
            q=round(math.floor((mark_equity(r['close'])*0.02)/d/STEP+1e-9)*STEP,3)
            total_q=round(qty+q,3); new_avg=(avg*qty+add_px*q)/total_q
            loss_at_stop=total_q*(stop-new_avg)
            if q>0 and loss_at_stop<=mark_equity(r['close'])*0.10:
                fill=add_px*(1-SLIP)
                avg=(avg*qty+fill*q)/total_q; qty=total_q; adds+=1
                trades.append({'type':'add','t':t,'px':fill,'qty':q,'adds':adds,'stop':round(stop,2),'new_avg':round(avg,2),'risk_at_stop':round(total_q*(stop-avg),2)})
    # execute pending entry at open
    if qty<=0 and pending_entry is not None and t>=pending_entry['exec_ms']:
        pe=pending_entry; pending_entry=None
        entry=r['open']; stop=entry+1.5*pe['atr']; r0=stop-entry
        q=round(math.floor((mark_equity(r['close'])*0.02)/r0/STEP+1e-9)*STEP,3)
        if q>0:
            fill=entry*(1-SLIP); qty=q; avg=fill; entry0=fill; low_water=r['low']; adds=0; bars_in=0; tp4=False
            trades.append({'type':'entry','t':t,'px':fill,'qty':q,'stop':round(stop,2),'model':pe['model']})
    if qty>0:
        bars_in+=1
        # hard stop
        if r['high']>=stop:
            px=max(r['open'],stop)*(1+SLIP); realized+=qty*(avg-px)
            trades.append({'type':'stop','t':t,'px':px,'qty':qty,'adds':adds,'reason':'hard/trailing stop'}); qty=0; pending_add=False; pending_exit=None; continue
        # trailing stop (short)
        low_water=min(low_water,r['low']); cand=low_water+2.5*atr15[gi]
        if cand<stop and cand>r['close']: stop=cand
        # TP at +4R close 50% (short)
        if not tp4 and r['low']<=entry0-4*r0:
            target=entry0-4*r0; half=round(math.floor(qty*0.5/STEP)*STEP,3)
            if half>0:
                realized+=half*(avg-target)
                qty=round(qty-half,3); tp4=True; stop=min(stop, entry0)
                trades.append({'type':'tp4','t':t,'px':target,'qty':half,'remaining':qty})
        # pyramid add at +1R..+4R (short); execute next bar open
        if adds<4 and qty>0 and r['close']<=entry0-(adds+1)*r0:
            pending_add=True
    # new entry signal at close if flat
    if qty<=0 and pending_entry is None and gi in signals:
        # ask model at candidate entry
        state={'time':datetime.fromtimestamp(t/1000,tz=UTC).isoformat(),'price':r['close'],'4h_trend':'down','15m_signal':'Donchian20 breakdown + EMA200 bearish + 3x5m down','atr15m':round(atr15[gi],2),'account_equity':round(mark_equity(r['close']),2),'rules':'15m short only; 5 batches x 2%; total 10%'}
        dec,raw=ask(state); model_logs.append({'time':state['time'],'model':dec})
        if not dec.get('_invalid') and dec.get('action')!='HIGH_RISK':
            pending_entry={'exec_ms':t+900000,'atr':atr15[gi],'model':dec.get('action')}
# final mark (last period bar)
last=period[-1]['close']; unrl=qty*(avg-last) if qty>0 else 0.0
equity=round(EQUITY0+realized+unrl,2)
trades_out=[]
for tr in trades:
    x=dict(tr); x['time']=datetime.fromtimestamp(x.pop('t')/1000,tz=UTC).isoformat(); trades_out.append(x)
out={'period':{'start':START.isoformat(),'end':END.isoformat()},'symbol':'BTCUSDT','4h_trend':'down','signals':[datetime.fromtimestamp(raw15[i]['t']/1000,tz=UTC).isoformat() for i in signals],
     'model_logs':model_logs,'trades':trades_out,'final':{'qty_btc':qty,'avg':round(avg,2) if qty>0 else 0,'stop':round(stop,2) if qty>0 else 0,'realized':round(realized,2),'unrealized':round(unrl,2),'equity':equity,'last_close':last}}
open('/home/ubuntu/iron-horizon/data/research/day22-15m.json','w').write(json.dumps(out,ensure_ascii=False,indent=1))
print('SIGNALS',len(signals),'MODEL',[m['model'] for m in model_logs])
print('TRADES',json.dumps(trades_out,ensure_ascii=False))
print('FINAL',json.dumps(out['final'],ensure_ascii=False))




