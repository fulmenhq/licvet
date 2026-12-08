// Package buildinfo resolves the version, commit, and build date reported by
// the licvet binary, so builds without ldflags (go install, plain go build)
// still report the repository's version.
//
// Version resolution, highest first:
//
//  1. The ldflags value from main, when it is not the "dev" placeholder.
//  2. The embedded VERSION file, a copy of the repo-root VERSION kept in sync
//     by make version-set and the version-bump targets.
//  3. The module version from runtime/debug.ReadBuildInfo, without the
//     leading "v".
//  4. "dev".
//
// Commit and build date come from ldflags, then the vcs.revision and vcs.time
// build settings, then "unknown".
package buildinfo

import (
	_ "embed"
	"runtime/debug"
	"strings"
)

//go:embed VERSION
var embeddedVersion string

// Resolve returns the effective version, commit, and build date. Pass the
// ldflags-stamped values from main unchanged; the "dev" and "unknown"
// placeholders count as unset.
func Resolve(ldVersion, ldCommit, ldBuildDate string) (version, commit, buildDate string) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		info = nil
	}
	return resolve(ldVersion, ldCommit, ldBuildDate, strings.TrimSpace(embeddedVersion), info)
}

func resolve(ldVersion, ldCommit, ldBuildDate, embedded string, info *debug.BuildInfo) (version, commit, buildDate string) {
	version = embedded
	commit = "unknown"
	buildDate = "unknown"

	if info != nil {
		if version == "" {
			version = moduleVersion(info.Main.Version)
		}
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				if s.Value != "" {
					commit = shortCommit(s.Value)
				}
			case "vcs.time":
				if s.Value != "" {
					buildDate = s.Value
				}
			}
		}
	}
	if version == "" {
		version = "dev"
	}

	if ldVersion != "" && ldVersion != "dev" {
		version = ldVersion
	}
	if ldCommit != "" && ldCommit != "unknown" {
		commit = ldCommit
	}
	if ldBuildDate != "" && ldBuildDate != "unknown" {
		buildDate = ldBuildDate
	}
	return version, commit, buildDate
}

func moduleVersion(v string) string {
	if v == "" || v == "(devel)" {
		return ""
	}
	return strings.TrimPrefix(v, "v")
}

func shortCommit(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
