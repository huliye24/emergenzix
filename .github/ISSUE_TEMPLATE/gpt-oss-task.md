---
name: GPT-OSS Task
about: Create a precise task for the A10 GPT-OSS issue queue.
title: "[GPT-OSS] "
labels: gpt-oss
assignees: ''
---

<!--
Task-writing guidance (leave this note before the first section).
- One concrete objective. Do not include live keys, accounts, orders, or shell commands.
- Concrete behaviors and tests. KTB will run go test -count=1 ./... and go vet ./....
- Required. Every path must be under platform/core/ and should include the implementation + test file.
- Existing board IDs only, or none. Unknown IDs are rejected.
- strategy | historical | paper | feature/state64 | domain | risk | ktb
Replace the example paths and acceptance checklist with the actual task.
-->

## Objective

## Acceptance

- [ ] Normal path
- [ ] Failure path / safety boundary

## Allowed files

- platform/core/strategy/example.go
- platform/core/strategy/example_test.go

## Dependencies

- none

## Program

go_runtime

## System

strategy

## Safety notes

- This issue will become board task T900.<issue number>.
- Current pipeline uses label `gpt-oss` or title prefix `[GPT-OSS]`; it does not use `agent:ready` yet.
- KTB must pass; completion is `reported`, not automatic merge or done.
- No live keys, no live services, no order placement, no live promotion.
