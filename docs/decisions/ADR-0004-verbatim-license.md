# ADR-0004: Verbatim LICENSE; notices in NOTICE

> **Status**: Accepted
> **Date**: 2026-11-02

## Context

A `LICENSE` file that carries trademark or governance text after the license
text no longer matches the standard text: appended paragraphs of that size drop
coverage far below any sensible floor. licvet checks this repository's own
`LICENSE`, so the repository must satisfy its own rule.

## Decision

- `LICENSE` is the verbatim MIT text with the copyright line.
- Trademark, governance and third-party notices live in `NOTICE`, which licvet
  never scans.
- A test (`TestRepositoryLicense` in `internal/check` and `internal/cli`) and the
  `license-check` make target verify the repository's own `LICENSE` on every run.

## Consequences

- Adding text to `LICENSE` fails the build.
