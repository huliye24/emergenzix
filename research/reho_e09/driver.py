"""One user job, two Ray slots. No service or cluster configuration changes."""
import argparse,fcntl,hashlib,json,logging,os,subprocess,sys,time,traceback
from pathlib import Path as P
from datetime import datetime,timezone
import ray
from design import P as spec,TEST,TASKS,freeze,handoff,queue,coords,size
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
    home=P.home()/'reho-e09-v1'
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
                    if time.time()>=cut:raise TimeoutError('E09 cutoff')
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
        if not result:return finish('HOLD',reason='no remaining slack')
        r=finish('OK',result=result,smi=samples)
        r['files']={}
        for row in result:
            t=row['task']
            if not t.startswith('p') and row['step']==row['total']:
                for k in ('duffing','lorenz','vdp'):
                    key=t+'_'+k+'.npz'
                    r['files'][key]=(home/key).read_bytes()
        return r

def window(now,stop):
    if any((JL/k).exists() for k in ('pending.json','blocked.json')):return 0
    if not (JL/'last.json').exists():return 0
    d=read(JL/'last.json')
    if not d['at']<=d['done']<=now:return 0
    return min(stop-8,d['at']+240) if 30<=now-d['at']<=165 else 0


def eligible():
    prev=P.home()/'reho-e08-v1'
    d=read(prev/'state.json')
    if not handoff(d,(prev/'ready.json').exists()):return False
    return read(prev/'ready.json')==[digest(prev/k) for k in ('paths.bin','report.json')]

def main():
    parser=argparse.ArgumentParser()
    mode=parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--after-e08',action='store_true')
    mode.add_argument('--probe',action='store_true')
    args=parser.parse_args()
    lock=open('driver.lock','a')
    fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
    manifest=read('manifest.json')
    assert all(digest(k)==h for k,h in manifest.items())
    checksum=digest('manifest.json')
    d=read('state.json') if P('state.json').exists() else dict(
        manifest=checksum,status='WAIT_E08',done=[],steps={},pilots={},failures=0,seconds=[0.,0.])
    assert d['manifest']==checksum
    def event(status,**info):
        d.update(status=status,at=time.time())
        save('state.json',d)
        print(json.dumps(dict(utc=stamp(d['at']),status=status,done=len(d['done']),**info)),flush=True)
    if not args.probe:
        if d['status'] in ('SCORED','INSUFFICIENT','FAILED'):return
        while not eligible():
            prev=read(P.home()/'reho-e08-v1/state.json')
            if prev['status'] in ('FAILED','INSUFFICIENT') or time.time()>prev['stop']+1800:
                event('INSUFFICIENT',reason='no E08 handoff')
                return
            event('WAIT_E08',e08_status=prev['status'],e08_done=len(prev['done']))
            time.sleep(45)
        if 'start' not in d:
            now=time.time()
            d.update(start=now,stop=now+spec['hours']*3600,utc_start=stamp(now),utc_deadline=stamp(now+spec['hours']*3600))
            event('HANDOFF')
    ray.init(address='auto',namespace='reho-e09',logging_level=logging.ERROR,log_to_driver=False)
    nodes=[n['NodeID'] for n in ray.nodes() if n['Alive'] and n['Resources'].get('GPU')==1]
    head=ray.get_runtime_context().get_node_id()
    assert len(nodes)==2 and head in nodes
    slots=[head,next(n for n in nodes if n!=head)]
    def submit(s,task=None,cfg=None,cut=0):
        return ray.remote(num_gpus=int(bool(task)),num_cpus=1,max_calls=1,max_retries=0)(worker).options(
            scheduling_strategy=Affinity(slots[s],soft=False)).remote(s,task,cfg,cut,manifest)
    def probe():
        return ray.get([submit(s) for s in range(2)],timeout=38)
    if args.probe:
        print(json.dumps(dict(handoff=eligible(),probe=probe())))
        return
    d.update(job=str(ray.get_runtime_context().get_job_id()),nodes=slots)
    event('INIT',job=d['job'],deadline=d['utc_deadline'])
    last_hour=-1
    while len(d['done'])<80:
        now=time.time()
        if now>d['stop']-60:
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
            if any(x['busy'] for x in checks) or cut!=window(time.time(),d['stop']) or cut-time.time()<60:
                event('HOLD_BUSY')
                time.sleep(15)
                continue
            pilot=len(d['pilots'])<8
            if not pilot:
                cfg=freeze(d['pilots'],checksum)
                if P('freeze.json').exists():assert read('freeze.json')==cfg
                else:save('freeze.json',cfg)
            jobs={}
            for s in range(2):
                pending=([f'p{i}' for i in range(4) if f'{s}:p{i}' not in d['pilots']] if pilot else
                         [t for t in queue(s) if t not in d['done']])
                if pending:jobs[s]=','.join(pending[:5])
            event('PILOT' if pilot else 'RUNNING',jobs=jobs,cut=cut)
            tag={'manifest':checksum,'freeze':None if pilot else digest('freeze.json')}
            refs={s:submit(s,t,tag,cut) for s,t in jobs.items()}
            errors=[]
            for s,ref in refs.items():
                try:
                    r=ray.get(ref,timeout=max(8,cut+15-time.time()))
                    files=r.pop('files',{})
                    with open('receipts.jsonl','a') as f:f.write(json.dumps(r)+'\n')
                    d['seconds'][s]+=r['end']-r['at']
                    if r['status']=='FAIL':raise RuntimeError(r['error'])
                    for a in r.get('result',[]):
                        t=a['task']
                        assert t in jobs[s].split(',')
                        if pilot:
                            d['pilots'][f'{s}:{t}']=a
                        else:
                            assert a['start']>=d['steps'].get(t,0) and a['step']>=a['start']
                            d['steps'][t]=a['step']
                            save(t+'.curve.json',a['curve'])
                            if a['step']==a['total']:
                                for k in TEST:
                                    name=t+'_'+k+'.npz'
                                    b=files[name]
                                    tmp=P(name+'.tmp')
                                    tmp.write_bytes(b)
                                    tmp.replace(name)
                                assert t not in d['done']
                                d['done'].append(t)
                        save('state.json',d)
                except Exception:
                    errors.append(traceback.format_exc()[-1600:])
            if errors:raise RuntimeError(errors)
            d['failures']=0
            event('SAVED',steps=sum(d['steps'].values()),seconds=d['seconds'])
            time.sleep(2 if time.time()+80<cut else max(2,cut-time.time()))
        except Exception:
            d['failures']+=1
            event('ERROR',trace=traceback.format_exc()[-2400:])
            time.sleep(20)
    assert sorted(d['done'])==sorted(TASKS)
    event('TRAINED')
    ray.shutdown()
    subprocess.run([sys.executable,'-B','score.py'],check=True)
    event('SCORED')
if __name__=='__main__':main()
