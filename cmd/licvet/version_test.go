package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestVersionWithoutLdflags builds licvet the way go install does, without
// ldflags, and checks that it reports the repo-root VERSION.
func TestVersionWithoutLdflags(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	want := "licvet " + strings.TrimSpace(string(raw)) + " "
	bin := filepath.Join(t.TempDir(), "licvet")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil {
		t.Fatalf("licvet --version: %v", err)
	}
	if !strings.HasPrefix(string(out), want) {
		t.Fatalf("licvet --version printed %q, want prefix %q", out, want)
	}
}
