package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseArgsModeAndPaths(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(a, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	r := parseArgs([]string{"--unlock", a})
	if r.Mode != "unlock" {
		t.Fatalf("mode = %q", r.Mode)
	}
	if len(r.Paths) != 1 || r.Paths[0] != a {
		t.Fatalf("paths = %v", r.Paths)
	}
}

func TestParseArgsShortFlags(t *testing.T) {
	for flag, want := range map[string]string{"-l": "lock", "-u": "unlock", "-c": "check", "-s": "salvage"} {
		if got := parseArgs([]string{flag}).Mode; got != want {
			t.Fatalf("%s gave %q", flag, got)
		}
	}
}

func TestParseArgsSkipsUnknownFlags(t *testing.T) {
	r := parseArgs([]string{"--nonsense", "--lock"})
	if r.Mode != "lock" || len(r.Paths) != 0 {
		t.Fatalf("got %+v", r)
	}
}

func TestParseArgsStripsExePath(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip("no executable path")
	}
	r := parseArgs([]string{exe, "--check"})
	if r.Mode != "check" || len(r.Paths) != 0 {
		t.Fatalf("exe path leaked into paths: %+v", r)
	}
}

func TestParseArgsBarePathsKeepMode(t *testing.T) {
	dir := t.TempDir()
	r := parseArgs([]string{dir})
	if r.Mode != "" || len(r.Paths) != 1 {
		t.Fatalf("got %+v", r)
	}
}
