import json,pathlib
ROOT=pathlib.Path(__file__).resolve().parent
S=ROOT/'s64'

def test_preflight_zip_hash():
 r=json.loads((S/'preflight.json').read_text()); assert r['zip_sha_match'] is True and r['real_market_allowed'] is False

def test_state_definitions_separate():
 r=json.loads((S/'s64_01_results.json').read_text()); d=r['separate_definitions']; assert d['btc_daily_reference_match'] and d['eth_4h_reference_match']; assert d['btc_daily_bits']!=d['eth_4h_bits']

def test_plan_exit_and_open_risk_counterexamples():
 r=json.loads((S/'s64_01_results.json').read_text())['counterexamples']; assert r['plan_exit_long_original'] and not r['plan_exit_long_reference_initial_R']; assert r['plan_exit_short_original'] and not r['plan_exit_short_reference_initial_R']; assert r['open_risk_long_original']==1.0 and r['open_risk_long_reference']==0.0

def test_s64_04_current_equity_not_executable():
 r=json.loads((S/'s64_04_results.json').read_text()); assert r['current_equity_executable_any'] is False

def test_s64_03_is_hold_not_run():
 r=json.loads((S/'s64_03_hold.json').read_text()); assert r['status']=='HOLD_DATA_RIGHTS' and r['executed'] is False

def test_ktb_pass():
 r=json.loads((S/'ktb_s64_receipt.json').read_text()); assert r['status']=='PASS' and r['ledger_bad']==0 and r['feasibility_bad']==0 and r['cost_bad']==0
