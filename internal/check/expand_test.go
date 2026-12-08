package check

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func tree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range []string{
		"LICENSE", "LICENSE-MIT", "NOTICE", "README.md", "license.go",
		"sub/LICENSE", "sub/deep/LICENSE-APACHE", "sub/NOTICE", "onlynotice/NOTICE",
		"node_modules/pkg/LICENSE", "vendor/x/LICENSE", "testdata/LICENSE", ".git/LICENSE",
	} {
		write(t, dir, filepath.FromSlash(f), "x")
	}
	return dir
}

func rel(t *testing.T, root string, got []string) []string {
	t.Helper()
	out := make([]string, 0, len(got))
	for _, g := range got {
		r, err := filepath.Rel(root, g)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, filepath.ToSlash(r))
	}
	return out
}

func TestExpandDirectory(t *testing.T) {
	root := tree(t)
	got, err := Expand([]string{root}, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"LICENSE", "LICENSE-MIT"}
	if g := rel(t, root, got); !reflect.DeepEqual(g, want) {
		t.Fatalf("got %v, want %v", g, want)
	}
}

func TestExpandRecursiveSkipsNoiseAndNotice(t *testing.T) {
	root := tree(t)
	got, err := Expand([]string{root}, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"LICENSE", "LICENSE-MIT", "sub/LICENSE", "sub/deep/LICENSE-APACHE"}
	if g := rel(t, root, got); !reflect.DeepEqual(g, want) {
		t.Fatalf("got %v, want %v", g, want)
	}
}

func TestExpandGlob(t *testing.T) {
	root := tree(t)
	got, err := Expand([]string{filepath.Join(root, "LICENSE*")}, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"LICENSE", "LICENSE-MIT"}
	if g := rel(t, root, got); !reflect.DeepEqual(g, want) {
		t.Fatalf("got %v, want %v", g, want)
	}

	got, err = Expand([]string{filepath.Join(root, "**", "LICENSE*")}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) < 4 {
		t.Fatalf("** glob matched only %v", rel(t, root, got))
	}
}

func TestExpandDeduplicatesAndSorts(t *testing.T) {
	root := tree(t)
	got, err := Expand([]string{
		filepath.Join(root, "LICENSE-MIT"), filepath.Join(root, "LICENSE"), filepath.Join(root, "LICENSE*"),
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"LICENSE", "LICENSE-MIT"}
	if g := rel(t, root, got); !reflect.DeepEqual(g, want) {
		t.Fatalf("got %v, want %v", g, want)
	}
}

func TestExpandNoMatchIsAnError(t *testing.T) {
	root := tree(t)
	for _, arg := range []string{
		filepath.Join(root, "NOPE*"),
		filepath.Join(root, "onlynotice"), // NOTICE is not license text
	} {
		if _, err := Expand([]string{arg}, false); !errors.Is(err, ErrNoMatch) {
			t.Errorf("%s: err %v, want ErrNoMatch", arg, err)
		}
	}
	// An empty directory selects nothing even when recursive.
	empty := t.TempDir()
	if _, err := Expand([]string{empty}, true); !errors.Is(err, ErrNoMatch) {
		t.Errorf("empty dir: err %v, want ErrNoMatch", err)
	}
}

func TestExpandMissingLiteralIsKept(t *testing.T) {
	p := filepath.Join(t.TempDir(), "LICENSE")
	got, err := Expand([]string{p}, false)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("file unexpectedly exists")
	}
}

func TestIsLicenseFileName(t *testing.T) {
	yes := []string{"LICENSE", "license", "LICENSE.md", "LICENSE.txt", "LICENSE-MIT", "LICENSE_APACHE", "LICENCE", "License-2.0"}
	no := []string{"NOTICE", "license.go", "license.json", "LICENSES", "licensee", "README.md", "COPYING", "LICENSE_test.go"}
	for _, n := range yes {
		if !IsLicenseFileName(n) {
			t.Errorf("%q should be a license file", n)
		}
	}
	for _, n := range no {
		if IsLicenseFileName(n) {
			t.Errorf("%q should not be a license file", n)
		}
	}
}
