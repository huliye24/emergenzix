# T316 · Autonomous Operations and Owner Release

Status: task batch, 2026-12-24. Goal: move the owner out of repetitive tasks
while keeping live, owner decisions and real exceptions manual.

## Automation ladder

```text
current: auto_claim + GPT-OSS + KTB + bounded repair
next:    auto review -> auto merge (research only) -> queue self-heal
then:    daily/weekly operations timers -> owner exception inbox
then:    adaptive worker concurrency -> weekly scorecard and kill switch
forever: live promotion / live orders / strategy owner approval = manual
```

## Cards

```text
T316.1 repair queue productionization and quarantine     ready
T316.2 automatic review of reported cards                backlog
T316.3 automatic merge of research branches               backlog
T316.4 queue self-heal, dependency unblock, stale claims  backlog
T316.5 install daily/weekly operations timers             ready
T316.6 owner exception inbox                               backlog
T316.7 adaptive worker concurrency                        backlog
T316.8 owner weekly report, stop switch and exit path     backlog
```

## Boundaries

- No live API/order/promotion, no external notification in tests, no automatic
  owner approval.
- Auto-merge is research-main only, KTB-bound, conflict-free and auditable.
- Repair max 2 and quarantine are preserved.
- Owner can disable any automation through an explicit stop switch and review
  the immutable weekly report.
