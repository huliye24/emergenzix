"""Local receipt matching for the existing T900 issue pipeline."""
from datetime import datetime
import json, re, os, sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "workloop"))
try:
    from workloop import CORE_PLAN, history_commands_ok, ktb_plan
finally:
    sys.path.pop(0)


def load(path, cap=300000):
    if path.is_symlink() or path.stat().st_uid!=os.getuid() or path.stat().st_size>cap:
        raise ValueError('unexpected receipt')
    return json.loads(path.read_bytes())

def evidence(work, task, report, *, local_diagnostics=False):
    # Untrusted test texts stay local. Only the fixed projection is public.
    try:
        tid=task['id']
        if local_diagnostics and re.fullmatch(r'T[0-9]{1,4}\.[0-9]{1,5}',tid):pass
        elif not re.fullmatch(r'T900\.\d+',tid):return {},[]
        claim=report['claim']
        if (claim['claim_id']!=task['claim_id'] or report['task_id']!=tid or claim['task_id']!=tid
            or task['claimed_at']!=claim['claimed_at']):return {},[]
        start=datetime.fromisoformat(report['started_at'])
        finish=datetime.fromisoformat(report['finished_at'])
        if not datetime.fromisoformat(task['claimed_at'])<=start<=finish:return {},[]
        runs=re.findall(r'(?m)^\[.*?\] done status=\w+ artifacts=(/data/kairos-lab/workloop/runs/\d{8}T\d{6}Z-[0-9a-f]{8})(?: |$)',report['output_tail'])
        if len(runs)!=1:return {},[]
        folder=Path(runs[0])
        if folder.resolve()!=folder:return {},[]
        result=load(folder/'result.json',2000000)
        if result['run_id']!=folder.name or result['worktree']!=claim['worktree'] or claim['worktree']!=str(work/('v1-'+tid.lower())):return {},[]
        tests=(folder/'attempt-1.tests.log').read_text()
        if tests!=result['last_tests']:return {},[]
        plan = ktb_plan(tid, task.get("allowed_files", []))
        history = plan != CORE_PLAN
        if history:
            if not report.get("strict_claim"):
                return {}, []
            if not report["accepted"]:
                tests = tests.rstrip().removesuffix("\nUNVERIFIED: missing or failed history-worker checks")
        m=re.fullmatch(r'\s*\$ KTB '+re.escape(tid)+r'\nexit=(\d+)\n(\{[^\n]*\})\s*',tests)
        if not m:return {},[]
        ref=json.loads(m[2]);rid=ref['run_id']
        if not re.fullmatch(re.escape(tid)+r'-\d{8}T\d{6}Z-[0-9a-f]{8}',rid):return {},[]
        path=work/'reports'/'ktb-issue'/(rid+'.json')
        if not path.exists() and not report.get("strict_claim"):path=Path('/tmp')/(rid+'.json')
        r=load(path)
        if (r['task_id']!=tid or r['run_id']!=rid or r['commit']!=ref['commit'] or r['status']!=ref['status']
            or not start<=datetime.fromisoformat(r['created_at'])<=finish):return {},[]
        if report.get("strict_claim"):
            if r.get("claim_id") != task["claim_id"] or ref.get("claim_id") != task["claim_id"]:
                return {}, []
            if report.get("accepted") and (result.get("status") != "ACCEPTED" or
                    len(result["attempts"]) != 1 or result["attempts"][0]["builder_exit"] != 0
                    or result["attempts"][0]["changed"] is not True):
                return {}, []
        rows = r["commands"]
        if tuple(row["command"] for row in rows) != plan:
            return {}, []
        if any(type(c["exit_code"]) is not int or not 0 <= c["exit_code"] <= 255 for c in rows):
            return {}, []
        a, b = rows[:2]
        passed = all(c["exit_code"] == 0 for c in rows)
        if history:
            passed = passed and not r.get("test_truncated") and history_commands_ok(rows)
        if r["status"] != ("passed" if passed else "failed") or (m[1] == "0") != passed:
            return {}, []
        if history and report["accepted"] and not passed:
            return {}, []
        fields={'provenance':'matched_ktb_commands','ktb_go_test_exit':a['exit_code'],'ktb_go_vet_exit':b['exit_code']}
        if re.fullmatch('[0-9a-f]{40}',r['commit']):fields['tested_commit']=r['commit']
        if r.get('archive_sha256')==ref.get('archive_sha256') and re.fullmatch('[0-9a-f]{64}',r.get('archive_sha256','')):
            fields['tested_archive_sha256']=r['archive_sha256']
            if re.fullmatch('[0-9a-f]{40}',r.get('tested_tree','')) and r['tested_tree']==ref.get('tested_tree'):
                fields['tested_tree']=r['tested_tree']
                if isinstance(r.get('changed_files'),list) and r['changed_files'] and set(r['changed_files'])<=set(task['allowed_files']):fields['changed_files']=sorted(r['changed_files'])
        if history and passed:
            if not {"tested_commit", "tested_tree", "tested_archive_sha256", "changed_files"} <= fields.keys():
                return {}, []
            fields["ktb_history_verified"] = True
        if not r.get('test_truncated') and len(a['stdout'])<20000:
            fields['ktb_package_counts']={k:len(re.findall('(?m)^'+p+r'\s+github\.com/huliye24/emergenzix/',a['stdout'])) for k,p in [('ok','ok'),('fail','FAIL'),('no_tests',r'\?')]}
        hints=[]
        for c in (a,b):
            for line in (c['stderr']+'\n'+c['stdout']).splitlines():
                if re.match(r'^(?:[\w./-]+\.go:\d+|--- FAIL: Test\w+|    [\w.-]+\.go:\d+)',line) and not re.search(r'(?i)secret|credential|token|authorization|password|https?://|private.key|/home/|/data/',line):
                    hints.append(line[:230])
        at=result['attempts'][-1]
        if not report['accepted']:
            kind,detail='unknown','unclassified'
            if at['builder_exit']==124:kind,detail='timeout','builder_timeout'
            elif at['builder_exit']!=0:kind,detail='builder','builder_stopped'
            elif not at['changed']:kind,detail='no_change','no_delivery'
            elif history and not passed and not a['exit_code'] and not b['exit_code']:
                kind,detail='compile_or_test','history_unverified'
            elif a['exit_code'] or b['exit_code']:
                if '--- FAIL:' in a['stdout']:kind,detail='test','test_assertion'
                elif b['exit_code'] and not a['exit_code']:kind,detail='vet','go_vet_failed'
                else:kind,detail='compile_or_test','go_test_failed'
            fields.update(failure_class=kind,failure_detail_code=detail)
        return fields,list(dict.fromkeys(hints))[:6]
    except (KeyError, TypeError, AttributeError, IndexError, ValueError, OSError, RuntimeError):
        return {},[]
