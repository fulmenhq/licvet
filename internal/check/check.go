// Package check scans license files and judges them against per-license
// coverage floors and an expected SPDX identifier.
package check

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/google/licensecheck"
)

// Status values reported per file.
const (
	StatusPass  = "pass"
	StatusFail  = "fail"
	StatusError = "error"
)

// MaxFileSize caps how much of a license file is read. A license text is a few
// kilobytes; anything near this size is not one.
const MaxFileSize = 1 << 20

// epsilon absorbs float noise when comparing a coverage percentage to a floor.
const epsilon = 1e-9

// DefaultMin is the floor for a license with no per-license floor.
const DefaultMin = 98.0

// DefaultFloors returns the built-in per-license coverage floors. Apache-2.0
// and CC0-1.0 must match exactly: a trailer of a couple of hundred bytes would
// otherwise hide inside a 98% floor on a 10 KB text.
func DefaultFloors() map[string]float64 {
	return map[string]float64{
		"Apache-2.0": 100,
		"CC0-1.0":    100,
		"MIT":        98,
	}
}

// Options configure an evaluation.
type Options struct {
	// Min is the floor for licenses without an entry in Floors.
	Min float64
	// Floors are per-license coverage floors keyed by SPDX identifier.
	Floors map[string]float64
	// Expect, when set, is the SPDX identifier every file must contain,
	// overriding any identifier inferred from the file name.
	Expect string
}

// Match is one recognized span of license text.
type Match struct {
	ID    string `json:"id"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	IsURL bool   `json:"is_url,omitempty"`
}

// Result is the verdict for one file.
type Result struct {
	Path        string   `json:"path"`
	Bytes       int      `json:"bytes"`
	Status      string   `json:"status"`
	CoveragePct float64  `json:"coverage_pct"`
	FloorPct    float64  `json:"floor_pct"`
	Detected    []string `json:"detected"`
	Expected    string   `json:"expected"`
	Reason      string   `json:"reason"`
	Matches     []Match  `json:"matches"`

	// IOError marks a result whose status is error because the file could not
	// be read, as opposed to a failed check.
	IOError bool `json:"-"`
}

// InferExpected returns the SPDX identifier implied by a license file name:
// LICENSE-MIT, LICENSE-APACHE and LICENSE-CC0 (any case, with a '-', '_' or
// '.' separator and an optional extension). It returns "" when the name implies
// nothing.
func InferExpected(path string) string {
	name := strings.ToLower(filepath.Base(path))
	for _, ext := range []string{".txt", ".text", ".md", ".markdown"} {
		name = strings.TrimSuffix(name, ext)
	}
	for _, prefix := range []string{"license", "licence"} {
		for _, sep := range []string{"-", "_", "."} {
			rest, ok := strings.CutPrefix(name, prefix+sep)
			if !ok {
				continue
			}
			switch strings.ReplaceAll(strings.ReplaceAll(rest, "_", "-"), ".", "-") {
			case "mit":
				return "MIT"
			case "apache", "apache2", "apache-2", "apache-2-0":
				return "Apache-2.0"
			case "cc0", "cc0-1-0":
				return "CC0-1.0"
			}
		}
	}
	return ""
}

// File reads and judges one file.
func File(path string, opts Options) Result {
	r := Result{
		Path:     path,
		Detected: []string{},
		Matches:  []Match{},
		Expected: opts.Expect,
	}
	if r.Expected == "" {
		r.Expected = InferExpected(path)
	}

	data, err := readCapped(path)
	if err != nil {
		r.Status = StatusError
		r.IOError = true
		r.Reason = err.Error()
		return r
	}
	r.Bytes = len(data)

	cov := licensecheck.Scan(data)
	r.CoveragePct = cov.Percent
	for _, m := range cov.Match {
		r.Matches = append(r.Matches, Match{ID: m.ID, Start: m.Start, End: m.End, IsURL: m.IsURL})
	}
	r.Detected = detectedIDs(cov.Match)

	r.FloorPct = floorFor(r, opts)
	r.Status, r.Reason = judge(r)
	return r
}

// judge applies the checks in order of specificity and returns the first
// failure, or a pass.
func judge(r Result) (string, string) {
	if len(r.Detected) == 0 {
		return StatusFail, "no license text recognized"
	}
	if r.Expected != "" {
		if !contains(r.Detected, r.Expected) {
			return StatusFail, fmt.Sprintf("expected %s, detected %s", r.Expected, strings.Join(r.Detected, ", "))
		}
		if len(r.Detected) > 1 {
			return StatusFail, fmt.Sprintf("expected only %s, also detected %s", r.Expected, strings.Join(without(r.Detected, r.Expected), ", "))
		}
	}
	if r.CoveragePct+epsilon < r.FloorPct {
		return StatusFail, fmt.Sprintf("coverage %.2f%% is below the %.2f%% floor", Trunc2(r.CoveragePct), r.FloorPct)
	}
	return StatusPass, ""
}

// floorFor picks the floor for a result: the expected license when known,
// otherwise the license covering the most text.
func floorFor(r Result, opts Options) float64 {
	id := r.Expected
	if id == "" {
		id = primary(r.Matches)
	}
	if f, ok := opts.Floors[id]; ok {
		return f
	}
	return opts.Min
}

// primary returns the identifier whose matches cover the most bytes.
func primary(ms []Match) string {
	span := map[string]int{}
	for _, m := range ms {
		if !m.IsURL {
			span[m.ID] += m.End - m.Start
		}
	}
	best, bestSpan := "", -1
	for id, s := range span {
		if s > bestSpan || (s == bestSpan && id < best) {
			best, bestSpan = id, s
		}
	}
	return best
}

// detectedIDs lists the distinct license identifiers found in text, largest
// span first. URL references do not count as license text.
func detectedIDs(ms []licensecheck.Match) []string {
	span := map[string]int{}
	for _, m := range ms {
		if !m.IsURL {
			span[m.ID] += m.End - m.Start
		}
	}
	ids := make([]string, 0, len(span))
	for id := range span {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if span[ids[i]] != span[ids[j]] {
			return span[ids[i]] > span[ids[j]]
		}
		return ids[i] < ids[j]
	})
	return ids
}

func readCapped(path string) ([]byte, error) {
	f, err := os.Open(path) // #nosec G304 -- reading the paths named on the command line is the tool's purpose
	if err != nil {
		return nil, unwrapPathError(err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, unwrapPathError(err)
	}
	if info.IsDir() {
		return nil, errors.New("is a directory")
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return nil, unwrapPathError(err)
	}
	if len(data) > MaxFileSize {
		return nil, fmt.Errorf("file exceeds the %d byte read cap", MaxFileSize)
	}
	return data, nil
}

// unwrapPathError drops the path from an *fs.PathError; the result already
// carries the path.
func unwrapPathError(err error) error {
	var pe *os.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// Summary rolls results up into the process exit decision.
type Summary struct {
	Total  int
	Failed int
	Errors int
}

// Summarize counts results by status.
func Summarize(rs []Result) Summary {
	s := Summary{Total: len(rs)}
	for _, r := range rs {
		switch r.Status {
		case StatusFail:
			s.Failed++
		case StatusError:
			s.Errors++
		}
	}
	return s
}

// OK reports whether every file passed.
func (s Summary) OK() bool { return s.Failed == 0 && s.Errors == 0 }

// Trunc2 truncates to two decimals for display, so a value just under a floor
// never prints as the floor itself.
func Trunc2(v float64) float64 { return math.Floor(v*100+epsilon) / 100 }

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func without(ss []string, s string) []string {
	out := make([]string, 0, len(ss))
	for _, x := range ss {
		if x != s {
			out = append(out, x)
		}
	}
	return out
}
