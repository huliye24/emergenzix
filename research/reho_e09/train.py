"""Time-bounded worker. Only reads the sealed inputs after completing adaptation."""
import hashlib,json,os,sys,time,tempfile
from pathlib import Path as P
import torch
from torch import nn
import numpy as np
from worlds import load
from design import P as spec,TEST,size,coords
torch.set_num_threads(1)
BATCH=128

def atomic(path,fn):
    p=P(str(path)+'.tmp')
    with p.open('wb') as f:
        fn(f)
        f.flush()
        os.fsync(f.fileno())
    p.replace(path)

class Reho(nn.Module):
    def __init__(self,w):
        super().__init__()
        self.patch=nn.Linear(8,w)
        self.pos=nn.Parameter(torch.randn(1,16,w)*.02)
        self.enc=nn.Sequential(*[nn.TransformerEncoderLayer(w,w//64,4*w,0,'gelu',batch_first=True,norm_first=True)
                                 for _ in range(9)])
        self.out=nn.Sequential(nn.LayerNorm(w),nn.Linear(w,194))
    def forward(self,x):
        a=self.enc(self.patch(x.reshape(-1,16,8))+self.pos)
        out=self.out(a[:,-1]).float()
        return out[:,:2],out[:,2:34],.01+nn.functional.softplus(out[:,34:66]),out[:,66:].reshape(-1,4,32)*.5

def draw(output,m):
    _,mu,sd,w=output
    r=torch.randn(len(mu),m,36,device=mu.device)
    return mu[:,None]+sd[:,None]*r[:,:,4:]+r[:,:,:4]@w

def batch(k,device):
    d=load(k)
    return torch.tensor(np.column_stack([d['x'],d['state'],d['change']]),device=device)

def loss(model,x):
    with torch.autocast('cuda',dtype=torch.bfloat16,enabled=x.is_cuda):
        out=model(x[:,:128])
    a,b=draw(out,8).chunk(2,1)
    norm=lambda z:torch.linalg.vector_norm(z,dim=-1).mean()
    es=(norm(a-x[:,None,128:160])+norm(b-x[:,None,128:160])-norm(a-b))*.5
    return es/32**.5+nn.functional.binary_cross_entropy_with_logits(out[0],x[:,160:])

def rng(seed,phase,step):
    torch.manual_seed(10000000*seed+1000000*phase+step)

@torch.no_grad()
def infer(model,seed,task,device):
    model.eval()
    def logits(k):
        a=batch(k,device)
        return model(a[:,:128])[0],a[:,160:]
    z,label=logits('cal')
    temp=torch.tensor([.5,.75,1.,1.5,2.,3.],device=device)[:,None,None]
    bce=nn.functional.binary_cross_entropy_with_logits
    T=temp[:,0,0][bce(z/temp,label.expand(len(temp),-1,-1),reduction='none').mean(1).argmin(0)]
    for j,k in enumerate(TEST):
        rng(seed,4,j)
        data=load(k)
        out=model(torch.tensor(data['x'][:,:128],device=device))
        pr=torch.sigmoid(out[0]/T).cpu().numpy()
        paths=draw(out,32).cpu().numpy()
        assert np.isfinite(paths).all() and np.isfinite(pr).all()
        atomic(task+'_'+k+'.npz',lambda f:np.savez(f,uid=data['uid'],paths=paths,state=pr[:,0],
                                                    change=pr[:,1],temperature=T.cpu().numpy()))

def work(task,cfg,until,device='cuda'):
    pilot=task.startswith('p')
    m,d,si=(int(task[1]),0,0) if pilot else coords(task)
    w=spec['width'][m]
    if device=='cuda':
        assert 'A10' in torch.cuda.get_device_name() and torch.cuda.is_bf16_supported()
        torch.backends.cuda.matmul.allow_tf32=True
    seed=42 if pilot else spec['seeds'][si]
    rng(seed,0,0)
    model=Reho(w).to(device)
    params=sum(p.numel() for p in model.parameters())
    assert params==size(w)
    pre=spec['probe_steps'] if pilot else (spec['pre'] if d else 0)
    total=pre+(0 if pilot else spec['adapt'])
    opt=lambda lr:torch.optim.AdamW(model.parameters(),lr=lr,fused=device=='cuda')
    optimizer=opt(.00012)
    ck=P(task+'.pt')
    step=0
    curve=[]
    signature=hashlib.sha256(json.dumps(cfg,sort_keys=True).encode()).hexdigest()
    if not pilot and ck.exists():
        saved=torch.load(ck,map_location='cpu',weights_only=True)
        assert saved['signature']==signature and saved['task']==task
        model.load_state_dict(saved['model'])
        if saved['step']<total:optimizer.load_state_dict(saved['optimizer'])
        step=saved['step']
        curve=saved['curve']
        del saved
    start=step
    parts= ['pilot'] if pilot else ((['wave','other'] if d else [])+['adapt','valid'])
    data={k:batch(k,device) for k in parts}
    def sync():
        if device=='cuda':torch.cuda.synchronize()
    sync()
    t=time.time()
    tick=t
    pool=spec['data'][d]//2
    epoch=-1
    while step<total and time.time()<until-12:
        if step==pre:optimizer=opt(.000045)
        adapt=step>=pre
        rng(seed,int(adapt)+1,step-pre if adapt else step)
        keys=['pilot'] if pilot else (['adapt'] if adapt else parts[:-2])
        if not pilot and not adapt:
            ep,offset=divmod(step*64,pool)
            if ep!=epoch:
                # Independent generators keep minibatches invariant to width and resume.
                epoch=ep
                g=torch.Generator(device=device).manual_seed(seed*100000+ep)
                order=[torch.randperm(pool,generator=g,device=device) for _ in keys]
            x=torch.cat([data[k][ix[offset:offset+64]] for k,ix in zip(keys,order)])
        else:
            x=data[keys[0]][torch.randint(len(data[keys[0]]),(BATCH,),device=device)]
        optimizer.zero_grad(set_to_none=True)
        l=loss(model,x)
        l.backward()
        nn.utils.clip_grad_norm_(model.parameters(),1.,error_if_nonfinite=True)
        optimizer.step()
        step+=1
        if step==5 and pilot:
            sync()
            tick=time.time()
        if step==1 or step%256==0 or step==pre or step==total or (adapt and (step-pre) in (1,25,50,100,200,400)):
            val=None
            if adapt and not pilot:
                with torch.no_grad():
                    rng(seed,3,step-pre)
                    val=float(loss(model,data['valid']))
            curve.append([step,step-pre if adapt else 0,float(l.detach()),val])
    sync()
    elapsed=time.time()-t
    throughput=(step-5)*BATCH/max(time.time()-tick,.001) if pilot else (step-start)*BATCH/max(elapsed,.001)
    if pilot:
        assert step==total and step>5
    else:
        if step==total and start<total:
            infer(model,seed,task,device)
        if step>start:
            record=dict(task=task,model=model.state_dict(),optimizer=optimizer.state_dict() if step<total else None,
                        signature=signature,step=step,curve=curve)
            atomic(ck,lambda f:torch.save(record,f))
    sync()
    return dict(task=task,start=start,step=step,total=total,parameters=params,curve=curve,
                compute_s=elapsed,samples_s=throughput,peak_mib=torch.cuda.max_memory_allocated()/2**20 if device=='cuda' else 0,
                reserved_mib=torch.cuda.max_memory_reserved()/2**20 if device=='cuda' else 0,
                ckpt_sha256=hashlib.file_digest(ck.open('rb'),'sha256').hexdigest() if not pilot else None)
if __name__=='__main__':
    results=[]
    limit=float(sys.argv[3])
    for task in sys.argv[1].split(','):
        if time.time()>limit-35:break
        torch.cuda.init()
        torch.cuda.reset_peak_memory_stats()
        row=work(task,json.loads(sys.argv[2]),limit)
        assert row['reserved_mib']<spec['reserved_mib']
        results.append(row)
        torch.cuda.empty_cache()
        if row['step']!=row['total']:break
    print(json.dumps(results,allow_nan=False))
