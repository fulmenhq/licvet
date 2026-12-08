package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture returns the canonical text of an SPDX license from testdata. The MIT
// template placeholders are filled with a generic holder.
func fixture(t *testing.T, id string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "licenses", id+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	s = strings.ReplaceAll(s, "<year>", "2026")
	s = strings.ReplaceAll(s, "<copyright holders>", "Example Holder")
	return s
}

func write(t *testing.T, dir, name, content string) string {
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

func defaults() Options {
	return Options{Min: DefaultMin, Floors: DefaultFloors()}
}

func TestStandardTextsPass(t *testing.T) {
	dir := t.TempDir()
	cases := []struct{ file, id string }{
		{"LICENSE-MIT", "MIT"},
		{"LICENSE-APACHE", "Apache-2.0"},
		{"LICENSE-CC0", "CC0-1.0"},
		{"LICENSE", "MIT"},
	}
	for _, c := range cases {
		t.Run(c.file+"/"+c.id, func(t *testing.T) {
			r := File(write(t, dir, c.file, fixture(t, c.id)), defaults())
			if r.Status != StatusPass {
				t.Fatalf("status %s: %s (coverage %.2f)", r.Status, r.Reason, r.CoveragePct)
			}
			if len(r.Detected) != 1 || r.Detected[0] != c.id {
				t.Fatalf("detected %v, want [%s]", r.Detected, c.id)
			}
		})
	}
}

func TestLineEndingsAndBOM(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"MIT", "Apache-2.0", "CC0-1.0"} {
		text := fixture(t, id)
		variants := map[string]string{
			"crlf":     strings.ReplaceAll(text, "\n", "\r\n"),
			"bom":      "\ufeff" + text,
			"no-final": strings.TrimRight(text, "\n"),
			"extra-nl": text + "\n\n",
		}
		for name, v := range variants {
			t.Run(id+"/"+name, func(t *testing.T) {
				r := File(write(t, dir, id+"-"+name, v), Options{Min: DefaultMin, Floors: DefaultFloors(), Expect: id})
				if r.Status != StatusPass {
					t.Fatalf("status %s: %s (coverage %.2f)", r.Status, r.Reason, r.CoveragePct)
				}
			})
		}
	}
}

func TestTrailerFailsApacheFloor(t *testing.T) {
	dir := t.TempDir()
	text := fixture(t, "Apache-2.0") + "\nThe name \"Example\" is a trademark of Example Holder.\n"
	r := File(write(t, dir, "LICENSE-APACHE", text), defaults())
	if r.Status != StatusFail {
		t.Fatalf("status %s, want fail (coverage %.4f)", r.Status, r.CoveragePct)
	}
	if !strings.Contains(r.Reason, "below the 100.00% floor") {
		t.Fatalf("reason %q", r.Reason)
	}

	// The same file passes when the Apache floor is lowered explicitly.
	opts := defaults()
	opts.Floors["Apache-2.0"] = 98
	if r := File(r.Path, opts); r.Status != StatusPass {
		t.Fatalf("lowered floor: %s: %s", r.Status, r.Reason)
	}
}

func TestLongTrailerFailsMIT(t *testing.T) {
	dir := t.TempDir()
	trailer := "\n---\n\nThe name Example is a registered trademark of Example Holder, which reserves its use for official implementations. " +
		"Derivative works must not imply endorsement and should be renamed to avoid the mark in repository or package names. " +
		"For questions regarding trademark usage, contact the maintainers.\n"
	r := File(write(t, dir, "LICENSE", fixture(t, "MIT")+trailer), defaults())
	if r.Status != StatusFail {
		t.Fatalf("status %s, want fail (coverage %.2f)", r.Status, r.CoveragePct)
	}
}

func TestWrongLicenseForName(t *testing.T) {
	dir := t.TempDir()
	r := File(write(t, dir, "LICENSE-APACHE", fixture(t, "MIT")), defaults())
	if r.Status != StatusFail || r.Expected != "Apache-2.0" {
		t.Fatalf("got status %s expected %q", r.Status, r.Expected)
	}
	if !strings.Contains(r.Reason, "expected Apache-2.0, detected MIT") {
		t.Fatalf("reason %q", r.Reason)
	}
}

func TestExpectOverridesName(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "LICENSE-APACHE", fixture(t, "MIT"))
	opts := defaults()
	opts.Expect = "MIT"
	if r := File(p, opts); r.Status != StatusPass {
		t.Fatalf("status %s: %s", r.Status, r.Reason)
	}
}

func TestDualTextFileIsRejectedWhenExpectSet(t *testing.T) {
	dir := t.TempDir()
	both := fixture(t, "MIT") + "\n\n" + fixture(t, "Apache-2.0")
	p := write(t, dir, "LICENSE", both)

	opts := defaults()
	opts.Expect = "MIT"
	r := File(p, opts)
	if r.Status != StatusFail || !strings.Contains(r.Reason, "also detected Apache-2.0") {
		t.Fatalf("status %s reason %q", r.Status, r.Reason)
	}

	// With no expectation both licenses are reported and the file passes.
	r = File(p, defaults())
	if len(r.Detected) != 2 {
		t.Fatalf("detected %v, want two licenses", r.Detected)
	}
}

func TestUnrecognizedText(t *testing.T) {
	dir := t.TempDir()
	r := File(write(t, dir, "LICENSE", "All rights reserved. Do not copy this.\n"), defaults())
	if r.Status != StatusFail || r.Reason != "no license text recognized" {
		t.Fatalf("status %s reason %q", r.Status, r.Reason)
	}
}

func TestMissingFileIsIOError(t *testing.T) {
	r := File(filepath.Join(t.TempDir(), "LICENSE"), defaults())
	if r.Status != StatusError || !r.IOError {
		t.Fatalf("status %s ioerror %v", r.Status, r.IOError)
	}
}

func TestDirectoryAndOversizeAreIOErrors(t *testing.T) {
	dir := t.TempDir()
	if r := File(dir, defaults()); !r.IOError {
		t.Fatalf("directory: status %s", r.Status)
	}
	big := write(t, dir, "LICENSE-BIG", strings.Repeat("x", MaxFileSize+1))
	if r := File(big, defaults()); !r.IOError || !strings.Contains(r.Reason, "read cap") {
		t.Fatalf("oversize: status %s reason %q", r.Status, r.Reason)
	}
}

func TestMinAppliesWithoutPerLicenseFloor(t *testing.T) {
	dir := t.TempDir()
	// An unknown-floor license (BSD-style) is judged by Min.
	p := write(t, dir, "LICENSE", fixture(t, "MIT")+"\nExtra sentence that is not license text at all.\n")
	r := File(p, Options{Min: 99.9, Floors: map[string]float64{}})
	if r.Status != StatusFail {
		t.Fatalf("status %s (coverage %.2f)", r.Status, r.CoveragePct)
	}
	r = File(p, Options{Min: 90, Floors: map[string]float64{}})
	if r.Status != StatusPass {
		t.Fatalf("status %s: %s", r.Status, r.Reason)
	}
}

func TestInferExpected(t *testing.T) {
	cases := map[string]string{
		"LICENSE-MIT":        "MIT",
		"license-mit":        "MIT",
		"LICENSE_MIT.txt":    "MIT",
		"LICENSE.MIT":        "MIT",
		"LICENSE-APACHE":     "Apache-2.0",
		"LICENSE-APACHE-2.0": "Apache-2.0",
		"LICENSE-CC0":        "CC0-1.0",
		"LICENSE":            "",
		"LICENSE.md":         "",
		"LICENSE-OTHER":      "",
		"dir/LICENSE-MIT":    "MIT",
	}
	for in, want := range cases {
		if got := InferExpected(in); got != want {
			t.Errorf("InferExpected(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTrunc2(t *testing.T) {
	if got := Trunc2(99.996); got != 99.99 {
		t.Fatalf("Trunc2(99.996) = %v", got)
	}
	if got := Trunc2(100); got != 100 {
		t.Fatalf("Trunc2(100) = %v", got)
	}
}

// TestRepositoryLicense is the self-check: this repository's own LICENSE must
// pass under the default floors and be recognized as MIT.
func TestRepositoryLicense(t *testing.T) {
	r := File(filepath.Join("..", "..", "LICENSE"), defaults())
	if r.Status != StatusPass {
		t.Fatalf("LICENSE: status %s: %s (coverage %.2f)", r.Status, r.Reason, r.CoveragePct)
	}
	if len(r.Detected) != 1 || r.Detected[0] != "MIT" {
		t.Fatalf("LICENSE detected %v, want [MIT]", r.Detected)
	}
	if r.CoveragePct < 98 {
		t.Fatalf("LICENSE coverage %.2f below 98", r.CoveragePct)
	}
}
