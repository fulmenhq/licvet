# licvet Makefile
#
# Targets follow the Fulmen Makefile Standard (shape from spanwit and gonimbus).
# Every CI step calls one of these targets; no step needs a shell script.

.PHONY: all help bootstrap bootstrap-force hooks-ensure tools sync dependencies license-audit dependency-security license-check
.PHONY: version version-set version-check version-bump-major version-bump-minor version-bump-patch
.PHONY: lint lint-cross-os pin-check tidy-check fmt fmt-check validate-schemas test build install build-all test-standalone-binary clean
.PHONY: check-all precommit prepush pr-final surface-scan
.PHONY: release-check release-prepare release-build

# Binary and version information
BINARY_NAME := licvet
BINARY_EXT :=
ifeq ($(OS),Windows_NT)
	BINARY_EXT := .exe
endif
VERSION := $(shell cat VERSION 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(BUILD_DATE)

# Go related variables
GOCMD := go
GOTEST := $(GOCMD) test

# Tool installation (user-space bin dir; overridable with BINDIR=...)
#
# Defaults:
# - macOS/Linux: $HOME/.local/bin
# - Windows (Git Bash / MSYS / MINGW / Cygwin): %USERPROFILE%\bin (or $HOME/bin)
UNAME_S_RAW := $(shell uname -s 2>/dev/null || echo unknown)
IS_WINDOWS_SHELL := $(filter MINGW% MSYS% CYGWIN%,$(UNAME_S_RAW))

ifeq ($(strip $(IS_WINDOWS_SHELL)),)
DEFAULT_BINDIR := $(if $(HOME),$(HOME)/.local/bin,./bin)
else
CYGPATH_BIN := $(shell command -v cygpath 2>/dev/null)
ifeq ($(strip $(USERPROFILE)),)
DEFAULT_BINDIR := $(if $(HOME),$(HOME)/bin,./bin)
else
DEFAULT_BINDIR := $(if $(CYGPATH_BIN),$(shell cygpath -u "$(USERPROFILE)")/bin,$(USERPROFILE)/bin)
endif
endif

BINDIR ?= $(DEFAULT_BINDIR)

# Tool versions (exact pins; sfetch verifies what it installs). Workflows must
# match these; make pin-check (also part of make test) enforces it.
GONEAT_VERSION ?= v0.6.11
SFETCH_VERSION ?= v0.4.17
SFETCH_BIN := $(shell command -v sfetch 2>/dev/null)
GONEAT_BIN = $(firstword $(wildcard $(BINDIR)/goneat$(BINARY_EXT)) $(shell command -v goneat 2>/dev/null))

# Public-surface scan (maintainer machine only; the catalog never enters this repo)
#   LIMENSAFE_CATALOG_PATH  absolute path to the catalog file, outside this repository
#   LICVET_SURFACE_BASE     base ref for the commit-message scan (default origin/main)
#   LICVET_SURFACE_PR_TEXT  file holding the PR title and body to scan
#   LIMENSAFE_BIN           limensafe executable (default: limensafe on PATH)
LIMENSAFE_BIN ?= limensafe
LICVET_SURFACE_BASE ?= origin/main

# Default target
all: fmt test

help:  ## Show this help message
	@printf "%b" '$(BINARY_NAME) - Available Make Targets\n\n  help                  - Show this help message\n  bootstrap             - Install external tools (goneat via sfetch) and dependencies\n  bootstrap-force       - Force reinstall external tools\n  hooks-ensure          - Install git hooks with goneat (idempotent)\n  tools                 - Verify external tools are available\n  sync                  - Sync assets (no-op for this tool)\n  dependencies          - Generate SBOM and vulnerability report\n  license-audit         - Audit dependency licenses (goneat)\n  dependency-security   - Dependency policy and vulnerability gate (goneat, grype)\n  license-check         - Run the built licvet binary on this repository\x27s own license files\n  pin-check             - Check workflow pins (actions, images, runners, permissions, tool versions)\n  tidy-check            - Fail if go.mod or go.sum drifts after go mod tidy\n  lint                  - Run lint checks (go vet, golangci-lint, goneat assess)\n  lint-cross-os         - Run golangci-lint for linux, darwin and windows\n  test                  - Run all tests\n  build                 - Build binary for the current platform\n  install               - Install binary to BINDIR (default: ~/.local/bin)\n  build-all             - Build all five release platforms\n  test-standalone-binary - Verify the built binary runs outside the repo\n  clean                 - Remove build artifacts\n  fmt                   - Format code (writes files)\n  fmt-check             - Check formatting without writing (CI and pr-final)\n  version               - Print current version\n  version-set           - Set version (VERSION=x.y.z)\n  version-check         - Check the embedded version copy and a build without ldflags\n  version-bump-major    - Bump major version\n  version-bump-minor    - Bump minor version\n  version-bump-patch    - Bump patch version\n  release-check         - Run release checklist validation\n  release-prepare       - Prepare for release\n  release-build         - Build release artifacts\n  check-all             - Run all quality checks (fmt, lint, test, license-check)\n  precommit             - Pre-commit gate\n  prepush               - Pre-push gate\n  surface-scan          - Public-surface scan with limensafe (needs LIMENSAFE_CATALOG_PATH)\n  pr-final              - Final non-mutating PR gate, including the required surface scan\n'

bootstrap:  ## Install external tools via sfetch + goneat
	@echo "Installing external tools..."
	@if [ -z "$(SFETCH_BIN)" ]; then echo "[error] sfetch not found (required trust anchor)"; echo "Install it from https://github.com/3leaps/sfetch (releases ship a signed installer)."; exit 1; else echo "[ok] sfetch: $$($(SFETCH_BIN) --version 2>&1 | head -n1)"; $(SFETCH_BIN) --self-verify; fi
	@mkdir -p "$(BINDIR)"; if [ "$(FORCE)" = "1" ] || [ "$(FORCE)" = "true" ]; then rm -f "$(BINDIR)/goneat$(BINARY_EXT)"; fi; if [ -x "$(BINDIR)/goneat$(BINARY_EXT)" ] && "$(BINDIR)/goneat$(BINARY_EXT)" --version 2>/dev/null | grep -q "$(GONEAT_VERSION)"; then echo "-> goneat already available at $(BINDIR)/goneat$(BINARY_EXT)"; else echo "-> Installing goneat $(GONEAT_VERSION) to $(BINDIR) via sfetch..."; $(SFETCH_BIN) --repo fulmenhq/goneat --tag $(GONEAT_VERSION) --dest-dir "$(BINDIR)"; fi
	@echo "-> Installing tools via goneat (scopes from .goneat/tools.yaml)..."
	@for scope in foundation format lint security; do \
		echo "  -> scope: $$scope"; \
		PATH="$(BINDIR):$$PATH" $(GONEAT_BIN) doctor tools --scope $$scope --install --yes || echo "  [warn] scope $$scope: some tools unavailable on this platform (continuing)"; \
	done
	@echo "-> Download Go module dependencies..." && $(GOCMD) mod download
	@$(MAKE) hooks-ensure
	@echo "[ok] Bootstrap completed. Ensure '$(BINDIR)' is on your PATH"

bootstrap-force:  ## Force reinstall external tools
	@$(MAKE) bootstrap FORCE=1

hooks-ensure:  ## Install git hooks with goneat (idempotent)
	@if [ -d ".git" ] && [ -n "$(GONEAT_BIN)" ] && [ ! -x ".git/hooks/pre-commit" ]; then \
		echo "-> Installing git hooks with goneat..."; \
		$(GONEAT_BIN) hooks install 2>/dev/null || true; \
	fi

tools:  ## Verify external tools are available
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@echo "[ok] goneat: $$($(GONEAT_BIN) --version 2>&1 | head -n1)"
	@for scope in foundation format lint security; do $(GONEAT_BIN) doctor tools --scope $$scope || echo "[warn] some $$scope tools missing. Run 'make bootstrap' to install."; done
	@echo "[ok] Tool verification completed"

sync:  ## Sync assets (no-op: licvet consumes no shared assets)
	@echo "[ok] Sync target satisfied (no-op)"

dependencies:  ## Generate SBOM and vulnerability report
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@mkdir -p sbom && $(GONEAT_BIN) dependencies --sbom --vuln --sbom-output sbom/$(BINARY_NAME).cdx.json && echo "[ok] SBOM generated at sbom/$(BINARY_NAME).cdx.json"

license-audit:  ## Audit dependency licenses (goneat; policy in .goneat/dependencies.yaml)
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) dependencies --licenses --fail-on high
	@echo "[ok] License audit passed"

dependency-security:  ## Dependency policy and vulnerability gate (needs syft and grype; high or worse fails)
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) assess --categories dependencies --check --fail-on high
	@echo "[ok] Dependency security gate passed"

license-check: build  ## Run licvet on this repository's own license files
	@./bin/$(BINARY_NAME)$(BINARY_EXT) --recursive .
	@echo "[ok] License files verified"

version:  ## Print current version
	@echo "$(VERSION)"

version-set:  ## Set version (usage: make version-set VERSION=x.y.z)
	@if [ -z "$(VERSION)" ]; then echo "[error] VERSION not specified. Usage: make version-set VERSION=x.y.z"; exit 1; fi
	@echo "$(VERSION)" > VERSION
	@cp VERSION internal/buildinfo/VERSION
	@echo "[ok] Version set to $(VERSION)"

version-bump-major:  ## Bump major version
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) version bump major && cp VERSION internal/buildinfo/VERSION && echo "[ok] Version bumped to $$(cat VERSION)"

version-bump-minor:  ## Bump minor version
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) version bump minor && cp VERSION internal/buildinfo/VERSION && echo "[ok] Version bumped to $$(cat VERSION)"

version-bump-patch:  ## Bump patch version
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) version bump patch && cp VERSION internal/buildinfo/VERSION && echo "[ok] Version bumped to $$(cat VERSION)"

release-check:  ## Run release checklist validation
	@$(MAKE) check-all
	@echo "[ok] Release check passed"

release-prepare:  ## Prepare for release (tests, checks)
	@$(MAKE) check-all
	@echo "[ok] Release preparation complete"

release-build: build-all  ## Build release artifacts (binaries)
	@echo "[ok] Release build complete"

build:  ## Build binary for the current platform
	@echo "-> Building $(BINARY_NAME) v$(VERSION)..."
	@mkdir -p bin
	@CGO_ENABLED=0 $(GOCMD) build -trimpath -buildvcs=false -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME)$(BINARY_EXT) ./cmd/$(BINARY_NAME)
	@echo "[ok] Binary built: bin/$(BINARY_NAME)$(BINARY_EXT)"

install: build  ## Install binary to BINDIR (default: ~/.local/bin)
	@mkdir -p "$(BINDIR)"
	@rm -f "$(BINDIR)/$(BINARY_NAME)$(BINARY_EXT)"
	@cp bin/$(BINARY_NAME)$(BINARY_EXT) "$(BINDIR)/$(BINARY_NAME)$(BINARY_EXT)"
	@echo "[ok] Installed: $(BINDIR)/$(BINARY_NAME)$(BINARY_EXT)"

test-standalone-binary: build  ## Verify built binary runs outside the repo
	@cp "bin/$(BINARY_NAME)$(BINARY_EXT)" "$${TMPDIR:-/tmp}/$(BINARY_NAME)-standalone$(BINARY_EXT)"
	@"$${TMPDIR:-/tmp}/$(BINARY_NAME)-standalone$(BINARY_EXT)" --version >/dev/null
	@"$${TMPDIR:-/tmp}/$(BINARY_NAME)-standalone$(BINARY_EXT)" --help >/dev/null
	@rm -f "$${TMPDIR:-/tmp}/$(BINARY_NAME)-standalone$(BINARY_EXT)"
	@echo "[ok] Standalone binary check passed"

# Release targets: linux amd64/arm64, windows amd64/arm64, darwin arm64.
build-all:  ## Build all five release platforms
	@mkdir -p bin
	@for target in linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/arm64; do \
		os=$${target%/*}; arch=$${target#*/}; ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		echo "-> Building $$os/$$arch..."; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 $(GOCMD) build -trimpath -buildvcs=false -ldflags="$(LDFLAGS)" -o bin/$(BINARY_NAME)-$$os-$$arch$$ext ./cmd/$(BINARY_NAME) || exit 1; \
	done
	@echo "[ok] Multi-platform binaries built in bin/"

test:  ## Run all tests
	$(GOTEST) ./... -cover

version-check:  ## Check the embedded version copy and a build without ldflags
	$(GOTEST) ./internal/buildinfo ./cmd/$(BINARY_NAME)

pin-check:  ## Check workflow pins (actions, images, runners, permissions, tool versions)
	$(GOTEST) ./internal/pincheck

tidy-check:  ## Fail if go.mod or go.sum drifts after go mod tidy
	@$(GOCMD) mod tidy
	@if ! git diff --quiet -- go.mod go.sum; then \
		echo "[error] go.mod/go.sum drift after go mod tidy" >&2; \
		git diff -- go.mod go.sum >&2; \
		exit 1; \
	fi
	@echo "[ok] go.mod and go.sum are tidy"

lint:  ## Run lint checks (go vet, golangci-lint, goneat assess)
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GOCMD) vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run ./...; else echo "[error] golangci-lint not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) assess --categories lint --fail-on medium --package-mode && echo "[ok] Lint checks passed"

# Build-tagged code is linted only for the host GOOS by default, so findings on
# other platforms (dead platform-only code, always-failing stubs) go unseen.
LINT_GOOS ?= linux darwin windows
lint-cross-os:  ## Run golangci-lint for every supported GOOS
	@set -e; \
	if ! command -v golangci-lint >/dev/null 2>&1; then echo "[error] golangci-lint not found. Run 'make bootstrap' first."; exit 1; fi; \
	for goos in $(LINT_GOOS); do \
		echo "Running golangci-lint (GOOS=$$goos)..."; \
		GOOS=$$goos golangci-lint run ./...; \
	done
	@echo "[ok] Cross-OS lint passed"

fmt:  ## Format code with goneat (writes files)
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) format && echo "[ok] Formatting completed"

fmt-check:  ## Check formatting without writing (non-mutating; CI and pr-final)
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) format --check && echo "[ok] Format check passed"

validate-schemas:  ## Meta-validate JSON Schemas (goneat, JSON Schema 2020-12)
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@files=$$(find schemas -type f -name '*.schema.json' | sort); \
	if [ -z "$$files" ]; then echo "[error] no *.schema.json files under schemas/"; exit 1; fi; \
	GONEAT_OFFLINE_SCHEMA_VALIDATION=true $(GONEAT_BIN) schema validate-schema --schema-id json-schema-2020-12 --format json --workers 4 $$files
	@echo "[ok] Schema meta-validation passed"

check-all: fmt lint validate-schemas test license-check  ## Run all quality checks (fmt, lint, schema validation, test, license-check)
	@echo "[ok] All quality checks passed"

precommit:  ## Pre-commit gate (format, lint, security assessment + tests)
	@if [ -z "$(GONEAT_BIN)" ]; then echo "[error] goneat not found. Run 'make bootstrap' first."; exit 1; fi
	@$(GONEAT_BIN) assess --categories format,lint,security --fail-on critical --package-mode
	@$(MAKE) test
	@echo "[ok] Pre-commit checks passed"

prepush: license-audit  ## Pre-push gate
	@$(GONEAT_BIN) assess --categories format,lint,security,dates,tools,maturity,repo-status --fail-on high --package-mode
	@echo "[ok] Pre-push checks passed"

# Public-surface scan: the tracked tree at HEAD, each commit message in
# BASE..HEAD, the branch name and (when LICVET_SURFACE_PR_TEXT names a file)
# the PR title and body. The catalog is a path on the maintainer machine and is
# never committed or given to CI. Without LIMENSAFE_CATALOG_PATH the scan is
# skipped, unless LICVET_SURFACE_SCAN_REQUIRED=1 (pr-final sets it).
surface-scan:  ## Public-surface scan with limensafe (needs LIMENSAFE_CATALOG_PATH)
	@set -eu; \
	if [ -z "$${LIMENSAFE_CATALOG_PATH+x}" ]; then \
		if [ "$${LICVET_SURFACE_SCAN_REQUIRED:-0}" = 1 ]; then echo "[error] LIMENSAFE_CATALOG_PATH is required for this gate" >&2; exit 1; fi; \
		echo "[skip] surface scan: LIMENSAFE_CATALOG_PATH is not set"; exit 0; \
	fi; \
	cat="$$LIMENSAFE_CATALOG_PATH"; \
	case "$$cat" in /*) ;; *) echo "[error] LIMENSAFE_CATALOG_PATH must be an absolute path" >&2; exit 1;; esac; \
	[ -f "$$cat" ] && [ -r "$$cat" ] || { echo "[error] LIMENSAFE_CATALOG_PATH does not name a readable file" >&2; exit 1; }; \
	root="$$(pwd -P)"; real="$$(cd "$$(dirname "$$cat")" && pwd -P)/$$(basename "$$cat")"; \
	case "$$real" in "$$root"/*) echo "[error] the catalog must live outside this repository" >&2; exit 1;; esac; \
	command -v "$(LIMENSAFE_BIN)" >/dev/null 2>&1 || { echo "[error] limensafe not found (set LIMENSAFE_BIN)" >&2; exit 1; }; \
	command -v jq >/dev/null 2>&1 || { echo "[error] jq not found" >&2; exit 1; }; \
	work="$$(mktemp -d "$${TMPDIR:-/tmp}/licvet-surface.XXXXXX")"; trap 'rm -rf "$$work"' EXIT; \
	failed=0; \
	scan() { \
		label="$$1"; shift; rc=0; \
		"$(LIMENSAFE_BIN)" scan "$$@" --catalog "$$cat" --mode release --include-ignored --max-file-size 4294967296 >"$$work/report.json" 2>"$$work/scan.err" || rc=$$?; \
		if [ "$$rc" -gt 1 ]; then grep -v '^catalog warning: ' "$$work/scan.err" | head -3 >&2 || true; echo "[error] $$label: limensafe exited $$rc" >&2; exit 1; fi; \
		jq -e '[.scan_metadata.catalogs_loaded[].load_status] | length > 0 and all(. == "ok")' "$$work/report.json" >/dev/null || { echo "[error] $$label: catalog did not load" >&2; exit 1; }; \
		if [ "$$rc" -eq 1 ]; then echo "[block] $$label: $$(jq -r '.summary.findings_total' "$$work/report.json") finding(s)" >&2; jq -r '.findings[] | "  \(.severity) \(.entity_class) \(.location.path // "-"):\(.location.line // "-")"' "$$work/report.json" >&2; failed=1; else echo "[ok] $$label"; fi; \
	}; \
	scan tree . --git-archive HEAD; \
	git rev-parse --verify --quiet "$(LICVET_SURFACE_BASE)^{commit}" >/dev/null || { echo "[error] base $(LICVET_SURFACE_BASE) not found; fetch it or set LICVET_SURFACE_BASE" >&2; exit 1; }; \
	for sha in $$(git rev-list "$(LICVET_SURFACE_BASE)..HEAD"); do \
		git log -1 --format=%B "$$sha" >"$$work/message"; \
		scan "commit $$(printf '%.12s' "$$sha")" - --commit-msg <"$$work/message"; \
	done; \
	if [ -n "$${LICVET_SURFACE_PR_TEXT:-}" ]; then \
		[ -s "$$LICVET_SURFACE_PR_TEXT" ] || { echo "[error] LICVET_SURFACE_PR_TEXT does not name a non-empty file" >&2; exit 1; }; \
		scan "pr text" - --commit-msg <"$$LICVET_SURFACE_PR_TEXT"; \
	elif [ "$${LICVET_SURFACE_SCAN_REQUIRED:-0}" = 1 ]; then \
		echo "[error] LICVET_SURFACE_PR_TEXT is required here: write the PR title and body to a file and pass it" >&2; exit 1; \
	fi; \
	if branch="$$(git symbolic-ref --quiet --short HEAD)"; then printf '%s\n' "$$branch" >"$$work/branch"; scan "branch name" - --branch-name <"$$work/branch"; else echo "[skip] branch name: detached HEAD"; fi; \
	[ "$$failed" -eq 0 ] || { echo "[error] public-surface findings (run limensafe directly for locations)" >&2; exit 1; }; \
	echo "[ok] surface scan"

pr-final: fmt-check tidy-check lint lint-cross-os validate-schemas test license-check build-all license-audit  ## Final non-mutating PR gate
	@LICVET_SURFACE_SCAN_REQUIRED=1 $(MAKE) surface-scan
	@echo "[ok] pr-final gate passed - branch is PR-ready"

clean:  ## Remove build artifacts
	@rm -rf bin dist sbom coverage.out coverage.html
	@echo "[ok] Cleaned"
