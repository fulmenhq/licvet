# ADR-0002: Expected-license identity check

> **Status**: Accepted
> **Date**: 2026-11-02

## Context

Coverage alone proves a file is some recognized license, not the right one. A
`LICENSE-APACHE` that contains MIT text scores a full pass on coverage.

## Decision

- Each file has an expected SPDX identifier: `--expect` if given, else inferred
  from the file name (`LICENSE-MIT` -> MIT, `LICENSE-APACHE` -> Apache-2.0,
  `LICENSE-CC0` -> CC0-1.0; any case; `-`, `_` or `.` separators; an optional
  `.txt`/`.md` extension).
- With an expectation, the file must contain that license and no other. A file
  carrying two licenses fails when one is expected.
- Without an expectation, any recognized license passes and all detected
  identifiers are reported, largest span first.
- Matches that are URL references to a license are not license text.

## Consequences

- A dual-license text belongs in two files (`LICENSE-MIT`, `LICENSE-APACHE`),
  each checked on its own.
- `--expect` applies to every file in the run; mixed sets rely on inference.
