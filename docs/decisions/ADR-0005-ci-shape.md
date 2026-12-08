# ADR-0005: CI shape and tool provisioning

> **Status**: Accepted
> **Date**: 2026-11-02

## Context

licvet ships for linux amd64/arm64, windows amd64/arm64 and darwin arm64, and its
own behavior on Windows (glob expansion, path separators, line endings) is part of
the product.

## Decision

- A `native` job runs `make test`, `make build`, `make license-check` and
  `make test-standalone-binary` on a native runner for each of the five targets,
  after asserting the runner's OS and architecture match the matrix target.
- A `platforms` job aggregates the matrix into one stable required check.
- A `quality` job runs `make fmt-check`, `make tidy-check`, `make lint`,
  `make lint-cross-os`, `make validate-schemas` and `make license-audit`.
  Formatting is checked, never written, in CI; `make fmt` writes locally.
- An `attribution` workflow checks that the pull request body ends with the
  attribution footer (`.github/workflows/attribution.yml`).
- A `dependency-security` workflow runs the dependency policy and vulnerability
  gate on pull requests, pushes to `main` and a daily schedule
  (`.github/workflows/dependency-security.yml`).
- Tools are fetched with sfetch (`setup-sfetch` pins sfetch and goneat exactly);
  Go-based tools are pinned to exact versions in `.goneat/tools.yaml`.
- Actions are pinned by commit. The runner image is pinned by digest.
- Every step calls a make target; the repository contains no shell scripts other than the generated git hooks in `.goneat/hooks/`.
- The public-surface scan (`make surface-scan`) uses a catalog outside the
  repository and never runs in CI.

## Consequences

- Required checks are `quality`, `platforms`, `attribution` and the five
  `native (<target>)` checks; see `docs/development/ci.md`.
