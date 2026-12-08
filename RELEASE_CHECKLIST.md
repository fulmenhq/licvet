# Release Checklist

Checklist for licvet releases.

## Pre-release

### Code quality

- [ ] `make build test lint` pass
- [ ] `make license-check` passes (the built binary verifies this repository's `LICENSE`)
- [ ] `make pr-final` passes, including the public-surface scan
- [ ] CI is green on all required checks (see `docs/development/ci.md`)
- [ ] `go.mod` dependencies reviewed; `make license-audit` passes
- [ ] Sensitive local data kept outside the repository tree, per the
      [3 Leaps Sensitive Local Data Policy](https://github.com/3leaps/oss-policies/blob/main/SENSITIVE-LOCAL-DATA.md)

### Documentation

- [ ] `README.md` reviewed; flags, exit codes and JSON example match `licvet --help`
- [ ] `CHANGELOG.md` has a section for the release version
- [ ] `RELEASE_NOTES.md` summarizes the release

### Versioning

- [ ] `VERSION` updated (`make version-set VERSION=x.y.z` or `make version-bump-*`)
- [ ] `licvet --version` reports the new version after `make build`
- [ ] `RELEASE_PHASE` reflects the release state

### Git hygiene

- [ ] All changes committed; `git status` clean
- [ ] Every commit carries the attribution footer from `AGENTS.md`
- [ ] Branch is up to date with `main`

## Release

Tagging and publication are maintainer-only.

- [ ] Signed tag `vX.Y.Z` created from `main` by a maintainer
- [ ] Release assets for linux amd64/arm64, windows amd64/arm64 and darwin arm64
      built (`make build-all`), checksummed and signed
- [ ] Release created as a draft, assets verified, then published
- [ ] Install verified: `sfetch --repo fulmenhq/licvet --tag vX.Y.Z --dest-dir <dir>`
      then `licvet --version`

## Post-release

- [ ] `CHANGELOG.md` has a fresh `Unreleased` section
- [ ] Downstream pins updated to the new tag
