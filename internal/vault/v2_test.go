package vault

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	zc "zelock/internal/crypto"
)

func compressible(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('a' + i%7)
	}
	return b
}

func writeRaw(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestPlainStaysVersion1(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	writeFile(t, src, 4096)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(res.Container)
	if b[4] != zc.Version1 {
		t.Fatalf("plain container wrote version %d", b[4])
	}
}

func TestCompressRoundTripAndVersion(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "text.txt")
	data := compressible(2 << 20)
	writeRaw(t, src, data)

	res, err := Lock(context.Background(), src, pass, LockOptions{Compress: true}, noop)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(res.Container)
	if b[4] != zc.Version2 || b[7] != zc.CodecGzip {
		t.Fatalf("expected v2 gzip, got version %d codec %d", b[4], b[7])
	}
	if int64(len(b)) >= int64(len(data))/2 {
		t.Fatalf("compression did not shrink: %d vs %d", len(b), len(data))
	}
	out, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(out)
	if !bytes.Equal(got, data) {
		t.Fatal("compressed round-trip differs")
	}
}

func TestCompressFolder(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Tree")
	writeRaw(t, filepath.Join(src, "a.txt"), compressible(400*1024))
	writeRaw(t, filepath.Join(src, "sub", "b.txt"), compressible(200*1024))
	want := snapshot(t, src)

	res, err := Lock(context.Background(), src, pass, LockOptions{Compress: true}, noop)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	compare(t, want, snapshot(t, out))
}

func TestKeyfile(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "key.bin")
	writeFile(t, key, 512)
	kf, err := zc.KeyfileDigest(key)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "a.txt")
	want := writeFile(t, src, 100*1024)

	res, err := Lock(context.Background(), src, pass, LockOptions{KeyfileHash: kf}, noop)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(res.Container)
	if b[4] != zc.Version2 || b[6]&zc.FlagKeyfile == 0 {
		t.Fatal("keyfile flag not written")
	}

	if _, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop); err == nil ||
		!strings.Contains(err.Error(), "needs a key file") {
		t.Fatalf("expected key file requirement, got %v", err)
	}

	other := filepath.Join(dir, "other.bin")
	writeFile(t, other, 512)
	wrong, _ := zc.KeyfileDigest(other)
	if _, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{KeyfileHash: wrong}, noop); err == nil {
		t.Fatal("wrong key file accepted")
	}

	out, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{KeyfileHash: kf}, noop)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(out)
	if !bytes.Equal(got, want) {
		t.Fatal("keyfile round-trip differs")
	}
}

func TestKeyfileNotUsedRejected(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	writeFile(t, src, 4096)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	kf, _ := zc.KeyfileDigest(res.Container)
	_, err = Unlock(context.Background(), res.Container, pass, UnlockOptions{KeyfileHash: kf}, noop)
	if err == nil || !strings.Contains(err.Error(), "does not use a key file") {
		t.Fatalf("expected rejection, got %v", err)
	}
}

func TestBundle(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "Photos")
	writeFile(t, filepath.Join(a, "one.jpg"), 50*1024)
	writeFile(t, filepath.Join(a, "deep", "two.jpg"), 20*1024)
	b := filepath.Join(dir, "note.txt")
	writeFile(t, b, 300)
	c := filepath.Join(dir, "clip.bin")
	writeFile(t, c, 300*1024)

	res, err := LockBundle(context.Background(), []string{a, b, c}, pass,
		LockOptions{Name: "MyBundle", Compress: true}, noop)
	if err != nil {
		t.Fatal(err)
	}
	hdr, _ := os.ReadFile(res.Container)
	if hdr[5] != zc.KindBundle || hdr[4] != zc.Version2 {
		t.Fatal("bundle header wrong")
	}
	for _, p := range []string{a, b, c} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("%s was not removed", p)
		}
	}
	out, err := Unlock(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(out) != "MyBundle" {
		t.Fatalf("bundle restored as %s", filepath.Base(out))
	}
	for _, rel := range []string{"Photos/one.jpg", "Photos/deep/two.jpg", "note.txt", "clip.bin"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("missing %s", rel)
		}
	}
}

func TestBundleDuplicateNames(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "one", "same.txt")
	b := filepath.Join(dir, "two", "same.txt")
	writeFile(t, a, 10)
	writeFile(t, b, 20)
	_, err := LockBundle(context.Background(), []string{a, b}, pass, LockOptions{}, noop)
	if err == nil || !strings.Contains(err.Error(), "both named") {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}
}

func TestBundleNestedSources(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "Tree")
	child := filepath.Join(parent, "inner")
	writeFile(t, filepath.Join(parent, "a.txt"), 10)
	writeFile(t, filepath.Join(child, "b.txt"), 10)
	_, err := LockBundle(context.Background(), []string{parent, child}, pass, LockOptions{}, noop)
	if err == nil || !strings.Contains(err.Error(), "inside another") {
		t.Fatalf("expected nesting rejection, got %v", err)
	}
}

func TestSalvageTruncatedFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "big.bin")
	want := writeFile(t, src, 4<<20)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(res.Container)
	cut := b[:len(b)-len(b)/3]
	os.WriteFile(res.Container, cut, 0600)

	r, err := Salvage(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if r.Complete || r.Recovered == 0 || r.Output == "" {
		t.Fatalf("unexpected salvage result: %+v", r)
	}
	if !strings.HasSuffix(r.Output, ".partial") {
		t.Fatalf("partial output not labelled: %s", r.Output)
	}
	got, _ := os.ReadFile(r.Output)
	if !bytes.Equal(got, want[:len(got)]) {
		t.Fatal("recovered prefix does not match the original")
	}
	after, _ := os.ReadFile(res.Container)
	if !bytes.Equal(after, cut) {
		t.Fatal("salvage modified the container")
	}
}

func TestSalvageWrongPassword(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	writeFile(t, src, 100*1024)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Salvage(context.Background(), res.Container, "wrong one", UnlockOptions{}, noop); err == nil {
		t.Fatal("salvage accepted a wrong password")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("salvage wrote files on failure: %d", len(entries))
	}
}

func TestSalvageIntactRenamesNormally(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	want := writeFile(t, src, 50*1024)
	res, err := Lock(context.Background(), src, pass, LockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Salvage(context.Background(), res.Container, pass, UnlockOptions{}, noop)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Complete || strings.Contains(r.Output, "partial") {
		t.Fatalf("intact container should restore normally: %+v", r)
	}
	got, _ := os.ReadFile(r.Output)
	if !bytes.Equal(got, want) {
		t.Fatal("salvage of intact container differs")
	}
}

func TestV1HeaderCannotClaimGzip(t *testing.T) {
	h := zc.Header{Kind: zc.KindFile, Chunk: zc.ChunkSize, Time: 1, Memory: 8 * 1024, Threads: 1}
	b := h.Bytes()
	b[7] = zc.CodecGzip // version stays 1
	if _, err := zc.ParseHeader(b); err == nil {
		t.Fatal("v1 header with a codec was accepted")
	}
}
