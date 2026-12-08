package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var info = BuildInfo{Version: "9.9.9", Commit: "abc1234", BuildDate: "2026-01-01T00:00:00Z"}

func text(t *testing.T, id string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "licenses", id+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(b), "<year>", "2026")
	return strings.ReplaceAll(s, "<copyright holders>", "Example Holder")
}

func put(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb, info)
	return code, out.String(), errb.String()
}

func TestExitCodes(t *testing.T) {
	dir := t.TempDir()
	good := put(t, dir, "LICENSE-MIT", text(t, "MIT"))
	bad := put(t, dir, "LICENSE-APACHE", text(t, "MIT"))
	missing := filepath.Join(dir, "absent")

	cases := []struct {
		name string
		args []string
		want int
	}{
		{"pass", []string{good}, ExitOK},
		{"fail", []string{bad}, ExitFail},
		{"pass and fail", []string{good, bad}, ExitFail},
		{"io error", []string{missing}, ExitIO},
		{"io error beats fail", []string{bad, missing}, ExitIO},
		{"no args", nil, ExitUsage},
		{"bad flag", []string{"--nope", good}, ExitUsage},
		{"bad min", []string{"--min", "101", good}, ExitUsage},
		{"bad min-for", []string{"--min-for", "MIT", good}, ExitUsage},
		{"bad min-for pct", []string{"--min-for", "MIT=abc", good}, ExitUsage},
		{"glob matches nothing", []string{filepath.Join(dir, "NOPE*")}, ExitUsage},
		{"help", []string{"--help"}, ExitOK},
		{"version", []string{"--version"}, ExitOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if code, _, errs := run(c.args...); code != c.want {
				t.Fatalf("exit %d, want %d (stderr %q)", code, c.want, errs)
			}
		})
	}
}

func TestFlagsMayFollowPaths(t *testing.T) {
	dir := t.TempDir()
	good := put(t, dir, "LICENSE", text(t, "MIT"))
	code, out, _ := run(good, "--json")
	if code != ExitOK || !strings.HasPrefix(out, "{") {
		t.Fatalf("exit %d out %q", code, out)
	}
	// After "--", a dash-prefixed name is a path, not a flag.
	code, _, errs := run("--", "--json")
	if code != ExitIO {
		t.Fatalf("exit %d, want %d (stderr %q)", code, ExitIO, errs)
	}
}

func TestJSONReport(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "LICENSE-MIT", text(t, "MIT"))
	put(t, dir, "LICENSE-APACHE", text(t, "MIT"))

	code, out, errs := run("--json", filepath.Join(dir, "LICENSE*"))
	if code != ExitFail || errs != "" {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
	var rep struct {
		Schema      string             `json:"schema"`
		ToolVersion string             `json:"tool_version"`
		Min         float64            `json:"min"`
		Floors      map[string]float64 `json:"floors"`
		OK          bool               `json:"ok"`
		Files       []struct {
			Path        string   `json:"path"`
			Bytes       int      `json:"bytes"`
			Status      string   `json:"status"`
			CoveragePct float64  `json:"coverage_pct"`
			FloorPct    float64  `json:"floor_pct"`
			Detected    []string `json:"detected"`
			Expected    string   `json:"expected"`
			Reason      string   `json:"reason"`
			Matches     []struct {
				ID    string `json:"id"`
				Start int    `json:"start"`
				End   int    `json:"end"`
			} `json:"matches"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if rep.Schema != "licvet/v1" || rep.ToolVersion != "9.9.9" || rep.OK || rep.Min != 98 {
		t.Fatalf("header %+v", rep)
	}
	if rep.Floors["Apache-2.0"] != 100 || rep.Floors["CC0-1.0"] != 100 || rep.Floors["MIT"] != 98 {
		t.Fatalf("floors %v", rep.Floors)
	}
	if len(rep.Files) != 2 {
		t.Fatalf("files %d", len(rep.Files))
	}
	// Sorted by path: LICENSE-APACHE before LICENSE-MIT.
	a, m := rep.Files[0], rep.Files[1]
	if !strings.HasSuffix(a.Path, "/LICENSE-APACHE") || a.Status != "fail" || a.Expected != "Apache-2.0" || a.Reason == "" {
		t.Fatalf("apache entry %+v", a)
	}
	if !strings.HasSuffix(m.Path, "/LICENSE-MIT") || m.Status != "pass" || m.Expected != "MIT" || len(m.Detected) != 1 || len(m.Matches) == 0 || m.Bytes == 0 {
		t.Fatalf("mit entry %+v", m)
	}
	if strings.Contains(out, "\\") {
		t.Fatal("JSON paths must use forward slashes")
	}
}

func TestMinReplacesBuiltInFloors(t *testing.T) {
	dir := t.TempDir()
	trailer := text(t, "Apache-2.0") + "\nA short appended sentence.\n"
	p := put(t, dir, "LICENSE-APACHE", trailer)

	if code, _, _ := run(p); code != ExitFail {
		t.Fatalf("default floors: exit %d, want fail", code)
	}
	if code, _, _ := run("--min", "98", p); code != ExitOK {
		t.Fatalf("--min 98: exit %d, want pass", code)
	}
	if code, _, _ := run("--min", "98", "--min-for", "Apache-2.0=100", p); code != ExitFail {
		t.Fatalf("--min-for must win: exit %d, want fail", code)
	}
	if code, _, _ := run("--min-for", "Apache-2.0=90", p); code != ExitOK {
		t.Fatalf("--min-for 90: exit %d, want pass", code)
	}
}

func TestExpectFlag(t *testing.T) {
	dir := t.TempDir()
	p := put(t, dir, "LICENSE", text(t, "MIT"))
	if code, _, _ := run("--expect", "MIT", p); code != ExitOK {
		t.Fatalf("expect MIT: exit %d", code)
	}
	if code, out, _ := run("--expect", "Apache-2.0", p); code != ExitFail || !strings.Contains(out, "expected Apache-2.0, detected MIT") {
		t.Fatalf("expect Apache: exit %d out %q", code, out)
	}
}

func TestRecursiveAndQuiet(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "LICENSE", text(t, "MIT"))
	put(t, dir, "crate/LICENSE-APACHE", text(t, "Apache-2.0"))
	put(t, dir, "crate/LICENSE-MIT", text(t, "MIT"))
	put(t, dir, "bad/LICENSE", "not a license\n")

	if code, _, _ := run(dir); code != ExitOK {
		t.Fatalf("non-recursive scans only the top directory: exit %d", code)
	}
	code, out, _ := run("--recursive", dir)
	if code != ExitFail || strings.Count(out, "PASS") != 3 || strings.Count(out, "FAIL") != 1 {
		t.Fatalf("recursive: exit %d out %q", code, out)
	}
	code, out, _ = run("--recursive", "--quiet", dir)
	if code != ExitFail || strings.Contains(out, "PASS") || !strings.Contains(out, "FAIL") {
		t.Fatalf("quiet: exit %d out %q", code, out)
	}
}

func TestSelfGlobPatternIsExpandedByTool(t *testing.T) {
	// A pattern passed unexpanded (as on Windows shells) must work.
	dir := t.TempDir()
	put(t, dir, "LICENSE-MIT", text(t, "MIT"))
	put(t, dir, "LICENSE-APACHE", text(t, "Apache-2.0"))
	code, out, _ := run(filepath.Join(dir, "LICENSE-*"))
	if code != ExitOK || strings.Count(out, "PASS") != 2 {
		t.Fatalf("exit %d out %q", code, out)
	}
}

func TestVersionAndHelpOutput(t *testing.T) {
	_, out, _ := run("--version")
	if !strings.Contains(out, "licvet 9.9.9") || !strings.Contains(out, "abc1234") {
		t.Fatalf("version output %q", out)
	}
	_, out, _ = run("--help")
	for _, want := range []string{"Usage:", "--min-for", "Exit codes:", "Examples:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help lacks %q", want)
		}
	}
}

func TestResultsGoToStdoutDiagnosticsToStderr(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "LICENSE", text(t, "MIT"))
	_, out, errs := run(filepath.Join(dir, "LICENSE"))
	if errs != "" || !strings.Contains(out, "PASS") {
		t.Fatalf("stdout %q stderr %q", out, errs)
	}
	_, out, errs = run()
	if out != "" || !strings.Contains(errs, "no paths given") {
		t.Fatalf("stdout %q stderr %q", out, errs)
	}
}

// TestRepositoryLicense runs the CLI against this repository's own LICENSE.
func TestRepositoryLicense(t *testing.T) {
	code, out, errs := run(filepath.Join("..", "..", "LICENSE"))
	if code != ExitOK {
		t.Fatalf("exit %d out %q stderr %q", code, out, errs)
	}
}
