# ADR-0003: Exit codes and output streams

> **Status**: Accepted
> **Date**: 2026-11-02

## Context

Callers (CI, scripts, agents) need to tell "the license text is wrong" from "the
tool could not read the file" from "the command was misused".

## Decision

| Code | Meaning                                                              |
| ---- | -------------------------------------------------------------------- |
| 0    | All files pass                                                       |
| 1    | At least one file failed a check                                     |
| 2    | Usage error: bad flag, no paths, a glob or directory matched nothing |
| 3    | At least one file could not be read; takes precedence over 1         |

- Results (text or JSON) go to stdout. Diagnostics and usage errors go to stderr.
- `--help` and `--version` are requested output and go to stdout with exit 0.
- A literal path that does not exist is an I/O error for that path, so a JSON
  report still carries it; a glob or directory that selects nothing is a usage
  error.
- Output is deterministic: sorted by path, forward-slash paths.
- No prompts and no TTY detection.
- This is a standalone-tool table, as in other standalone checkers. If licvet
  adopts the Fulmen foundry exit-code catalog, the nearest codes are:

  | licvet | Foundry                                                                |
  | ------ | ---------------------------------------------------------------------- |
  | 0      | 0 `EXIT_SUCCESS`                                                       |
  | 1      | 60 `EXIT_DATA_INVALID`                                                 |
  | 2      | 64 `EXIT_USAGE`                                                        |
  | 3      | 53 `EXIT_FILE_READ_ERROR`, 51 `EXIT_FILE_NOT_FOUND` for a missing path |

## Consequences

- The exit code is the only signal a script needs; `--json` adds per-file detail.
- Exit 3 outranks 1 because an unreadable file means the run is incomplete.
