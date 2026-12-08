package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/fulmenhq/licvet/internal/check"
)

func sample() []check.Result {
	return []check.Result{
		{Path: "a/LICENSE", Bytes: 1069, Status: check.StatusPass, CoveragePct: 98.829, FloorPct: 98, Detected: []string{"MIT"}, Matches: []check.Match{}},
		{Path: "b/LICENSE", Bytes: 10, Status: check.StatusFail, CoveragePct: 99.996, FloorPct: 100, Detected: []string{"Apache-2.0"}, Reason: "coverage 99.99% is below the 100.00% floor", Matches: []check.Match{}},
		{Path: "c/LICENSE", Status: check.StatusError, Reason: "no such file or directory", IOError: true},
	}
}

func TestTextShowsTruncatedCoverage(t *testing.T) {
	var b bytes.Buffer
	if err := Text(&b, sample(), false); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		"PASS a/LICENSE (1069 B): MIT 98.82% (floor 98.00%)",
		"FAIL b/LICENSE (10 B): Apache-2.0 99.99% (floor 100.00%): coverage",
		"ERROR c/LICENSE: no such file or directory",
		"3 file(s): 1 passed, 1 failed, 1 error(s)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestTextQuietOmitsPasses(t *testing.T) {
	var b bytes.Buffer
	if err := Text(&b, sample(), true); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "PASS") {
		t.Fatalf("quiet output lists a pass:\n%s", b.String())
	}
}

func TestJSONIsValidAndOrderedByInput(t *testing.T) {
	var b bytes.Buffer
	rep := Report{Schema: Schema, ToolVersion: "0.0.0", Min: 98, Floors: map[string]float64{"MIT": 98}, Files: sample()}
	if err := JSON(&b, rep); err != nil {
		t.Fatal(err)
	}
	var back Report
	if err := json.Unmarshal(b.Bytes(), &back); err != nil {
		t.Fatal(err)
	}
	if back.Schema != "licvet/v1" || len(back.Files) != 3 || back.Files[0].Path != "a/LICENSE" {
		t.Fatalf("round trip: %+v", back)
	}
}
