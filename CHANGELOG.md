# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed

- Release builds use `-trimpath`, so binaries do not embed build-machine paths.

## [0.1.0]

### Added

- `licvet` command: verifies license files against standard license text.
- Inputs: files, directories (`LICENSE*`), globs including `**`, and
  `--recursive`; globs are expanded by the tool so Windows shells behave like
  POSIX shells.
- Expected-license check: inferred from `LICENSE-MIT`, `LICENSE-APACHE` and
  `LICENSE-CC0`, or set with `--expect`.
- Per-license coverage floors: Apache-2.0 and CC0-1.0 at 100, MIT at 98, others
  at `--min` (default 98); `--min-for SPDX=pct` overrides.
- `--json` report (`licvet/v1`), `--quiet`, `--version`, `--help`.
- Exit codes 0 (pass), 1 (check failed), 2 (usage), 3 (unreadable file).
- CI on linux amd64/arm64, windows amd64/arm64 and darwin arm64.
