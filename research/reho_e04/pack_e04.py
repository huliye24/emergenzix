"""Create and read back the full evidence archive. Keep NPZ arrays byte-exact."""
from pathlib import Path as P
import hashlib,zipfile,json,subprocess
def sha(f):return hashlib.file_digest(f,'sha256').hexdigest()
dest=P("outputs/E04-20270104/Reho_E04_Evidence_v0.1.zip")
assert not dest.exists()
git=subprocess.check_output(['git','ls-files','-z']).decode().strip('\0').split('\0')
paths=set(map(P,git))
for name in ['results','khs','ktb','validation','smoke','figures_matlab']:
    paths.update(f for f in P(name).rglob('*') if f.is_file())
paths.update([P('../reho_e03/run_e03.py'),P('../reho_e03/freeze_manifest.json')])
doc={}
with zipfile.ZipFile(dest,'x',compression=zipfile.ZIP_STORED) as pack:
    for f in sorted(paths):
        k=f.resolve().relative_to(P('..').resolve()).as_posix()
        assert f.is_file() and not f.is_symlink() and not k.endswith('.zip')
        with f.open('rb') as fd:doc['research/'+k]=sha(fd)
        pack.write(f,'research/'+k)
    for name in ['valid','sealed']:
        for f,h in json.loads(P('results/'+name+'_files.json').read_bytes()).items():
            assert doc['research/reho_e04/'+f]==h
    pack.writestr('SHA256SUMS.json',json.dumps(doc,indent=2,ensure_ascii=False))
with zipfile.ZipFile(dest) as z:
    assert len(z.namelist())==len(doc)+1 and len([n for n in doc if n.endswith('-paths.npz')])==24
    for n,h in doc.items():
        with z.open(n) as inp:assert sha(inp)==h
with dest.open('rb') as fd:h=sha(fd)
dest.with_suffix('.zip.sha256').write_text(h+'  '+dest.name+'\n')
print(len(doc),dest.stat().st_size,h)
