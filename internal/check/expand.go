package check

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// ErrNoMatch is returned (wrapped) when an argument selects no license file.
var ErrNoMatch = errors.New("matched no license files")

// licenseName matches the base names a directory scan treats as license files:
// LICENSE, LICENSE.md, LICENSE-MIT, LICENSE_APACHE, LICENCE, ... in any case.
// NOTICE files are not license text and never match.
var licenseName = regexp.MustCompile(`(?i)^licen[sc]e([-_.][a-z0-9._-]*)?$`)

// codeExt lists extensions that mark a source or data file that merely has a
// license-like name, such as license.go.
var codeExt = map[string]bool{
	".go": true, ".rs": true, ".py": true, ".js": true, ".ts": true, ".java": true,
	".c": true, ".h": true, ".json": true, ".yaml": true, ".yml": true, ".toml": true,
	".sh": true, ".mod": true, ".sum": true, ".lock": true,
}

// skipDirs are never entered by a recursive scan: version control, vendored
// dependencies, build output and test fixtures.
var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "target": true,
	"dist": true, "bin": true, "testdata": true,
}

// IsLicenseFileName reports whether a base name looks like a license file.
func IsLicenseFileName(name string) bool {
	if !licenseName.MatchString(name) {
		return false
	}
	return !codeExt[strings.ToLower(filepath.Ext(name))]
}

// Expand turns command-line arguments into a sorted, de-duplicated list of
// files. Each argument may be a file, a directory (its license files; with
// recursive, every license file below it) or a glob pattern. The tool expands
// globs itself so that behavior is identical on shells that do not.
//
// A literal path that does not exist is kept so that reading it reports an I/O
// error. A glob or directory that selects nothing is an ErrNoMatch error.
func Expand(args []string, recursive bool) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	matched := 0
	add := func(p string) {
		matched++
		p = filepath.Clean(p)
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}

	for _, arg := range args {
		matched = 0
		switch {
		case isGlob(arg) && !exists(arg):
			matches, err := doublestar.FilepathGlob(arg)
			if err != nil {
				return nil, fmt.Errorf("%s: bad pattern: %w", arg, err)
			}
			for _, m := range matches {
				if err := addPath(m, recursive, add); err != nil {
					return nil, err
				}
			}
		default:
			if !exists(arg) {
				add(arg) // reported later as an I/O error
				continue
			}
			if err := addPath(arg, recursive, add); err != nil {
				return nil, err
			}
		}
		if matched == 0 {
			return nil, fmt.Errorf("%s: %w", arg, ErrNoMatch)
		}
	}
	sort.Strings(out)
	return out, nil
}

// addPath adds a file, or the license files under a directory.
func addPath(p string, recursive bool, add func(string)) error {
	info, err := os.Stat(p)
	if err != nil {
		add(p) // reported later as an I/O error
		return nil
	}
	if !info.IsDir() {
		add(p)
		return nil
	}
	if !recursive {
		entries, err := os.ReadDir(p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, unwrapPathError(err))
		}
		for _, e := range entries {
			if e.Type().IsRegular() && IsLicenseFileName(e.Name()) {
				add(filepath.Join(p, e.Name()))
			}
		}
		return nil
	}
	return filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("%s: %w", path, unwrapPathError(err))
		}
		if d.IsDir() {
			if path != p && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && IsLicenseFileName(d.Name()) {
			add(path)
		}
		return nil
	})
}

func isGlob(s string) bool { return strings.ContainsAny(s, "*?[{") }

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
