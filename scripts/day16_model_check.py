import sys, json
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend')
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
state={'time':'2026-12-03T08:00:00+00:00','price':52491.1,'4h_trend':'down','wave':'normal','E':'neutral','v_state':'down','short_grade':'B','position':{'side':'short','qty_btc':0.013,'avg':60630.1,'stop':60630.1,'tp_done':'1R/2R partial'},'rules':'4h V3; model advisory only'}
system='你是Emergenzix交易助理，正在执行4h模拟盘。根据状态给建议：HOLD/REDUCE/EXIT/ADD，不能决定数量/止损/杠杆。输出JSON:{"action":"...","confidence":0-1,"risk_flag":"normal|warning|high","reason":"中文"}'
try:
    res=call_brain('http://127.0.0.1:18100','qwen2.5-7b-instruct',system,json.dumps(state,ensure_ascii=False),timeout=60,max_tokens=180,temperature=0.1)
    raw=res.get('content') or ''; dec=_extract_json(raw)
    if not isinstance(dec,dict): dec={'_invalid':True,'action':'HOLD','reason':'invalid'}
except Exception as e:
    dec={'_invalid':True,'action':'HOLD','reason':repr(e)}; raw=''
print('MODEL',json.dumps(dec,ensure_ascii=False))
