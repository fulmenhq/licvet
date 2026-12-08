// Package render writes check results as text or JSON.
package render

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/fulmenhq/licvet/internal/check"
)

// Schema identifies the JSON output shape.
const Schema = "licvet/v1"

// Report is the JSON document written by --json.
type Report struct {
	Schema      string             `json:"schema"`
	ToolVersion string             `json:"tool_version"`
	Min         float64            `json:"min"`
	Floors      map[string]float64 `json:"floors"`
	OK          bool               `json:"ok"`
	Files       []check.Result     `json:"files"`
}

// JSON writes the report as indented JSON. Paths use forward slashes so that
// output is identical across platforms.
func JSON(w io.Writer, rep Report) error {
	files := make([]check.Result, len(rep.Files))
	copy(files, rep.Files)
	for i := range files {
		files[i].Path = slash(files[i].Path)
	}
	rep.Files = files
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// Text writes one line per file and a summary line. With quiet, passing files
// are omitted.
func Text(w io.Writer, rs []check.Result, quiet bool) error {
	for _, r := range rs {
		if quiet && r.Status == check.StatusPass {
			continue
		}
		if _, err := fmt.Fprintln(w, line(r)); err != nil {
			return err
		}
	}
	s := check.Summarize(rs)
	_, err := fmt.Fprintf(w, "%d file(s): %d passed, %d failed, %d error(s)\n",
		s.Total, s.Total-s.Failed-s.Errors, s.Failed, s.Errors)
	return err
}

func line(r check.Result) string {
	label := strings.ToUpper(r.Status)
	if r.Status == check.StatusError {
		return fmt.Sprintf("%s %s: %s", label, slash(r.Path), r.Reason)
	}
	detected := strings.Join(r.Detected, ",")
	if detected == "" {
		detected = "-"
	}
	s := fmt.Sprintf("%s %s (%d B): %s %.2f%% (floor %.2f%%)",
		label, slash(r.Path), r.Bytes, detected, check.Trunc2(r.CoveragePct), r.FloorPct)
	if r.Reason != "" {
		s += ": " + r.Reason
	}
	return s
}

func slash(p string) string { return filepath.ToSlash(p) }
