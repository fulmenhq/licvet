# ADR-0001: Per-license coverage floors

> **Status**: Accepted
> **Date**: 2026-11-02

## Context

licensecheck reports what percentage of a file is matched license text. One
global floor cannot suit every license. The Apache-2.0 text is about 10 KB, so a
floor of 98% would let roughly 200 bytes of appended text pass; MIT is about
1 KB and its copyright line is a legitimate part of the file that the corpus text
does not contain, so MIT files score slightly under 100%.

## Decision

- Built-in floors: Apache-2.0 = 100, CC0-1.0 = 100, MIT = 98.
- `--min` (default 98) is the floor for any license without a per-license floor.
- `--min-for SPDX=pct` sets a floor for one license, is repeatable, and always wins.
- Giving `--min` explicitly replaces the built-in floors, so that `--min 98` means
  98 for every license that has no `--min-for` entry.

## Consequences

- Apache-2.0 and CC0-1.0 files must match exactly (whitespace-insensitive).
- Floors are visible in the JSON report (`min`, `floors`, per-file `floor_pct`).
- A caller who wants a uniform floor passes `--min`; one who wants stricter MIT
  passes `--min-for MIT=100`.
