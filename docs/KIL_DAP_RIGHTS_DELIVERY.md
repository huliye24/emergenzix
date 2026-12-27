# KIL-DAP v0 DA09: Asset Rights Boundaries and Deliverable Product Specification

Status: v0 rights template and publication gate, 2026-12-27. This is a release
audit tool and synthetic sample policy, not a commercial promise or legal
certification.

## 1. Asset scopes

```text
private_master         owner-only source of truth; never public by default
internal_research      internal use under verified rights/contracts
licensable_derivative  derivative only if rights + license + approval permit it
public_sample          sanitized synthetic or explicitly cleared sample
```

`ops/kil_dap/publish_gate.py` evaluates requested scope plus rights, license,
PII, derivative permission, public-sample clearance and explicit owner approval
reference. Unknown rights or missing approval => HOLD; PII/denied => DENY.
Synthetic data is not treated as real licensed data.

## 2. Rights checklist template

Use `rights_template(asset_id)`; fill every `UNKNOWN` before requesting a
release. Required fields include owner, source reference, rights status,
license, derivative/public-sample permissions, PII flag, retention, approval
reference and notes.

A separate owner decision and verified source/legal review are required before
any real asset enters `public_sample` or `licensable_derivative`.

## 3. Synthetic sample and gate tests

`test_publish_gate.py` exercises:

- public sample without approval -> HOLD;
- verified routed public sample with approval -> ALLOW;
- unknown rights -> HOLD;
- PII -> DENY;
- derivative not allowed -> HOLD;
- private master with verified rights -> ALLOW;
- JSON-serializable rights template.

No real data or strategy parameters are published by this change.

## 4. Verification

```bash
python3 -m unittest ops/kil_dap/test_publish_gate.py
```
