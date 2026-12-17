import sys, json
sys.path.insert(0,'/home/ubuntu/iron-horizon/backend')
from emergenzix_api.ai_watch_officer import call_brain, _extract_json
from emergenzix_api.model_guard import ask_guarded
state={'time':'2026-12-15T04:00:00+00:00','price':44115.9,'4h_trend':'down','wave':'extreme_cold','E':'neutral','v_state':'down','v2_low':44755.26,'position':{'side':'short','qty_btc':0.069,'avg':47575.1,'stop':49240.23,'tp_done':'none'},'rules':'4h V3; TP1/TP2 partial; T3 V2_low + extreme_cold; model advisory only'}
res=ask_guarded(state,call_brain=call_brain,kind='4h',setup=True,has_position=True,calls_today=0,symbol_calls_today=0,position_side='short',price=44115.9,stop=49240.23,risk_allows_add=False,url='http://127.0.0.1:18100',timeout=30,extract_json=_extract_json)
print(json.dumps(res.get('validation') or res,ensure_ascii=False))
