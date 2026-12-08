// Command licvet verifies that license files match their standard license text.
package main

import (
	"os"

	"github.com/fulmenhq/licvet/internal/buildinfo"
	"github.com/fulmenhq/licvet/internal/cli"
)

// Stamped at build time with -ldflags -X; builds without ldflags fall back
// through internal/buildinfo.
var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

func main() {
	v, c, d := buildinfo.Resolve(version, commit, buildDate)
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, cli.BuildInfo{
		Version:   v,
		Commit:    c,
		BuildDate: d,
	}))
}
