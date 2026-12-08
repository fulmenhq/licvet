package buildinfo

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func TestEmbeddedVersionMatchesRepoVersion(t *testing.T) {
	root, err := os.ReadFile(filepath.Join("..", "..", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimSpace(string(root))
	if got := strings.TrimSpace(embeddedVersion); got != want {
		t.Fatalf("internal/buildinfo/VERSION is %q, VERSION is %q; run make version-set VERSION=%s", got, want, want)
	}
}

func TestResolve(t *testing.T) {
	vcs := &debug.BuildInfo{
		Main: debug.Module{Version: "v0.9.0"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "0123456789abcdef"},
			{Key: "vcs.time", Value: "2026-11-05T12:00:00Z"},
		},
	}
	cases := []struct {
		name                 string
		ldV, ldC, ldB, embed string
		info                 *debug.BuildInfo
		wantV, wantC, wantB  string
	}{
		{"ldflags win", "1.2.3", "abcdef0", "2026-01-02T03:04:05Z", "0.1.0", vcs, "1.2.3", "abcdef0", "2026-01-02T03:04:05Z"},
		{"placeholders use embed and vcs", "dev", "unknown", "unknown", "0.1.0", vcs, "0.1.0", "0123456", "2026-11-05T12:00:00Z"},
		{"empty embed uses module version", "dev", "unknown", "unknown", "", vcs, "0.9.0", "0123456", "2026-11-05T12:00:00Z"},
		{"devel module version ignored", "dev", "unknown", "unknown", "", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, "dev", "unknown", "unknown"},
		{"no build info", "", "", "", "", nil, "dev", "unknown", "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, c, b := resolve(tc.ldV, tc.ldC, tc.ldB, tc.embed, tc.info)
			if v != tc.wantV || c != tc.wantC || b != tc.wantB {
				t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", v, c, b, tc.wantV, tc.wantC, tc.wantB)
			}
		})
	}
}
