"""One-time, reversible E08-only J3 action, run on the two endpoints."""
from pathlib import Path as P
import os,shutil,sys
p=P('/opt/jl-cloud/bridge.py')
backup=p.with_name('bridge.py.before-e08')
dest=p.with_name('e08.py')
anchor=" doc=json.loads(z)\n"
insert=""" if type(doc) is list and doc[:1]==['E08'] and role in (0,4,6):
  response=runpy.run_path('/opt/jl-cloud/e08.py')['channel'](role,doc)
  sys.stdout.buffer.write(raw(response))
  return
"""
if sys.argv[1:]==['rollback']:
    assert p.read_text()==backup.read_text().replace(anchor,anchor+insert)
    shutil.copy2(backup,p.with_name('bridge.rollback'))
    os.replace(p.with_name('bridge.rollback'),p)
elif not sys.argv[1:]:
    src=p.read_text()
    assert src.count(anchor)==1 and not backup.exists() and not dest.exists()
    new=src.replace(anchor,anchor+insert)
    compile(new,str(p),'exec')
    compile(P('channel.py').read_bytes(),str(dest),'exec')
    shutil.copy2(p,backup)
    dest.write_bytes(P('channel.py').read_bytes())
    dest.chmod(0o644)
    tmp=p.with_name('bridge.e08')
    tmp.write_text(new)
    tmp.chmod(0o644)
    os.replace(tmp,p)
    print(backup)
else:raise SystemExit(64)
