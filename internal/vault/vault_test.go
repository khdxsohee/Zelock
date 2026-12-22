package vault

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pass = "four random words for testing"

func noop(Progress) {}

func writeFile(t *testing.T, path string, size int) []byte {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, size)
	rand.Read(b)
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return b
}

// snapshot maps relative paths to contents. Directories map to nil.
func snapshot(t *testing.T, root string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if rel == "." {
			return nil
		}
		if info.IsDir() {
			out[filepath.ToSlash(rel)+"/"] = nil
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = b
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func compare(t *testing.T, want, got map[string][]byte) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("entry count: want %d, got %d", len(want), len(got))
	}
	for k, v := range want {
		gv, ok := got[k]
		if !ok {
			t.Fatalf("missing %s", k)
		}
		if !bytes.Equal(v, gv) {
			t.Fatalf("content mismatch at %s", k)
		}
	}
}

func TestLockUnlockFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "clip.bin")
	want := writeFile(t, src, 2<<20)

	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("original was not removed")
	}
	out, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("restored file differs")
	}
}

func TestLockUnlockFolder(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Tree")
	writeFile(t, filepath.Join(src, "a.txt"), 1200)
	writeFile(t, filepath.Join(src, "sub", "deep", "b.bin"), 300*1024)
	if err := os.MkdirAll(filepath.Join(src, "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	want := snapshot(t, src)

	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skipped) != 0 {
		t.Fatalf("unexpected skips: %v", res.Skipped)
	}
	out, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	compare(t, want, snapshot(t, out))
}

func TestShredRemovesOriginal(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "secret.txt")
	want := writeFile(t, src, 150*1024)

	res, err := Lock(context.Background(), src, pass, LockOptions{Shred: true}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("original survived shredding")
	}
	out, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(out)
	if !bytes.Equal(got, want) {
		t.Fatal("restored file differs after shred")
	}
}

func TestOutputDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src", "a.txt")
	outDir := filepath.Join(dir, "out")
	writeFile(t, src, 4096)
	os.MkdirAll(outDir, 0700)

	res, err := Lock(context.Background(), src, pass, LockOptions{OutDir: outDir}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(res.Container) != outDir {
		t.Fatalf("container landed in %s", filepath.Dir(res.Container))
	}
	dest, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{OutDir: outDir}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(dest) != outDir {
		t.Fatal("unlock ignored the output folder")
	}
}

func TestOutputInsideSourceRejected(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Tree")
	writeFile(t, filepath.Join(src, "a.txt"), 100)
	inner := filepath.Join(src, "inner")
	os.MkdirAll(inner, 0700)

	_, err := Lock(context.Background(), src, pass, LockOptions{OutDir: inner}, noop)
	if err == nil || !strings.Contains(err.Error(), "inside") {
		t.Fatalf("expected rejection, got %v", err)
	}
}

func TestCancelKeepsOriginal(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "big.bin")
	writeFile(t, src, 1<<20)

	ctx, cancel := context.WithCancel(context.Background())
	emit := func(p Progress) {
		if p.Phase == "scan" {
			cancel()
		}
	}
	_, err := Lock(ctx, src, pass, LockOptions{}, emit)
	if err == nil {
		t.Fatal("expected cancellation")
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatal("original was touched on cancel")
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".part") || strings.HasSuffix(e.Name(), ".zelock") {
			t.Fatalf("leftover file: %s", e.Name())
		}
	}
}

func TestWrongPasswordWritesNothing(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	writeFile(t, src, 8192)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Unlock(context.Background(), res.Container, "not the password", UnlockOptions{}, noop); err == nil {
		t.Fatal("expected failure")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("unlock left files behind: %d", len(entries))
	}
}

func TestTamperDetected(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	writeFile(t, src, 8192)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(res.Container)
	b[len(b)-30] ^= 0xFF
	os.WriteFile(res.Container, b, 0600)

	if _, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop); err == nil {
		t.Fatal("tampering was not detected")
	}
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	writeFile(t, src, 200*1024)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(res.Container)

	if err := Check(context.Background(), res.Container, pass, nil, noop); err != nil {
		t.Fatalf("valid container failed check: %v", err)
	}
	if err := Check(context.Background(), res.Container, "bad password", nil, noop); err == nil {
		t.Fatal("check accepted a wrong password")
	}
	after, _ := os.ReadFile(res.Container)
	if !bytes.Equal(before, after) {
		t.Fatal("check modified the container")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("check wrote files to disk")
	}
}

func TestNameCollision(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	writeFile(t, src, 100)
	first, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, src, 200)
	second, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if first.Container == second.Container {
		t.Fatal("second lock overwrote the first container")
	}
	if !strings.Contains(second.Container, "(2)") {
		t.Fatalf("expected a suffix, got %s", second.Container)
	}
}

func TestUntarRejectsEscape(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	tw.WriteHeader(&tar.Header{Name: "../evil.txt", Mode: 0600, Size: 3, Typeflag: tar.TypeReg})
	tw.Write([]byte("bad"))
	tw.Close()

	root := filepath.Join(t.TempDir(), "out")
	if err := untar(context.Background(), root, &buf); err == nil {
		t.Fatal("path escape was allowed")
	}
}

func TestDriveRootRejected(t *testing.T) {
	if _, err := Lock(context.Background(), `C:\`, pass, LockOptions{}, noop); err == nil {
		t.Fatal("drive root was accepted")
	}
}
