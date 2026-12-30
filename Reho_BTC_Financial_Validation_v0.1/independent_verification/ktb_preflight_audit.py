import hashlib, json, pathlib, datetime as dt, csv, time
ROOT=pathlib.Path(__file__).resolve().parent; p=ROOT/'frozen-btcusdt-4h.parquet'; csvp=ROOT/'timestamp_audit.csv'; expected='7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f'
sha=hashlib.sha256(p.read_bytes()).hexdigest(); rows=list(csv.DictReader(open(csvp))); ts=[dt.datetime.fromisoformat(r['timestamp'].replace('Z','+00:00')) for r in rows]
dups=len(ts)-len(set(ts)); gaps=sum(1 for a,b in zip(ts,ts[1:]) if (b-a).total_seconds()>4*3600); lt=sum(1 for a,b in zip(ts,ts[1:]) if (b-a).total_seconds()<4*3600)
closed=sum(1 for r in rows if r['is_closed'].lower()=='true'); imp=sum(1 for r in rows if r['is_imputed'].lower()=='true')
rec={'schema':'REHO-BTC-PREFLIGHT-KTB-RECEIPT-v1','host':'kairos-ktb-01','created_utc':dt.datetime.now(dt.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'),
 'parquet_sha256':sha,'expected_sha256':expected,'sha_match':sha==expected,'rows':len(rows),'duplicates':dups,'gaps_gt_4h':gaps,'gaps_lt_4h':lt,'closed_true':closed,'imputed_true':imp,
 'status':'PASS' if sha==expected and len(rows)==20108 and dups==0 and gaps==31 and lt==0 and closed==20108 and imp==0 else 'FAIL','note':'Pure Python, timestamp metadata only; no prices, modeling, ledger, orders or rights grant.'}
pathlib.Path('ktb_preflight_receipt.json').write_text(json.dumps(rec,indent=2)); print(json.dumps(rec,indent=2))
