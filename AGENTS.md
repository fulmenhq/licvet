# licvet - AI Agents Startup Guide

## Read First

- **Prioritize correctness.** A license checker that passes a wrong file is worse
  than none. A change that loosens a check needs a decision record in
  `docs/decisions/` and a test that pins the new behavior.
- Confirm your agentic interface. If the session does not name one, pause and ask
  the human supervisor before acting.
- Do not assume an agentic role. Roles are assigned in `MAINTAINERS.md`.
- If local guidance outside this repository applies to your session, read it
  first. Nothing in this repository depends on it.

**Project**: licvet
**Purpose**: Verify that license files match their standard license text
**Governance**: [3 Leaps Open Source Policies](https://github.com/3leaps/oss-policies)

## Commit Attribution

Use concise, semantic commit messages (`feat:`, `fix:`, `docs:`, `chore:`).
Every commit message **and** every PR body ends with exactly these three trailer
lines, after one blank line:

```text
Role: devlead
Co-authored-by: Grok Bot <noreply@3leaps.net>
Committer-of-Record: @3leapsdave
```

- `Role:` is the bare catalog role slug. Never a team-prefixed form, a bot or
  account username, or any runtime or session identity.
- `Co-authored-by:` names the assistant actually used, at `noreply@3leaps.net`.
- `Committer-of-Record:` is always `@3leapsdave`, the human account owner.
- The PR body needs the footer too: squash merges keep only the PR body.

State what changed, not why. Keep operational identifiers, internal task ids and
coordination-system names out of commits, PR text, branch names and files.
Proprietary or client material stays outside the working tree entirely; see the
[3 Leaps Sensitive Local Data Policy](https://github.com/3leaps/oss-policies/blob/main/SENSITIVE-LOCAL-DATA.md).

## Session Startup

1. Read `Makefile`, `README.md`, `MAINTAINERS.md` and `docs/licvet-overview.md`.
2. Run `make bootstrap` if tools are missing (needs `sfetch`; Go as pinned in `go.mod`).
3. Make the change with tests. `internal/check` holds the logic, `internal/cli`
   the flags and exit codes, `internal/render` the output, `cmd/licvet` is thin.
4. Run `make build test lint license-check`, then `make pr-final` before
   opening or updating a PR.

## Rules

### DO

- Use make targets (`make test`, `make lint`, `make fmt`, `make build`).
- Keep the exit-code and JSON (`licvet/v1`) contracts stable; additive changes only.
- Keep results on stdout and diagnostics on stderr.
- Keep the tool working on Windows without a POSIX shell: no reliance on shell
  globbing, `grep` or `cmp`.
- Pin tool and action versions exactly; actions by commit.

### DO NOT

- Add shell scripts. Logic lives in Go; the Makefile only calls tools. The
  goneat-generated git hooks in `.goneat/hooks/` are CI/CD scripts and are allowed.
- Add a trailer, trademark text or any other text to `LICENSE`. It must stay the
  verbatim MIT text so that `licvet LICENSE` passes. Notices go in `NOTICE`.
- Commit vocabulary catalogs, deny lists or scan reports. The public-surface scan
  (`make surface-scan`) takes its catalog path from `LIMENSAFE_CATALOG_PATH`.
- Commit secrets, tokens or local paths.
- Push to `main` or create tags without maintainer approval.

## Reference Documents

- `README.md` - usage, flags, exit codes
- `docs/licvet-overview.md` - behavior and design
- `docs/decisions/` - decision records
- `docs/development/ci.md` - CI layout and required checks
- `RELEASE_CHECKLIST.md` - release steps
