# licvet

Verify that license files in a repository match their standard license text.

Status: early development.

`licvet` reads license files, matches them against the standard texts from the
[google/licensecheck](https://github.com/google/licensecheck) corpus, and fails
when a file has the wrong license, extra text appended, or low match coverage.
It is a single static binary with no runtime dependencies, built for Linux,
macOS and Windows, and the same command works in every shell.

## Install

With Go (the Go version is set in `go.mod`):

```bash
go install github.com/fulmenhq/licvet/cmd/licvet@latest
```

From a source checkout:

```bash
make build            # writes bin/licvet
make install          # copies it to ~/.local/bin (override with BINDIR=...)
```

There is no tagged release yet. Prebuilt release binaries will be published on
the GitHub releases page and can then be installed with
[sfetch](https://github.com/3leaps/sfetch).

## Usage

```text
licvet [flags] <path|dir|glob> [...]
```

```bash
licvet LICENSE                              # one file
licvet --recursive .                        # every LICENSE* under the current directory
licvet --json LICENSE-MIT LICENSE-APACHE    # machine-readable report on stdout
licvet --expect MIT "LICENSE*"              # every match must be MIT, nothing else
licvet --min-for MIT=100 LICENSE            # stricter floor for one license
```

- A directory means its `LICENSE*` files; `--recursive` descends into
  subdirectories (skipping `.git`, `node_modules`, `vendor`, `target`, `dist`,
  `bin` and `testdata`). `NOTICE` files are not license text and are never
  scanned.
- `licvet` expands globs itself, including `**`, so Windows shells that do not
  expand `LICENSE*` behave like POSIX shells.
- An argument that selects nothing is an error, never a silent pass.
- Flags may appear before, between or after paths.

### Checks

Each file is judged on three things:

1. **Something is recognized.** A file with no recognizable license text fails.
2. **It is the right license.** `LICENSE-MIT`, `LICENSE-APACHE` and
   `LICENSE-CC0` imply MIT, Apache-2.0 and CC0-1.0; `--expect SPDX` states it
   for any file. The file must contain that license and no other.
3. **Coverage meets the floor.** Coverage is the share of the file that is
   matched license text; an appended trailer lowers it.

Built-in per-license floors: **Apache-2.0 and CC0-1.0 at 100**, **MIT at 98**,
and `--min` (default 98) for any other license. `--min-for SPDX=pct` sets a
floor for one license and always wins; giving `--min` replaces the built-in
floors. See [docs/decisions](docs/decisions/README.md) for the reasoning.

### Flags

| Flag                 | Meaning                                                     |
| -------------------- | ----------------------------------------------------------- |
| `--min <pct>`        | Floor for licenses without a `--min-for` entry (default 98) |
| `--min-for SPDX=pct` | Floor for one license; repeatable                           |
| `--expect SPDX`      | Every file must be exactly this license                     |
| `--recursive`        | Descend into directories                                    |
| `--json`             | Write the `licvet/v1` JSON report to stdout                 |
| `--quiet`            | Text output lists failures only                             |
| `--version`          | Print the version                                           |
| `--help`             | Print help with examples                                    |

### Exit codes

| Code | Meaning                                                                |
| ---- | ---------------------------------------------------------------------- |
| 0    | All files pass                                                         |
| 1    | A file failed a check (below floor, nothing recognized, wrong license) |
| 2    | Usage error (bad flag, no paths, an argument matched nothing)          |
| 3    | A file could not be read (takes precedence over 1)                     |

Results go to stdout; diagnostics go to stderr.

### JSON report

```json
{
  "schema": "licvet/v1",
  "tool_version": "0.1.0",
  "min": 98,
  "floors": { "Apache-2.0": 100, "CC0-1.0": 100, "MIT": 98 },
  "ok": true,
  "files": [
    {
      "path": "LICENSE",
      "bytes": 1069,
      "status": "pass",
      "coverage_pct": 98.82,
      "floor_pct": 98,
      "detected": ["MIT"],
      "expected": "",
      "reason": "",
      "matches": [{ "id": "MIT", "start": 0, "end": 1069 }]
    }
  ]
}
```

`status` is `pass`, `fail` or `error`. Files are sorted by path and paths use
forward slashes on every platform.

The report is described by a JSON Schema (draft 2020-12):
[`schemas/licvet/v1/report.schema.json`](schemas/licvet/v1/report.schema.json).

## Development

```bash
make bootstrap    # install goneat via sfetch, then the pinned tools
make build test lint
make license-check  # run the built binary on this repository's own LICENSE
make pr-final       # the full non-mutating gate
```

See [AGENTS.md](AGENTS.md) for repository conventions and
[docs/development/ci.md](docs/development/ci.md) for the CI layout.

## License

MIT. See [LICENSE](LICENSE); trademark notices are in [NOTICE](NOTICE).
