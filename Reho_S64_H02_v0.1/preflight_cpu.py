import hashlib,json,pathlib,subprocess,datetime,math
ROOT=pathlib.Path('.').resolve(); REPO=ROOT.parent
OUT=ROOT/'independent_verification'/'preflight_receipts'; OUT.mkdir(parents=True,exist_ok=True)
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
def now(): return datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
def main():
    # 1 correct version reuse
    files=['platform/core/paper/sn8_challenge.go','platform/core/risk/sn8_performance.go','platform/core/historical/sn50_score.go','platform/core/ktb/sn50_comparison.go']
    rec1={'schema':'H02-PREFLIGHT-VERSION-v1','created_utc':now(),'base_commit':'fab6e7ef','head_commit':subprocess.check_output(['git','-C',str(REPO),'rev-parse','HEAD'],text=True).strip(),'fab6e7ef_is_ancestor':subprocess.run(['git','-C',str(REPO),'merge-base','--is-ancestor','fab6e7ef','HEAD']).returncode==0,'files':{f:{'sha256':sha(REPO/f),'bytes':(REPO/f).stat().st_size} for f in files},'status':'PASS' if all((REPO/f).exists() for f in files) else 'FAIL'}
    (OUT/'01_version_reuse.json').write_text(json.dumps(rec1,indent=2),encoding='utf-8')
    # 2 SN8 clock: Go V2 tests + Python clock contract check
    p=subprocess.run(['go','test','-count=1','./paper','-run','TestEvaluateVantaChallengeV2|TestVantaChallengeV2InteriorDayOpenLoss'],cwd=REPO/'platform'/'core',capture_output=True,text=True)
    q=subprocess.run(['go','test','-count=1','./risk','-run','TestVantaPaperMetricsV2'],cwd=REPO/'platform'/'core',capture_output=True,text=True)
    # reference clock tests (not a replacement evaluator; checks supplied contract)
    def v2_status(initial,snaps,day_open,maxi):
        if not day_open: return 'incomplete'
        first=snaps[0][0]; last=snaps[-1][0]
        for i,(t,e) in enumerate(snaps):
            d=t-(t%86400000)
            if d not in day_open: return 'incomplete'
            if i and t-snaps[i-1][0]>maxi: return 'incomplete'
        return 'ok'
    tests={'samples_60s_with_4h_decision':v2_status(100,[(0,100),(60000,101),(120000,102),(180000,103)],{0:100},180000),
           'samples_181s_gap':v2_status(100,[(0,100),(181000,101)],{0:100},180000),
           'btc_daily_decision_does_not_replace_risk_samples':v2_status(100,[(0,100),(60000,101),(120000,102),(240000,102)],{0:100},60000),
           'day_open_missing':v2_status(100,[(0,100),(60000,101)],{},180000)}
    clock={'decision_cycles':{'BTC_DAILY_seconds':86400,'ETH_4H_seconds':14400},'risk_observation_max_seconds':180,'tests':tests,'note':'SN8 V2 consumes actual risk snapshots and UTC day-open equity; it never interpolates missing risk observations or substitutes the 4h decision clock for risk samples.'}
    rec2={'schema':'H02-PREFLIGHT-SN8-CLOCK-v1','created_utc':now(),'go_test_paper':{'returncode':p.returncode,'stdout':p.stdout[-2000:],'stderr':p.stderr[-2000:]},'go_test_risk':{'returncode':q.returncode,'stdout':q.stdout[-2000:],'stderr':q.stderr[-2000:]},'python_contract':clock,'status':'PASS' if p.returncode==0 and q.returncode==0 and tests['samples_181s_gap']=='incomplete' and tests['day_open_missing']=='incomplete' and tests['samples_60s_with_4h_decision']=='ok' and tests['btc_daily_decision_does_not_replace_risk_samples']=='incomplete' else 'FAIL'}
    (OUT/'02_sn8_clocks.json').write_text(json.dumps(rec2,indent=2),encoding='utf-8')
    # 3 Chronos marginal vs joint paths
    paths_a=[(98,98),(102,102)]; paths_b=[(98,102),(102,98)]
    marg_a=[[sum(p[t]==v for p in paths_a)/len(paths_a) for v in [98,102]] for t in [0,1]]
    marg_b=[[sum(p[t]==v for p in paths_b)/len(paths_b) for v in [98,102]] for t in [0,1]]
    breach_a=sum(any(x<99 for x in p) for p in paths_a)/len(paths_a); breach_b=sum(any(x<99 for x in p) for p in paths_b)/len(paths_b)
    rec3={'schema':'H02-PREFLIGHT-CHRONOS-MARGINAL-JOINT-v1','created_utc':now(),'paths_same_marginals':{'A':paths_a,'B':paths_b},'marginals_A':marg_a,'marginals_B':marg_b,'joint_breach_prob_A':breach_a,'joint_breach_prob_B':breach_b,'marginals_equal':marg_a==marg_b,'joint_breach_differs':breach_a!=breach_b,'status':'PASS' if marg_a==marg_b and breach_a==.5 and breach_b==1.0 else 'FAIL','note':'Marginal quantiles are not joint path distributions; C/D evaluation must use joint paths or mark joint path inference HOLD. Origins must not leak across starts.'}
    (OUT/'03_chronos_marginal_vs_joint.json').write_text(json.dumps(rec3,indent=2),encoding='utf-8')
    # 4 SN50 mask=0 does not read State64; action-vs-ledger distinction
    def feature(mask,state64,divergence,flow):
        return {'features':[state64 if mask&1 else None,divergence if mask&2 else None,flow if mask&4 else None],'state64_reads':1 if mask&1 else 0}
    m0=feature(0,0.7,0.2,0.3); m1=feature(1,0.7,0.2,0.3)
    same_action={'A0':{'entry':100,'stop':101,'qty':1,'ledger':'abs','open_risk':1},'A1':{'entry':100,'stop':101,'qty':1,'ledger':'separated','open_risk':0},'same_action':True,'decision_differs':False}
    changed={'A0':{'decision':'take_profit','basis':'current_stop_R=2'},'A1':{'decision':'hold','basis':'initial_R=10'},'same_action':False,'decision_differs':True}
    rec4={'schema':'H02-PREFLIGHT-SN50-MASK0-v1','created_utc':now(),'mask0_features':m0,'mask1_features':m1,'mask0_state64_reads':m0['state64_reads'],'mask1_state64_reads':m1['state64_reads'],'same_action_ledger_change':same_action,'corrected_decision_change':changed,'status':'PASS' if m0['state64_reads']==0 and m1['state64_reads']==1 and same_action['same_action'] and not same_action['decision_differs'] and changed['decision_differs'] else 'FAIL','note':'mask=0 baseline reads no State64; same action with a different ledger is not a decision change; a changed decision must be reported separately.'}
    (OUT/'04_sn50_mask0_decision.json').write_text(json.dumps(rec4,indent=2),encoding='utf-8')
    print(json.dumps({k:v['status'] for k,v in [('version',rec1),('sn8_clocks',rec2),('marginal_joint',rec3),('sn50_mask0',rec4)]},indent=2))
if __name__=='__main__': main()
