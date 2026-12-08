# ADR-0007: Runners for fork pull requests

> **Status**: Accepted
> **Date**: 2026-11-03

## Context

The `native (linux-arm64)` and `native (windows-arm64)` jobs run on
organization-hosted runners (`ubuntu-latest-arm64-s`, `windows-latest-arm64-s`).
Pull requests from forks cannot use those runners, so the two arm64 jobs do not
run for them. See [ADR-0005](./ADR-0005-ci-shape.md) for the CI shape.

## Decision

- Changes from forks are not given CI exceptions: no fallback runners, no
  skipped or emulated arm64 jobs, no relaxed required checks.
- A maintainer validates an external change on the arm64 platforms before the
  change is approved.

## Consequences

- The required checks keep the same meaning for every pull request.
- Approval of an external change waits on maintainer validation of the arm64
  platforms.
