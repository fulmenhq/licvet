package pincheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const repoRoot = "../.."

func readFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

func TestRepositoryWorkflowPins(t *testing.T) {
	pins := MakeVars(readFile(t, "Makefile"), PinnedTools...)
	if errs := CheckPins(pins); len(errs) > 0 {
		t.Fatal(strings.Join(errs, "\n"))
	}
	labels := CustomLabels(readFile(t, ".github/actionlint.yaml"))
	files, err := filepath.Glob(filepath.Join(repoRoot, ".github", "workflows", "*.y*ml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflow files found (err=%v)", err)
	}
	sfetchUsers := 0
	for _, f := range files {
		content := readFile(t, filepath.Join(".github", "workflows", filepath.Base(f)))
		if strings.Contains(content, "/setup-sfetch@") {
			sfetchUsers++
		}
		for _, e := range CheckWorkflow(filepath.Base(f), content, pins, labels) {
			t.Error(e)
		}
	}
	if sfetchUsers == 0 {
		t.Error("no workflow installs tools with setup-sfetch; the pin coupling check has nothing to compare")
	}
}

const goodWorkflow = `name: CI
permissions:
  contents: read
  pull-requests: read
env:
  SFETCH_VERSION: v0.4.15
  GONEAT_VERSION: v0.6.7
jobs:
  quality:
    runs-on: ubuntu-24.04
    container:
      image: ghcr.io/example/runner:v1@sha256:` + "2a98d8e9169d0b55f88ef7dbf3d26b05ec4780f1be8fc6672887d64831b60a13" + `
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1  # v7.0.1
      - uses: ./.github/actions/local
      - uses: 3leaps/sfetch/.github/actions/setup-sfetch@c44577261902c848119d3c89b0138becb613b158  # v0.4.15
        with:
          sfetch-version: ${{ env.SFETCH_VERSION }}
          goneat-version: v0.6.7
  native:
    strategy:
      matrix:
        include:
          - runner: windows-2022
          - runner: ubuntu-latest-arm64-s
    runs-on: ${{ matrix.runner }}
`

func testPins() map[string]string {
	return map[string]string{"SFETCH_VERSION": "v0.4.15", "GONEAT_VERSION": "v0.6.7"}
}

func testLabels() map[string]bool { return map[string]bool{"ubuntu-latest-arm64-s": true} }

func TestCheckWorkflowAcceptsPinnedWorkflow(t *testing.T) {
	if errs := CheckWorkflow("good.yml", goodWorkflow, testPins(), testLabels()); len(errs) > 0 {
		t.Fatal(strings.Join(errs, "\n"))
	}
}

func TestCheckWorkflowRejectsDrift(t *testing.T) {
	cases := []struct {
		name, from, to, want string
	}{
		{"tag ref", "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1", "actions/checkout@v7", "not pinned by full commit SHA"},
		{"short sha", "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1", "actions/checkout@3d3c42e", "not pinned by full commit SHA"},
		{"no version comment", "ba90b1  # v7.0.1", "ba90b1", "lacks a version comment"},
		{"setup-sfetch version", "b158  # v0.4.15", "b158  # v0.4.14", "setup-sfetch is v0.4.14"},
		{"env drift", "GONEAT_VERSION: v0.6.7", "GONEAT_VERSION: v0.6.6", "GONEAT_VERSION is v0.6.6"},
		{"input drift", "goneat-version: v0.6.7", "goneat-version: v0.6.8", "goneat-version input"},
		{"image tag only", ":v1@sha256:2a98d8e9169d0b55f88ef7dbf3d26b05ec4780f1be8fc6672887d64831b60a13", ":v1", "not pinned by digest"},
		{"moving runner", "runs-on: ubuntu-24.04", "runs-on: ubuntu-latest", "neither an explicit hosted image"},
		{"undeclared label", "runner: windows-2022", "runner: windows-latest-arm64-s", "neither an explicit hosted image"},
		{"expression runner", "runs-on: ${{ matrix.runner }}", "runs-on: ${{ inputs.os }}", "runner cannot be checked"},
		{"write permission", "pull-requests: read", "pull-requests: write", "want read or none"},
		{"contents write", "  contents: read\n", "  contents: write\n", "want read or none"},
		{"no permissions", "permissions:\n  contents: read\n  pull-requests: read\n", "", "no top-level permissions block"},
		{"missing env pin", "  SFETCH_VERSION: v0.4.15\n", "", "sets no SFETCH_VERSION env pin"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(goodWorkflow, tc.from) {
				t.Fatalf("fixture lacks %q", tc.from)
			}
			wf := strings.Replace(goodWorkflow, tc.from, tc.to, 1)
			errs := CheckWorkflow("bad.yml", wf, testPins(), testLabels())
			if !strings.Contains(strings.Join(errs, "\n"), tc.want) {
				t.Fatalf("want error containing %q, got %q", tc.want, errs)
			}
		})
	}
}

func TestMakeVarsAndCheckPins(t *testing.T) {
	mk := "GONEAT_VERSION ?= v0.6.7\r\nSFETCH_VERSION := latest\nGONEAT_VERSION ?= v9.9.9\n"
	pins := MakeVars(mk, PinnedTools...)
	if pins["GONEAT_VERSION"] != "v0.6.7" {
		t.Fatalf("first assignment should win, got %q", pins["GONEAT_VERSION"])
	}
	errs := strings.Join(CheckPins(pins), "\n")
	if !strings.Contains(errs, "SFETCH_VERSION=latest is not an exact") {
		t.Fatalf("want inexact pin error, got %q", errs)
	}
	if errs := CheckPins(map[string]string{"SFETCH_VERSION": "v1.2.3"}); len(errs) != 1 {
		t.Fatalf("want missing GONEAT_VERSION error, got %q", errs)
	}
}

func TestCustomLabels(t *testing.T) {
	labels := CustomLabels("# note\nself-hosted-runner:\n  labels:\n    - a-arm64\n    - b-arm64\nother: x\n")
	if !labels["a-arm64"] || !labels["b-arm64"] || len(labels) != 2 {
		t.Fatalf("got %v", labels)
	}
}
