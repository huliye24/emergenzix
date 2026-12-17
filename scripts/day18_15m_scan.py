import httpx, sys, bisect, time
from datetime import UTC, datetime, timedelta
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend')
from emergenzix_api.wave_filter import compute_series
BASE='https://fapi.binance.com'; PROXY='http://127.0.0.1:7890'
START=datetime(2026,12,4,12,tzinfo=UTC); END=START+timedelta(hours=24)
start_ms=int(START.timestamp()*1000); end_ms=int(END.timestamp()*1000)
def fetch(c, interval, start, end):
    step={'4h':4*3600*1000,'15m':900000,'5m':300000}[interval]; out={}; cur=start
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
with httpx.Client(proxy=PROXY,timeout=30.0) as c:
    raw4=fetch(c,'4h',int((START-timedelta(days=90)).timestamp()*1000),end_ms)
    raw15=fetch(c,'15m',int((START-timedelta(days=3)).timestamp()*1000),end_ms)
    raw5=fetch(c,'5m',int((START-timedelta(days=1)).timestamp()*1000),end_ms)
base=compute_series(raw4,trend_period=200,bb_window=20)
# Day18 V3 4h states are all trend=down; strict 15m module is short-only.
c5={r['t']:r['close'] for r in raw5}
closes=[r['close'] for r in raw15]; ema200=ema(closes,200); atr15=atr(raw15)
def trend(close):
    return 'down'
def confirm(close,direction):
    vals=[c5.get(close-k*300000) for k in (4,3,2,1)]
    if any(v is None for v in vals): return False
    diffs=[vals[i]-vals[i-1] for i in (1,2,3)]
    return all(d>0 for d in diffs) if direction=='long' else all(d<0 for d in diffs)
for gi,r in enumerate(raw15):
    if not (start_ms<=r['t']<end_ms): continue
    tr=trend(r['t']+900000)
    if tr!='down': continue
    prior=closes[max(0,gi-20):gi]
    short_sig=(r['close']<min(prior) and r['close']<ema200[gi] and ema200[gi]<ema200[max(0,gi-20)] and confirm(r['t']+900000,'short'))
    if short_sig:
        print('SIGNAL',datetime.fromtimestamp(r['t']/1000,tz=UTC).isoformat(),'close',r['close'],'atr',round(atr15[gi],2),'donchian_low',min(prior),'ema200',round(ema200[gi],2),'trend',tr,'confirm',confirm(r['t']+900000,'short'))
print('DONE')

