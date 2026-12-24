---
name: GPT-OSS Task
about: Write a task for GPT-OSS; A10 will convert it to a board task and run auto_claim/KTB.
title: "[GPT-OSS] "
labels: gpt-oss
assignees: ''
---

## Objective

<!-- One concrete objective. Do not include live keys, orders, or live mutations. -->

## Acceptance

<!-- Concrete tests/behaviors that must be true. KTB will run go test ./... and go vet ./.... -->

## Allowed files

- platform/core/strategy/example.go
- platform/core/strategy/example_test.go

## Dependencies

- none

## Program

go_runtime

## System

strategy
