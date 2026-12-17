"""Run day17 (2026-12-03 12:00 -> 12-04 12:00 UTC) in the new EMX kernel, seeded from day16 state."""
import sys, json, httpx, math
from datetime import UTC, datetime, timedelta
sys.path.insert(0, '/home/ubuntu/iron-horizon/backend')
sys.path.insert(0, '/home/ubuntu/iron-horizon/scripts')
from v3_backtest_30d import fetch_klines
from emergenzix_api.v4_signal import simple_4h_setup, atr
from emergenzix_api.risk_kernel import TradeSignal, Side
from emergenzix_api.decision_grammar import Module, Permission
from emx_kernel import EventLedger, PaperEngine

start = datetime(2026, 12, 3, 12, tzinfo=UTC)
end = start + timedelta(hours=24)
start_ms = int(start.timestamp() * 1000)
end_ms = int(end.timestamp() * 1000)
warm = int((start - timedelta(days=90)).timestamp() * 1000)

def conv(raw):
    return [{'t': int(x[0]), 'open': float(x[1]), 'high': float(x[2]), 'low': float(x[3]), 'close': float(x[4])} for x in raw]

with httpx.Client(proxy='http://127.0.0.1:7890', timeout=30.0) as c:
    rows4 = conv(fetch_klines(c, 'BTCUSDT', '4h', warm, end_ms))
    rows15 = conv(fetch_klines(c, 'BTCUSDT', '15m', int((start - timedelta(days=3)).timestamp() * 1000), end_ms))
c15 = {r['t']: r['close'] for r in rows15}
seed_ts = start_ms
seed = {
    'initial_equity': 1495.42, 'realized': -15.81, 'unrealized': 40.17, 'equity': 1519.78,
    'high_water': 1707.21, 'side': 'SHORT', 'qty': 0.011, 'avg': 56142.8, 'stop': 56142.8,
    'last_price': 52491.1, 'entry_price': 56142.8, 'initial_qty': 0.029,
    'initial_stop_distance': 1965.0, 'extreme': 52058.1, 'tp1_done': True, 'tp2_done': True,
    'tp4_done': False, 'trailing_active': True, 'batches': 1, 'last_add_price': 56142.8,
    'last_add_time': int(datetime(2026, 12, 3, 8, tzinfo=UTC).timestamp() * 1000),
    'consecutive_losses': 2, 'last_ts': seed_ts, 'pending': None, 'halted': False,
}
ledger_path = '/home/ubuntu/iron-horizon/data/research/emx-day17-ledger.jsonl'
import os
for p in (ledger_path,):
    if os.path.exists(p): os.remove(p)
ledger = EventLedger(ledger_path)
engine = PaperEngine(ledger, symbol='BTCUSDT', fee_bps=7.0, start_ts=seed_ts, seed=seed)
bars = []
signals = []
for i, r in enumerate(rows4):
    if not (start_ms <= r['t'] < end_ms):
        continue
    atr4 = atr(rows4[:i+1])[-1]
    bar = {'ts': r['t'], 'open': r['open'], 'high': r['high'], 'low': r['low'], 'close': r['close'], 'atr': round(atr4, 8)}
    bars.append(bar)
    close_ms = r['t'] + 4 * 3600 * 1000
    closes = [c15.get(close_ms - k * 900000) for k in (4, 3, 2, 1)]
    closes = [x for x in closes if x is not None]
    setup = simple_4h_setup(rows4[:i+1], closes)
    sig = None
    if setup['setup'] in ('SHORT_ENTRY_SETUP', 'LONG_ENTRY_SETUP') and setup.get('permission') in ('SHORT_ONLY', 'LONG_ONLY'):
        side = Side.SHORT if setup['setup'] == 'SHORT_ENTRY_SETUP' else Side.LONG
        sig = TradeSignal(symbol='BTCUSDT', module=Module.SWING_4H,
                          permission=Permission(setup['permission']), side=side,
                          reference_price=r['close'], stop_distance=float(setup['stop_distance']))
        signals.append({'ts': r['t'], 'symbol': 'BTCUSDT', 'module': '4H_V3',
                        'permission': setup['permission'], 'side': side.value,
                        'reference_price': r['close'], 'stop_distance': float(setup['stop_distance'])})
    engine.on_bar(bar, signal=sig)
summary = {
    'window': '2026-12-03T12:00:00+00:00 -> 2026-12-04T12:00:00+00:00',
    'seed': seed, 'bars': len(bars), 'signals': signals,
    'final_state': {k: getattr(engine.state, k) for k in (
        'equity', 'realized', 'unrealized', 'high_water', 'side', 'qty', 'avg', 'stop',
        'tp1_done', 'tp2_done', 'tp4_done', 'trailing_active', 'extreme', 'batches')},
    'last_hash': ledger.last_hash, 'events': len(ledger.events),
    'ledger_path': ledger_path,
}
open('/home/ubuntu/iron-horizon/data/research/emx-day17-summary.json', 'w').write(json.dumps(summary, ensure_ascii=False, indent=1))
open('/home/ubuntu/iron-horizon/data/research/emx-day17-bars.jsonl', 'w').write('\n'.join(json.dumps(b) for b in bars) + '\n')
open('/home/ubuntu/iron-horizon/data/research/emx-day17-signals.jsonl', 'w').write('\n'.join(json.dumps(s) for s in signals) + ('\n' if signals else ''))
print(json.dumps({'events': len(ledger.events), 'hash': ledger.last_hash, 'final': summary['final_state']}, ensure_ascii=False))
