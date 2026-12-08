// Package pincheck checks that CI workflows stay pinned: actions by full
// commit SHA with a version comment, container images by digest, runners by
// explicit image or declared custom label, top-level permissions read-only,
// and the sfetch and goneat versions in step with the Makefile.
package pincheck

import (
	"fmt"
	"regexp"
	"strings"
)

// PinnedTools are the Makefile variables that workflows must match.
var PinnedTools = []string{"SFETCH_VERSION", "GONEAT_VERSION"}

var (
	makeVarRe     = regexp.MustCompile(`^([A-Z0-9_]+)[ \t]*(?:\?=|:=|=)[ \t]*(\S*)`)
	exactVerRe    = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	usesRe        = regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*(\S+)(.*)$`)
	shaRefRe      = regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40}$`)
	versionCommRe = regexp.MustCompile(`#\s*(v\d[\w.-]*)`)
	imageRe       = regexp.MustCompile(`^\s*(?:image|container):\s*(\S+)\s*$`)
	digestRe      = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)
	envPinRe      = regexp.MustCompile(`^\s*(SFETCH_VERSION|GONEAT_VERSION):\s*(\S+)\s*$`)
	inputPinRe    = regexp.MustCompile(`^\s*(sfetch|goneat)-version:\s*(.+?)\s*$`)
	runnerRe      = regexp.MustCompile(`^\s*(?:-\s+)?(runs-on|runner):\s*(.+?)\s*$`)
	hostedRe      = regexp.MustCompile(`^(ubuntu-\d{2}\.\d{2}|windows-\d{4}|macos-\d{2})(-[a-z0-9]+)*$`)
	labelItemRe   = regexp.MustCompile(`^\s+-\s*(\S+)\s*$`)
)

// MakeVars returns the first assignment of each named variable in a Makefile.
func MakeVars(makefile string, names ...string) map[string]string {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	out := map[string]string{}
	for _, line := range strings.Split(makefile, "\n") {
		m := makeVarRe.FindStringSubmatch(strings.TrimRight(line, "\r"))
		if m == nil || !want[m[1]] {
			continue
		}
		if _, seen := out[m[1]]; !seen {
			out[m[1]] = m[2]
		}
	}
	return out
}

// CheckPins reports Makefile tool pins that are missing or not exact.
func CheckPins(pins map[string]string) []string {
	var errs []string
	for _, n := range PinnedTools {
		v, ok := pins[n]
		switch {
		case !ok || v == "":
			errs = append(errs, fmt.Sprintf("Makefile: %s is not set", n))
		case !exactVerRe.MatchString(v):
			errs = append(errs, fmt.Sprintf("Makefile: %s=%s is not an exact vX.Y.Z pin", n, v))
		}
	}
	return errs
}

// CustomLabels returns the self-hosted runner labels declared in actionlint.yaml.
func CustomLabels(actionlint string) map[string]bool {
	out := map[string]bool{}
	inLabels := false
	for _, line := range strings.Split(actionlint, "\n") {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == "labels:" {
			inLabels = true
			continue
		}
		if m := labelItemRe.FindStringSubmatch(line); inLabels && m != nil {
			out[m[1]] = true
			continue
		}
		inLabels = false
	}
	return out
}

// CheckWorkflow reports pin problems in one workflow file.
func CheckWorkflow(name, content string, pins map[string]string, labels map[string]bool) []string {
	var errs []string
	add := func(n int, format string, a ...any) {
		errs = append(errs, fmt.Sprintf("%s:%d: %s", name, n, fmt.Sprintf(format, a...)))
	}
	lines := strings.Split(content, "\n")
	usesSfetch, envPins := false, map[string]bool{}
	topPerms, inTopPerms, contentsRead := false, false, false
	for i, line := range lines {
		n := i + 1
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if inTopPerms {
			if strings.HasPrefix(line, " ") {
				key, val, _ := strings.Cut(trimmed, ":")
				val = strings.TrimSpace(val)
				if val != "read" && val != "none" {
					add(n, "top-level permission %s is %q, want read or none", key, val)
				}
				if key == "contents" && val == "read" {
					contentsRead = true
				}
				continue
			}
			inTopPerms = false
		}
		if strings.HasPrefix(line, "permissions:") {
			topPerms = true
			if rest := strings.TrimSpace(strings.TrimPrefix(line, "permissions:")); rest != "" {
				add(n, "top-level permissions must be a block with contents: read, got %q", rest)
			} else {
				inTopPerms = true
			}
			continue
		}
		if m := usesRe.FindStringSubmatch(line); m != nil {
			ref, rest := m[1], m[2]
			if strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "docker://") {
				continue
			}
			if !shaRefRe.MatchString(ref) {
				add(n, "action not pinned by full commit SHA: %s", ref)
				continue
			}
			vm := versionCommRe.FindStringSubmatch(rest)
			if vm == nil {
				add(n, "pinned action lacks a version comment: %s", ref)
				continue
			}
			if strings.Contains(ref, "/setup-sfetch@") {
				usesSfetch = true
				if vm[1] != pins["SFETCH_VERSION"] {
					add(n, "setup-sfetch is %s, Makefile SFETCH_VERSION is %s", vm[1], pins["SFETCH_VERSION"])
				}
			}
			continue
		}
		code := stripComment(line)
		if m := imageRe.FindStringSubmatch(code); m != nil && !strings.HasSuffix(m[1], ":") {
			if !digestRe.MatchString(m[1]) {
				add(n, "container image not pinned by digest: %s", m[1])
			}
			continue
		}
		if m := envPinRe.FindStringSubmatch(code); m != nil {
			envPins[m[1]] = true
			if m[2] != pins[m[1]] {
				add(n, "%s is %s, Makefile has %s", m[1], m[2], pins[m[1]])
			}
			continue
		}
		if m := inputPinRe.FindStringSubmatch(code); m != nil {
			key := strings.ToUpper(m[1]) + "_VERSION"
			if m[2] != "${{ env."+key+" }}" && m[2] != pins[key] {
				add(n, "%s-version input %s does not match Makefile %s=%s", m[1], m[2], key, pins[key])
			}
			continue
		}
		if m := runnerRe.FindStringSubmatch(code); m != nil {
			val := m[2]
			if m[1] == "runs-on" && val == "${{ matrix.runner }}" {
				continue
			}
			if strings.Contains(val, "${{") || strings.HasPrefix(val, "[") || strings.HasPrefix(val, "{") {
				add(n, "runner cannot be checked: %s", val)
				continue
			}
			if !labels[val] && (!hostedRe.MatchString(val) || strings.Contains(val, "latest")) {
				add(n, "runner %q is neither an explicit hosted image nor a label in .github/actionlint.yaml", val)
			}
		}
	}
	if !topPerms {
		errs = append(errs, fmt.Sprintf("%s: no top-level permissions block", name))
	} else if !contentsRead {
		errs = append(errs, fmt.Sprintf("%s: top-level permissions lack contents: read", name))
	}
	if usesSfetch {
		for _, k := range PinnedTools {
			if !envPins[k] {
				errs = append(errs, fmt.Sprintf("%s: uses setup-sfetch but sets no %s env pin", name, k))
			}
		}
	}
	return errs
}

func stripComment(line string) string {
	if i := strings.Index(line, " #"); i >= 0 {
		return line[:i]
	}
	return line
}
