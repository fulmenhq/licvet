# Contributing to licvet

Thanks for your interest in licvet. The project is in early development.

## Current posture

- External pull requests: paused except by invitation
- Issues and discussions: welcome - bug reports, false positives and false
  negatives (with the smallest license file that shows them), and feature requests
- Security reports: private, coordinated disclosure; see [SECURITY.md](SECURITY.md)

## Development basics

- Build: `make build` (binary in `bin/`)
- Tests: `make test`
- Formatting and lint: `make fmt`, `make lint` (run `make bootstrap` first)
- This repository's own license files: `make license-check`
- Full gate before a PR: `make pr-final`

## Code quality

- Include tests with every change; checks that decide pass or fail need a
  passing and a failing case.
- Follow existing patterns and Go community style.
- Update the README or `docs/` for user-visible changes.
- Do not add shell scripts, other than the generated git hooks in `.goneat/hooks/`;
  keep the tool working without a POSIX shell.

## Attribution

All AI agent contributions require human supervision and the commit footer
described in `AGENTS.md`.

## License

By contributing you agree your contribution is licensed under the MIT License.
