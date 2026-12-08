// Package cli implements the licvet command line.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/fulmenhq/licvet/internal/check"
	"github.com/fulmenhq/licvet/internal/render"
)

// Exit codes.
const (
	ExitOK    = 0 // every file passed
	ExitFail  = 1 // at least one file failed a check
	ExitUsage = 2 // bad flag, no inputs, or an argument matched nothing
	ExitIO    = 3 // a file could not be read; takes precedence over ExitFail
)

// BuildInfo is stamped into the binary at build time.
type BuildInfo struct {
	Version   string
	Commit    string
	BuildDate string
}

const usageText = `licvet - verify that license files match their standard license text

Usage:
  licvet [flags] <path|dir|glob> [...]

A directory means its LICENSE* files; --recursive also covers every
subdirectory. Globs (including **) are expanded by licvet itself, so a quoted
or unquoted pattern behaves the same on every shell, Windows included.
NOTICE files are not license text and are never scanned.

Flags:
  --min <pct>          coverage floor for every license without a --min-for
                       entry (default 98). Giving --min replaces the built-in
                       per-license floors.
  --min-for SPDX=pct   floor for one license; repeatable. Built-in floors:
                       Apache-2.0=100, CC0-1.0=100, MIT=98.
  --expect SPDX        every file must contain exactly this license. Without
                       it, LICENSE-MIT, LICENSE-APACHE and LICENSE-CC0 imply
                       MIT, Apache-2.0 and CC0-1.0.
  --recursive          descend into directories
  --json               write the licvet/v1 JSON report to stdout
  --quiet              text output lists failures only
  --version            print the version and exit
  --help               print this help and exit

Exit codes:
  0  all files pass
  1  a file failed a check (below floor, nothing recognized, wrong license)
  2  usage error (bad flag, no inputs, an argument matched nothing)
  3  a file could not be read (takes precedence over 1)

Examples:
  licvet LICENSE
  licvet --recursive .
  licvet --json LICENSE-MIT LICENSE-APACHE
  licvet --expect MIT --min-for MIT=100 "LICENSE*"
`

type floorFlags map[string]float64

func (f floorFlags) String() string { return "" }

func (f floorFlags) Set(v string) error {
	id, pct, ok := strings.Cut(v, "=")
	id = strings.TrimSpace(id)
	if !ok || id == "" {
		return fmt.Errorf("want SPDX=pct, got %q", v)
	}
	p, err := parsePct(pct)
	if err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	f[id] = p
	return nil
}

func parsePct(s string) (float64, error) {
	p, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid percentage %q", s)
	}
	if p < 0 || p > 100 {
		return 0, fmt.Errorf("percentage %v is outside 0-100", p)
	}
	return p, nil
}

// Run executes licvet and returns the process exit code. Results go to stdout;
// diagnostics go to stderr.
func Run(args []string, stdout, stderr io.Writer, info BuildInfo) int {
	fs := flag.NewFlagSet("licvet", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		minPct    = fs.Float64("min", check.DefaultMin, "")
		expect    = fs.String("expect", "", "")
		recursive = fs.Bool("recursive", false, "")
		asJSON    = fs.Bool("json", false, "")
		quiet     = fs.Bool("quiet", false, "")
		version   = fs.Bool("version", false, "")
		help      = fs.Bool("help", false, "")
	)
	floors := floorFlags{}
	fs.Var(floors, "min-for", "")

	positional, err := parseInterspersed(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = io.WriteString(stdout, usageText)
			return ExitOK
		}
		return usageError(stderr, err.Error())
	}
	if *help {
		_, _ = io.WriteString(stdout, usageText)
		return ExitOK
	}
	if *version {
		_, _ = fmt.Fprintf(stdout, "licvet %s (commit %s, built %s)\n", info.Version, info.Commit, info.BuildDate)
		return ExitOK
	}
	if len(positional) == 0 {
		return usageError(stderr, "no paths given")
	}
	if *minPct < 0 || *minPct > 100 {
		return usageError(stderr, fmt.Sprintf("--min %v is outside 0-100", *minPct))
	}

	minExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "min" {
			minExplicit = true
		}
	})
	eff := effectiveFloors(minExplicit, floors)

	paths, err := check.Expand(positional, *recursive)
	if err != nil {
		return usageError(stderr, err.Error())
	}

	results := make([]check.Result, 0, len(paths))
	opts := check.Options{Min: *minPct, Floors: eff, Expect: *expect}
	for _, p := range paths {
		results = append(results, check.File(p, opts))
	}
	sum := check.Summarize(results)

	if *asJSON {
		rep := render.Report{
			Schema:      render.Schema,
			ToolVersion: info.Version,
			Min:         *minPct,
			Floors:      eff,
			OK:          sum.OK(),
			Files:       results,
		}
		if err := render.JSON(stdout, rep); err != nil {
			_, _ = fmt.Fprintf(stderr, "licvet: writing output: %v\n", err)
			return ExitIO
		}
	} else if err := render.Text(stdout, results, *quiet); err != nil {
		_, _ = fmt.Fprintf(stderr, "licvet: writing output: %v\n", err)
		return ExitIO
	}

	for _, r := range results {
		// Text output already lists read errors on stdout.
		if r.IOError && *asJSON {
			_, _ = fmt.Fprintf(stderr, "licvet: %s: %s\n", r.Path, r.Reason)
		}
	}
	switch {
	case sum.Errors > 0:
		return ExitIO
	case sum.Failed > 0:
		return ExitFail
	}
	return ExitOK
}

// parseInterspersed parses flags that may appear before, between or after the
// paths, which the standard flag package does not do on its own. Everything
// after a bare "--" is a path.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var tail []string
	for i, a := range args {
		if a == "--" {
			tail = args[i+1:]
			args = args[:i]
			break
		}
	}
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
	return append(positional, tail...), nil
}

// effectiveFloors layers the floor sources: built-in floors apply unless --min
// was given explicitly, and --min-for always wins.
func effectiveFloors(minExplicit bool, perLicense floorFlags) map[string]float64 {
	eff := map[string]float64{}
	if !minExplicit {
		for k, v := range check.DefaultFloors() {
			eff[k] = v
		}
	}
	for k, v := range perLicense {
		eff[k] = v
	}
	return eff
}

func usageError(stderr io.Writer, msg string) int {
	_, _ = fmt.Fprintf(stderr, "licvet: %s\nTry 'licvet --help'.\n", msg)
	return ExitUsage
}
