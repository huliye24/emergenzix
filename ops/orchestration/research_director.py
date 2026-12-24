"""Read-only GitHub decisions. Priority cannot grant eligibility or approval."""
import json, os, re, time
from pathlib import Path
from datetime import datetime, timezone
from collections import Counter

TTL = 600
REPAIR_STREAK = 3
MAX_READY = 4
INTERVAL = 3600
PRIORITY = "emx:priority"

def save(path, data):
    temp = path.with_name(path.name + ".tmp." + str(os.getpid()))
    temp.write_text(json.dumps(data, sort_keys=True, indent=2) + "\n")
    temp.replace(path)

def read(path):
    try:
        return json.loads(path.read_bytes())
    except (ValueError, OSError):
        return {}

def current(work):
    p = read(work / "github/director.json")
    if p.get("schema") == 1 and 0 <= time.time() - p.get("at", 0) <= TTL:
        return p
    return {}

def trusted(row, repo):
    return ((row.get("user") or {}).get("login") == repo.split("/")[0]
            or row.get("author_association") in {"OWNER", "MEMBER", "COLLABORATOR"})

def plan(board, issues, prs, repo, reports, previous, stamp):
    cards = {t["github_issue"]: t for t in board["tasks"] if t.get("github_task")}
    open_items = {i["number"]: i for i in issues if trusted(i, repo)}
    active = {n:t for n,t in cards.items() if n in open_items and t["id"] == "T900."+str(n)}
    held, review = {}, {}
    for row in prs:
        n, head, base = row["number"],row["head"]["sha"],row["base"]["sha"]
        if not (re.fullmatch("[0-9a-f]{40}", head) and re.fullmatch("[0-9a-f]{40}",base)):
            raise ValueError("invalid revision")
        info = review[str(n)] = dict(head=head,base=base,state="review_required")
        if not trusted(row, repo) or (row["head"].get("repo") or {}).get("full_name") != repo:
            continue
        if n==137:
            ops=read(reports/"full-pr137.json")
            if (ops.get("head")==head and ops.get("base")==base and ops.get("pr")==137
                and ops.get("returncode")==0 and ops.get("ktb_passed") is True
                and ops.get("independent_acceptance") is False and ops.get("tests")==11
                and ops.get("paths")==["ops/orchestration/github_issue_sync.py","ops/orchestration/test_github_issue_sync.py"]
                and re.fullmatch("[0-9a-f]{40}",ops.get("tree",""))
                and re.fullmatch("[0-9a-f]{64}",ops.get("archive_sha256",""))):
                info.update(state="offline_tests_passed_review_required",tree=ops["tree"],tests=11)
            continue
        links = set(map(int, re.findall(r"#([1-9][0-9]{0,8})\b",row["title"])))
        linked = [active[k] for k in sorted(links) if k in active]
        if len(linked) != 1:
            continue
        t = linked[0]
        info.update(task=t["id"], state="ktb_required")
        result = read(reports / ("full-pr%d.json" % n))
        if (result.get("head")==head and result.get("base")==base and result.get("pr")==n
            and result.get("id")==t["id"] and result.get("ktb_passed") is True
            and result.get("returncode")==0 and result.get("independent_acceptance") is False
            and set(result.get("paths",[])) == set(t["allowed_files"]) and t["allowed_files"]
            and re.fullmatch("[0-9a-f]{40}",result.get("tree",""))
            and re.fullmatch("[0-9a-f]{64}",result.get("archive_sha256",""))):
            info.update(state="ktb_passed_review_required", tree=result["tree"])
        held[t["id"]] = dict(pr=n,**info)
    counts = Counter(t["status"] for t in active.values())
    flagged = [t for n,t in active.items() if t["status"] in ("needs_fix","ready","backlog")
               and any(x["name"]==PRIORITY for x in open_items[n].get("labels",[])) and t["id"] not in held]
    priority = [t["id"] for t in sorted(flagged,key=lambda t:(t["status"]!="needs_fix",t["github_issue"]))[:3]]
    pending = sorted(n for n in open_items if n not in cards)
    reasons = []
    if counts["needs_fix"]: reasons.append("failed_originals")
    if review: reasons.append("review_queue")
    if sum(counts[s] for s in ("running","ready","backlog","reported")) >= MAX_READY: reasons.append("existing_work")
    if any(t.get("status")=="needs_fix" and t.get("priority")=="P0" and not t.get("v1_hold")
           and not t.get("github_task") for t in board["tasks"]): reasons.append("local_p0")
    admitted = max((datetime.fromisoformat(t["created_at"]).timestamp() for t in cards.values() if t.get("created_at")), default=0)
    if stamp-admitted < INTERVAL: reasons.append("hourly_limit")
    since = previous.get("since",stamp) if 0<=stamp-previous.get("at",0)<=TTL else stamp
    return dict(schema=1, at=stamp, since=since, observed_seconds=int(stamp-since),
        utc=datetime.fromtimestamp(stamp,timezone.utc).isoformat(), counts=dict(counts),
        active=sorted(t["id"] for t in active.values()), priority=priority, prs=review, holds=held,
        pending=pending, freeze=reasons, admit=pending[:1] if not reasons else [],
        allow_live=False,auto_merge=False)

def publish(work,board,issues,all_items,api,repo):
    root=work/"github"
    existing=read(root/"director.json")
    prs=[]
    if any(i.get("pull_request") for i in all_items):
        for page in range(1,11):
            batch=api("GET",f"/repos/{repo}/pulls?state=open&per_page=100&page={page}")[1]
            if not isinstance(batch,list):raise ValueError("incomplete PR page")
            prs.extend(batch)
            if len(batch)<100:break
        else:raise ValueError("PR page limit")
    if {i["number"] for i in all_items if i.get("pull_request")} != {p["number"] for p in prs}:
        raise ValueError("PR set changed during scan")
    plan_data=plan(board, issues, prs, repo, root/"pr-receipts",existing,time.time())
    root.mkdir(parents=True, exist_ok=True)
    # Keep review-only and PR-linked priorities visible, never auto-enrol them.
    marked=sorted(i["number"] for i in all_items if not i.get("pull_request") and trusted(i,repo)
                  and any(x["name"]==PRIORITY for x in i.get("labels",[])))
    plan_data["marked"]=marked
    plan_data["priority_review_only"]=[n for n in marked if "T900."+str(n) not in plan_data["priority"]]
    plan_data["running"]=[t["id"] for t in board["tasks"] if t.get("status")=="running" and t.get("claimed_at") and t.get("claim_id")]
    plan_data["latest_reports"]=sorted([[t["reported_at"],t["id"],t["status"]] for t in board["tasks"]
                                     if t.get("reported_at") and t.get("status") in ("reported","needs_fix")],reverse=True)[:3]
    save(root/"review-holds.json",{"tasks":plan_data["holds"]})
    save(root/"director.json",plan_data)
    with (root/"director-history.jsonl").open("a") as out:
        compact={k:plan_data[k] for k in ("utc","observed_seconds","counts","priority","marked","running","latest_reports","freeze","admit")}
        compact["review"]=dict(Counter(r["state"] for r in plan_data["prs"].values()))
        out.write(json.dumps(compact)+"\n")
    return plan_data

def permitted(task, p):
    if task.get("v1_hold") or task.get("owner_one_time") or task.get("owner_retry_authorizations"):
        return False
    if task.get("system") in {"live","owner","operations"}:return False
    if not task.get("github_task"):return True
    return task["id"] in p.get("active",[]) and task["id"] not in p.get("holds",{})

def prefer_repairs(state, plan_data, next_task):
    if next_task is None:return False
    return state.get("repair_streak",0)<REPAIR_STREAK or next_task["id"] in plan_data.get("priority",[])

def note_return(work,receipt,digest,task):
    """Local trace for independently matched, returned repair attempts only."""
    if (receipt.get("provenance")!="matched_ktb_commands" or
        receipt.get("repair_attempt") not in (1,2) or
        not re.fullmatch(r"T900[.]\d+",task.get("id","")) or
        receipt.get("task_id")!=task["id"] or
        not task.get("claim_id") or receipt.get("claim_attempt_id")!=task["claim_id"] or
        not re.fullmatch("[0-9a-f]{40}",receipt.get("tested_tree","")) or
        not re.fullmatch("[0-9a-f]{64}",digest)):
        return
    root=work/"github"/"returned-repairs"
    root.mkdir(parents=True,exist_ok=True)
    dest=root/(digest+".json")
    if not dest.exists():
        save(dest,dict(receipt=receipt,reported_at=task.get("reported_at"),
                       returned_utc=datetime.now(timezone.utc).isoformat(),independent_acceptance=False))
