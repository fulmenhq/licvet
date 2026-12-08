# CI

Workflow: `.github/workflows/ci.yml`, run on pushes to `main` and on pull
requests. Every step calls a make target.

## Jobs and check names

| Job       | Check name(s)                                                                                                               | Runs                                                                                                                  |
| --------- | --------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| quality   | `quality`                                                                                                                   | `make fmt-check`, `make tidy-check`, `make lint`, `make lint-cross-os`, `make validate-schemas`, `make license-audit` |
| native    | `native (linux-amd64)`, `native (linux-arm64)`, `native (darwin-arm64)`, `native (windows-amd64)`, `native (windows-arm64)` | `make test`, `make build`, `make license-check`, `make test-standalone-binary`                                        |
| platforms | `platforms`                                                                                                                 | Passes only when every `native` cell passed                                                                           |

Runner labels: `ubuntu-24.04`, `ubuntu-latest-arm64-s`, `macos-15`,
`windows-2022`, `windows-latest-arm64-s`. The two `-s` labels are
organization-hosted runners and are declared in `.github/actionlint.yaml`.

Pull requests from forks cannot use the organization-hosted runners; see
[ADR-0007](../decisions/ADR-0007-fork-pr-runners.md).

Workflow: `.github/workflows/attribution.yml`, run on pull requests. Job and
check name: `attribution`. It calls the `check-attribution` action from
`3leaps/crucible`, pinned by commit (v0.2.20), and fails a pull request whose body
does not end with the footer in `AGENTS.md`. The PR body is read from the event
payload; the job has read-only permissions and no secrets.

Workflow: `.github/workflows/dependency-security.yml`, run on pull requests,
pushes to `main`, daily (11:17 UTC) and on demand. Job and check name:
`dependency-security`. It runs `make dependency-security`: goneat assesses the
license, cooling and vulnerability (grype) policy in `.goneat/dependencies.yaml`
and fails on high or worse. The scheduled run catches advisories published after
a dependency was adopted. The pre-push hook and `make prepush` leave the
`dependencies` category out because the vulnerability scan needs network access;
`make prepush` still runs `make license-audit`.

Required checks, as listed in [ADR-0005](../decisions/ADR-0005-ci-shape.md) and
set in the repository ruleset: `quality`, `platforms`, `attribution`,
`native (linux-amd64)`, `native (linux-arm64)`, `native (darwin-arm64)`,
`native (windows-amd64)` and `native (windows-arm64)`. `platforms` aggregates
the five `native` cells into one stable check.

## Tools

- sfetch and goneat are installed with the `setup-sfetch` action, pinned by
  commit, at the versions set in the workflow `env` (`SFETCH_VERSION`,
  `GONEAT_VERSION`). `make pin-check` (also run by `make test`) fails when
  those or the `setup-sfetch` version comment differ from the `Makefile` pins.
- `make pin-check` also requires every action to be pinned by full commit SHA
  with a version comment, container images by digest, runners by explicit image
  or a label declared in `.github/actionlint.yaml`, and read-only top-level
  `permissions` with `contents: read`.
- Go tools (yamlfmt, golangci-lint, actionlint, checkmake, gosec, govulncheck,
  gitleaks, goimports) are pinned in `.goneat/tools.yaml` and installed with
  `goneat doctor tools --install`.
- Go is installed with `actions/setup-go` from the version in `go.mod`.

## Locally

```bash
make bootstrap       # needs sfetch on PATH
make fmt-check tidy-check lint lint-cross-os test build license-check
make pr-final        # adds build-all, license-audit and the surface scan
```

## Public-surface scan

`make surface-scan` runs limensafe over the tracked tree at `HEAD`, each commit
message in `origin/main..HEAD`, the branch name and (when set) the PR text. It
reads the catalog path from `LIMENSAFE_CATALOG_PATH`, which must be an absolute
path outside the repository. `make pr-final` requires it and requires
`LICVET_SURFACE_PR_TEXT` (a file holding the PR title and body). It does not run
in CI.
