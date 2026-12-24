# T317 · S3 Data Archive (Two Targets)

Status: task batch, 2026-12-24. No live authority, no secret in repo.

## Known facts

- AWS account: `382309211832`
- Region: `cn-northwest-1`
- Existing private research bucket:
  `emergenzix-research-382309211832-cn-northwest-1-an`
- A second S3 target/bucket is owner-supplied; do not guess its name or create it automatically.
- Existing S3 docs: ADR-004, DATA_LAKE_* acceptance, TRACE_15M_COLLECTION_V1,
  RESEARCH_COMPUTE_PIPELINE_20261103.
- Local SSO profile is `moodify-ingestion`; credentials are not committed or
  injected into research tasks.

## Cards

```text
T317.1  dual-target registry + read-only credential boundary     ready
T317.2  dataset inventory + forbidden uploads                   backlog
T317.3  content-addressed upload plan + idempotent manifest      backlog
T317.4  historical/KHS market-data archive                      backlog
T317.5  KRA/KTB/Paper evidence and strategy archive             backlog
T317.6  read-back verification + restore drill                  backlog
T317.7  incremental sync + quota + owner digest                 backlog
T317.8  access/encryption/lifecycle/security audit               backlog
```

## Target contract

Each target is identified by an owner-provided environment/config reference:

```text
target_id: primary | archive
bucket
region
prefix
mode: research | archive
credential_ref: env or instance-role name only
```

No access key, secret key, session token, or private endpoint credential may be
committed, logged, or passed in task text. `primary` may use the existing
research bucket; `archive` requires owner confirmation of the second bucket.

## Data boundary

Allowed: public market data, KRA theory/strategy catalog and evolution records,
KTB verification reports, Paper research reports, sanitized evidence.

Forbidden: live keys/account credentials, order intent, unredacted logs,
private account state not approved for research, or anything with live order
authority.

## Flow

```text
inventory -> classify -> content hash -> upload plan -> target bucket
          -> read-back/restore verify -> manifest published
          -> incremental sync + owner digest
```

Fail closed on missing target, wrong bucket, hash mismatch, incomplete
partition, secret/forbidden class, quota stop or unknown state. Never delete
source or bucket objects automatically.
