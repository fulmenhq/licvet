# ADR-0006: Output streams

> **Status**: Accepted
> **Date**: 2026-11-03

## Context

[ADR-0003](./ADR-0003-exit-codes-and-streams.md) fixed the exit codes and
assigned results to stdout and diagnostics to stderr. Callers that pipe or parse
licvet output need the stream contract stated on its own, including the two
flags that end the process before any check runs.

## Decision

- stdout carries structured output and the human report: the `licvet/v1` JSON
  document under `--json`, or the text report otherwise.
- stderr carries logs and diagnostics: usage errors, write failures and per-file
  read errors repeated alongside a JSON report.
- `--help` and `--version` print to stdout. Both end the process with exit 0
  before any check runs. They are requested output rather than diagnostics, so
  they stay on stdout.
- Exit codes are unchanged; see
  [ADR-0003](./ADR-0003-exit-codes-and-streams.md).
- Nothing writes logs to stdout. A new log or diagnostic line goes to stderr.

## Consequences

- `licvet --json ... > report.json` yields a parseable document regardless of
  what is written to stderr.
- `licvet --version` and `licvet --help` can be captured from stdout.
- A change that adds a message to stdout outside the report needs a decision
  record.
