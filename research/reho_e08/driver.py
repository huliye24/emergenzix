"""One user job, two Ray slots. No service or cluster configuration changes."""
import argparse,fcntl,hashlib,json,logging,os,subprocess,sys,time,traceback
from pathlib import Path as P
from datetime import datetime,timezone
import ray
from ray.util.scheduling_strategies import NodeAffinitySchedulingStrategy as Affinity

JL=P('/var/lib/jl-cloud')
def read(p):return json.loads(P(p).read_bytes())
def digest(p):return hashlib.sha256(P(p).read_bytes()).hexdigest()
def stamp(t):return datetime.fromtimestamp(t,timezone.utc).isoformat()
def save(p,d):
    tmp=P(str(p)+'.part')
    tmp.write_text(json.dumps(d,sort_keys=True,allow_nan=False))
    tmp.replace(p)

def worker(which,task,cfg,cut,manifest):
    import os,subprocess,fcntl,hashlib,json,sys,time,shutil,socket,ray
    from pathlib import Path as P
    home=P.home()/'reho-e08-v1'
    j=P('/var/lib/jl-cloud')
    ctx=ray.get_runtime_context()
    meta=dict(host=socket.gethostname(),node=ctx.get_node_id(),job=str(ctx.get_job_id()),
              ray_task=str(ctx.get_task_id()),slot=which,task=task,at=time.time(),py=sys.executable)
    def smi(q):
        return subprocess.check_output(['nvidia-smi','--query-'+q,'--format=csv,noheader,nounits'],timeout=4).decode().strip()
    def finish(status,**extra):
        meta.update(status=status,end=time.time(),**extra)
        with (home/'worker.jsonl').open('a') as f:f.write(json.dumps(meta)+'\n')
        return meta
    assert shutil.disk_usage(home).free>10*1024**3
    for name,sha in manifest.items():
        assert hashlib.sha256((home/name).read_bytes()).hexdigest()==sha,name
    meta.update(device=smi('gpu=name,driver_version,memory.total'),busy=smi('compute-apps=pid'))
    assert 'A10' in meta['device']
    if not task:return finish('PROBE')
    assert os.environ.get('CUDA_VISIBLE_DEVICES')=='0'
    if meta['busy'] or cut-time.time()<48:return finish('HOLD')
    with (j/'cuda.lock').open('a') as lock:
        try:fcntl.flock(lock,fcntl.LOCK_NB|fcntl.LOCK_EX)
        except BlockingIOError:return finish('HOLD')
        if smi('compute-apps=pid') or cut-time.time()<42:return finish('HOLD')
        env=dict(HOME=str(P.home()),PATH='/usr/bin:/bin',CUDA_VISIBLE_DEVICES='0',
                 OMP_NUM_THREADS='1',OPENBLAS_NUM_THREADS='1',HF_HUB_OFFLINE='1')
        cmd=['nice','-n','16',sys.executable,'-B','train.py',task,json.dumps(cfg),str(cut-6)]
        samples=[]
        with (home/'train.stderr').open('ab') as err, (home/'latest.out').open('wb') as out:
            p=subprocess.Popen(cmd,cwd=home,env=env,stdout=out,stderr=err)
            try:
                while p.poll() is None:
                    if time.time()>=cut:raise TimeoutError('E08 cutoff')
                    ids=smi('compute-apps=pid').split()
                    if any(i!=str(p.pid) for i in ids):
                        return finish('HOLD',reason='external process')
                    samples.append([time.time(),smi('gpu=utilization.gpu,memory.used,power.draw')])
                    try:p.wait(timeout=min(4,max(.1,cut-time.time())))
                    except subprocess.TimeoutExpired:pass
            finally:
                if p.poll() is None:
                    p.kill()
                    p.wait()
        if p.returncode:return finish('FAIL',error=(home/'train.stderr').read_bytes()[-1200:].decode(errors='replace'))
        result=json.loads((home/'latest.out').read_bytes())
        assert result['step']>result['start'] or result['step']==result['total']
        r=finish('OK',result=result,smi=samples)
        if task!='pilot' and result['step']==result['total']:
            r['files']={k:(home/(task+'_'+k+'.npz')).read_bytes() for k in ('duffing','lorenz')}
        return r

def window(now,stop):
    if any((JL/k).exists() for k in ('pending.json','blocked.json')):return 0
    if not (JL/'last.json').exists():return 0
    d=read(JL/'last.json')
    if not d['at']<=d['done']<=now:return 0
    return min(stop-8,d['at']+240) if 30<=now-d['at']<=165 else 0

def freeze(protocol,pilots,manifest):
    rate=min(x['samples_s'] for x in pilots.values())
    assert len(pilots)==2 and rate>0
    assert all(0<x['reserved_mib']<protocol['max_reserved_mib'] for x in pilots.values())
    pre=min(24000,int((rate*.8*protocol['active_seconds_per_task']/128-protocol['adapt'])//100)*100)
    assert pre>=100
    return dict(pre=pre,adapt=protocol['adapt'],seeds=protocol['seeds'],manifest=manifest,
                pilots=pilots,protocol=protocol,active_target_s=protocol['active_seconds_per_task'])

def main():
    parser=argparse.ArgumentParser()
    mode=parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--launch',action='store_true')
    mode.add_argument('--probe',action='store_true')
    parser.add_argument('--budget-hours',type=int,choices=[72],default=72)
    args=parser.parse_args()
    lock=open('driver.lock','a')
    fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
    manifest=read('manifest.json')
    assert all(digest(k)==v for k,v in manifest.items())
    protocol=read('protocol.json')
    ray.init(address='auto',namespace='reho-e08',logging_level=logging.ERROR,log_to_driver=False)
    nodes=[n['NodeID'] for n in ray.nodes() if n['Alive'] and n['Resources'].get('GPU')==1]
    head=ray.get_runtime_context().get_node_id()
    assert len(nodes)==2 and head in nodes
    slots={'AB':head,'CD':next(n for n in nodes if n!=head)}
    def submit(s,task=None,cfg=None,cut=0):
        return ray.remote(num_gpus=int(bool(task)),num_cpus=1,max_calls=1,max_retries=0)(worker).options(
            scheduling_strategy=Affinity(slots[s],soft=False)).remote(s,task,cfg,cut,manifest)
    def probe():
        return ray.get([submit(s) for s in slots],timeout=35)
    if args.probe:
        print(json.dumps(probe()))
        return
    now=time.time()
    if P('state.json').exists():
        d=read('state.json')
        assert d['manifest']==digest('manifest.json')
        if d['status'] in ('INSUFFICIENT','FAILED','SCORED'):return
    else:
        d=dict(start=now,stop=now+72*3600,manifest=digest('manifest.json'),done=[],pilots={},
               seconds={'AB':0.,'CD':0.},failures=0,steps={},status='INIT')
    d.update(job=str(ray.get_runtime_context().get_job_id()),nodes=slots,
             utc_start=stamp(d['start']),utc_deadline=stamp(d['stop']))
    def event(status,**payload):
        d.update(status=status,at=time.time())
        save('state.json',d)
        print(json.dumps(dict(utc=stamp(d['at']),status=status,done=len(d['done']),**payload)),flush=True)
    event('INIT',job=d['job'],deadline=d['utc_deadline'])
    last_hour=-1
    while len(d['done'])<16:
        now=time.time()
        if now>=d['stop']-50:
            event('INSUFFICIENT')
            return
        if d['failures']>=2:
            event('FAILED')
            return
        if int(now//3600)!=last_hour:
            last_hour=int(now//3600)
            save('hour-%d.json'%last_hour,d)
        cut=window(now,d['stop'])
        if not cut or ray.available_resources().get('GPU',0)<2:
            event('HOLD_WINDOW')
            time.sleep(10)
            continue
        try:
            checks=probe()
            if any(r['busy'] for r in checks) or not window(time.time(),d['stop']):
                event('HOLD_BUSY',busy=[r['busy'] for r in checks])
                time.sleep(20)
                continue
            pilot=len(d['pilots'])<2
            if pilot:
                jobs={s:'pilot' for s in slots if s not in d['pilots']}
                cfg=protocol['pilot']
            else:
                cfg=freeze(protocol,d['pilots'],d['manifest'])
                if P('freeze.json').exists():assert cfg==read('freeze.json')
                else:save('freeze.json',cfg)
                jobs={}
                for s in slots:
                    pending=[g+str(i) for i in range(4) for g in s if g+str(i) not in d['done']]
                    if pending:jobs[s]=pending[0]
            event('PILOT' if pilot else 'RUNNING',jobs=jobs,cut=cut)
            refs={s:submit(s,t,cfg,cut) for s,t in jobs.items()}
            errors=[]
            for s,ref in refs.items():
                try:
                    r=ray.get(ref,timeout=max(5,cut+12-time.time()))
                    files=r.pop('files',{})
                    with open('receipts.jsonl','a') as f:f.write(json.dumps(r)+'\n')
                    d['seconds'][s]+=r['end']-r['at']
                    if r['status']=='FAIL':raise RuntimeError(r.get('error'))
                    if r['status']=='OK':
                        a=r['result']
                        assert a['reserved_mib']<protocol['max_reserved_mib']
                        if pilot:d['pilots'][s]=a
                        else:
                            t=jobs[s]
                            assert a['start']>=d['steps'].get(t,0)
                            d['steps'][t]=a['step']
                            save(t+'.curve.json',a['curve'])
                            if files:
                                assert set(files)=={'lorenz','duffing'}
                                for k,b in files.items():
                                    p=P(t+'_'+k+'.npz')
                                    if p.exists():assert p.read_bytes()==b
                                    else:p.write_bytes(b)
                                d['done'].append(t)
                    save('state.json',d)
                except Exception:
                    errors.append(traceback.format_exc()[-1800:])
            if errors:raise RuntimeError(errors)
            d['failures']=0
            event('SAVED',steps=d['steps'],seconds=d['seconds'])
            # A second small task may use this same window if there is enough slack.
            time.sleep(2 if pilot or time.time()+85<cut else max(2,cut-time.time()))
        except Exception:
            d['failures']+=1
            event('ERROR',trace=traceback.format_exc()[-2400:])
            time.sleep(15)
    event('TRAINED')
    ray.shutdown()
    subprocess.run([sys.executable,'-B','score.py'],check=True)
    event('SCORED')

if __name__=='__main__':main()
