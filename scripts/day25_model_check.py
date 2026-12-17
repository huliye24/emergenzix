import sys, json
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend')
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
state={'time':'2026-12-12T08:00:00+00:00','price':47646.7,'4h_trend':'down','wave':'normal','E':'neutral','v_state':'flat','short_grade':'B','position':{'side':'short','qty_btc':0.044,'avg':48454.0,'stop':48454.0,'tp1_done':True},'rules':'4h V3; TP1 done; remaining stop breakeven; model advisory only'}
system='你是Emergenzix交易助理，做4h模拟盘。只能建议HOLD/REDUCE/EXIT/ADD，不能决定数量/止损/杠杆。输出JSON:{"action":"HOLD|REDUCE|EXIT|ADD","confidence":0-1,"risk_flag":"normal|warning|high","reason":"中文"}'
try:
    res=call_brain('http://127.0.0.1:18100','qwen2.5-7b-instruct',system,json.dumps(state,ensure_ascii=False),timeout=60,max_tokens=180,temperature=0.1)
    raw=res.get('content') or ''; dec=_extract_json(raw) or {'_invalid':True,'action':'HOLD','reason':'invalid'}
except Exception as e:
    dec={'_invalid':True,'action':'HOLD','reason':repr(e)}
print(json.dumps(dec,ensure_ascii=False))
