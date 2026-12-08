# licvet overview

`licvet` verifies that the license files in a repository contain the standard
text of the license they claim, with nothing added.

## How a file is judged

1. The file is read (at most 1 MiB; larger is an I/O error).
2. [google/licensecheck](https://github.com/google/licensecheck) scans it and
   reports the matched licenses and the percentage of the text they cover.
   Matches that are only URL references do not count as license text.
3. The expected license is the `--expect` value, else the identifier implied by
   the file name (`LICENSE-MIT`, `LICENSE-APACHE`, `LICENSE-CC0`), else none.
4. The verdict is the first failing check of:
   - nothing recognized;
   - the expected license is not detected, or other licenses are detected too;
   - coverage is below the floor.

The floor is chosen from the expected license, or, with no expectation, from the
license covering the most text, then the per-license table, then `--min`.

## Inputs

| Argument         | Meaning                                                               |
| ---------------- | --------------------------------------------------------------------- |
| file             | That file                                                             |
| directory        | Its `LICENSE*` files; with `--recursive`, every one below it          |
| glob (with `**`) | Expanded by `licvet`; a pattern that matches nothing is a usage error |
| missing literal  | Reported as an I/O error for that path (exit 3)                       |

A directory scan matches names like `LICENSE`, `LICENSE.md`, `LICENSE-MIT`,
`LICENSE_APACHE` and `LICENCE`, in any case. Source or data files that merely
have a license-like name (`license.go`, `license.json`) are ignored, and
`NOTICE` files are never scanned. A recursive scan skips `.git`,
`node_modules`, `vendor`, `target`, `dist`, `bin` and `testdata`.

## Output

Text is the default: one line per file and a summary. `--json` replaces it with
the `licvet/v1` report documented in the README. Output is sorted by path and
deterministic; paths use forward slashes.

## Layout

| Path                 | Contents                                                |
| -------------------- | ------------------------------------------------------- |
| `cmd/licvet`         | `main`, build-time version stamps                       |
| `internal/buildinfo` | Version fallback for builds without ldflags             |
| `internal/cli`       | Flags, exit codes, orchestration                        |
| `internal/check`     | Input expansion, scanning, per-license floors, verdicts |
| `internal/render`    | Text and JSON output                                    |
| `testdata`           | Canonical license texts used as fixtures                |
