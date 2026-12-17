import sys, json
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend')
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
from emergenzix_api.model_guard import ask_guarded
state={'time':'2026-11-20T08:00:00+00:00','price':61786.3,'4h_trend':'down','wave':'cold','E':'neutral','v_state':'flat','position':{'side':'short','qty_btc':0.054,'avg':63094.9,'stop':65303.22},'rules':'v4 4h; TP1 60886.58 not reached; model advisory only'}
res=ask_guarded(state,call_brain=call_brain,kind='4h',setup=False,has_position=True,calls_today=0,symbol_calls_today=0,position_side='short',price=61786.3,stop=65303.22,risk_allows_add=False,url='http://127.0.0.1:18100',timeout=30,extract_json=_extract_json)
print(json.dumps(res.get('validation') or res,ensure_ascii=False))
