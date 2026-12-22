package vault

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	zc "zelock/internal/crypto"
	"zelock/internal/shred"
)

// Lock writes one file or folder into a container, verifies it, then removes the
// original. If any file was skipped the originals are kept, because those files
// are not inside the container.
func Lock(ctx context.Context, src, password string, opts LockOptions, emit func(Progress)) (LockResult, error) {
	var res LockResult

	src, err := filepath.Abs(src)
	if err != nil {
		return res, err
	}
	if err := guard(src); err != nil {
		return res, err
	}
	info, err := os.Lstat(src)
	if err != nil {
		return res, err
	}
	isDir := info.IsDir()
	if !isDir && !info.Mode().IsRegular() {
		return res, errors.New("only regular files and folders can be locked")
	}

	outDir, err := resolveOut(src, opts.OutDir)
	if err != nil {
		return res, err
	}
	if isDir && isInside(src, outDir) {
		return res, errors.New("output folder cannot be inside the folder being locked")
	}

	emit(Progress{Phase: "scan", File: filepath.Base(src)})
	total, err := measure(src)
	if err != nil {
		return res, err
	}
	if err := ensureSpace(outDir, total); err != nil {
		return res, err
	}

	kind := zc.KindFile
	if isDir {
		kind = zc.KindDir
	}
	name := filepath.Base(src)
	h, hb := newHeader(kind, opts.Compress, opts.KeyfileHash)
	key := deriveFor(password, opts.KeyfileHash, h)
	defer zc.Wipe(key)

	out := uniquePath(filepath.Join(outDir, name+".zelock"), false)
	tmp := out + ".part"

	payload := func(w io.Writer) error {
		var done int64
		if isDir {
			tw := tar.NewWriter(w)
			if err := tarTree(ctx, tw, src, "", total, &done, emit, &res.Skipped); err != nil {
				return err
			}
			return tw.Close()
		}
		f, err := os.Open(src)
		if err != nil {
			return err
		}
		defer f.Close()
		pr := &progressReader{ctx: ctx, r: f, done: &done, total: total,
			file: name, phase: "encrypt", emit: emit}
		_, err = io.Copy(w, pr)
		return err
	}

	if err := writeContainer(tmp, hb, h, key, name, payload); err != nil {
		os.Remove(tmp)
		return res, err
	}
	if err := verify(ctx, tmp, key, emit); err != nil {
		os.Remove(tmp)
		return res, err
	}
	if err := os.Rename(tmp, out); err != nil {
		os.Remove(tmp)
		return res, err
	}
	res.Container = out

	removeOriginals(ctx, []string{src}, opts.Shred, total, res.Skipped, emit)
	emit(Progress{Phase: "locked", File: filepath.Base(out), Percent: 100})
	return res, nil
}

// LockBundle packs several items into one container. It always restores as a
// folder named after the bundle.
func LockBundle(ctx context.Context, srcs []string, password string, opts LockOptions, emit func(Progress)) (LockResult, error) {
	var res LockResult
	if len(srcs) < 2 {
		return res, errors.New("a bundle needs at least two items")
	}

	name := strings.TrimSpace(opts.Name)
	if name == "" {
		name = "Bundle"
	}
	if !safeBaseName(name) {
		return res, errors.New("invalid bundle name")
	}

	abs := make([]string, 0, len(srcs))
	seen := map[string]bool{}
	var total int64
	var firstDir string

	for _, s := range srcs {
		p, err := filepath.Abs(s)
		if err != nil {
			return res, err
		}
		if err := guard(p); err != nil {
			return res, err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return res, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return res, errors.New("only regular files and folders can be locked")
		}
		base := strings.ToLower(filepath.Base(p))
		if seen[base] {
			return res, fmt.Errorf("two selected items are both named %s", filepath.Base(p))
		}
		seen[base] = true
		n, err := measure(p)
		if err != nil {
			return res, err
		}
		total += n
		if firstDir == "" {
			firstDir = p
		}
		abs = append(abs, p)
	}
	for i, a := range abs {
		for j, b := range abs {
			if i != j && isInside(a, b) {
				return res, errors.New("one selected item is inside another")
			}
		}
	}

	outDir, err := resolveOut(firstDir, opts.OutDir)
	if err != nil {
		return res, err
	}
	for _, p := range abs {
		if isInside(p, outDir) {
			return res, errors.New("output folder cannot be inside a folder being locked")
		}
	}

	emit(Progress{Phase: "scan", File: name})
	if err := ensureSpace(outDir, total); err != nil {
		return res, err
	}

	h, hb := newHeader(zc.KindBundle, opts.Compress, opts.KeyfileHash)
	key := deriveFor(password, opts.KeyfileHash, h)
	defer zc.Wipe(key)

	out := uniquePath(filepath.Join(outDir, name+".zelock"), false)
	tmp := out + ".part"

	payload := func(w io.Writer) error {
		var done int64
		tw := tar.NewWriter(w)
		for _, p := range abs {
			if err := ctx.Err(); err != nil {
				return err
			}
			base := filepath.Base(p)
			info, err := os.Lstat(p)
			if err != nil {
				return err
			}
			if info.IsDir() {
				if err := tarTree(ctx, tw, p, base, total, &done, emit, &res.Skipped); err != nil {
					return err
				}
				continue
			}
			n, err := tarFile(ctx, tw, p, base, info, total, &done, emit)
			if err != nil {
				return err
			}
			if n < 0 {
				res.Skipped = append(res.Skipped, base)
				emit(Progress{Phase: "skip", File: base})
			}
		}
		return tw.Close()
	}

	if err := writeContainer(tmp, hb, h, key, name, payload); err != nil {
		os.Remove(tmp)
		return res, err
	}
	if err := verify(ctx, tmp, key, emit); err != nil {
		os.Remove(tmp)
		return res, err
	}
	if err := os.Rename(tmp, out); err != nil {
		os.Remove(tmp)
		return res, err
	}
	res.Container = out

	removeOriginals(ctx, abs, opts.Shred, total, res.Skipped, emit)
	emit(Progress{Phase: "locked", File: filepath.Base(out), Percent: 100})
	return res, nil
}

func newHeader(kind byte, compress bool, kfHash []byte) (zc.Header, []byte) {
	h := zc.Header{
		Kind: kind, Chunk: zc.ChunkSize,
		Time: zc.DefaultParams.Time, Memory: zc.DefaultParams.Memory, Threads: zc.DefaultParams.Threads,
	}
	if compress {
		h.Codec = zc.CodecGzip
	}
	if len(kfHash) > 0 {
		h.Flags |= zc.FlagKeyfile
	}
	copy(h.Salt[:], zc.RandomBytes(zc.SaltLen))
	copy(h.Prefix[:], zc.RandomBytes(zc.PrefixLen))
	return h, h.Bytes()
}

// removeOriginals only runs when the container holds everything.
func removeOriginals(ctx context.Context, srcs []string, doShred bool, total int64,
	skipped []string, emit func(Progress)) {

	if len(skipped) > 0 {
		emit(Progress{Phase: "warn",
			File: fmt.Sprintf("%d files could not be read, originals kept", len(skipped))})
		return
	}
	var wiped int64
	for _, src := range srcs {
		var err error
		if doShred {
			err = shred.Path(ctx, src, func(n int64) {
				wiped += n
				emit(Progress{Phase: "shred", File: filepath.Base(src), Percent: pct(wiped, total)})
			})
		} else {
			err = os.RemoveAll(src)
		}
		if err != nil {
			emit(Progress{Phase: "warn", File: "locked, but the original could not be deleted"})
		}
	}
}

func writeContainer(tmp string, hb []byte, h zc.Header, key []byte, name string,
	payload func(io.Writer) error) error {

	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	bw := bufio.NewWriterSize(f, 1<<20)
	if _, err := bw.Write(hb); err != nil {
		return err
	}
	ew, err := zc.NewEncryptWriter(bw, key, hb, h)
	if err != nil {
		return err
	}

	var plain io.Writer = ew
	var gz *gzip.Writer
	if h.Codec == zc.CodecGzip {
		if gz, err = gzip.NewWriterLevel(ew, gzip.DefaultCompression); err != nil {
			return err
		}
		plain = gz
	}

	if len(name) == 0 || len(name) > 255 {
		return errors.New("invalid name")
	}
	var lb [2]byte
	binary.LittleEndian.PutUint16(lb[:], uint16(len(name)))
	if _, err := plain.Write(lb[:]); err != nil {
		return err
	}
	if _, err := plain.Write([]byte(name)); err != nil {
		return err
	}

	if err := payload(plain); err != nil {
		return err
	}
	if gz != nil {
		if err := gz.Close(); err != nil {
			return err
		}
	}
	if err := ew.Close(); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	return f.Sync()
}

// verify decrypts the finished container to nowhere. Every GCM tag has to pass
// before we touch the original files.
func verify(ctx context.Context, path string, key []byte, emit func(Progress)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	var done int64
	cr := &progressReader{ctx: ctx, r: f, done: &done, total: st.Size(),
		file: filepath.Base(path), phase: "verify", emit: emit}
	br := bufio.NewReaderSize(cr, 1<<20)

	h, hb, err := zc.ReadHeader(br)
	if err != nil {
		return err
	}
	dr, err := zc.NewDecryptReader(br, key, hb, h)
	if err != nil {
		return err
	}
	var plain io.Reader = dr
	var gz *gzip.Reader
	if h.Codec == zc.CodecGzip {
		if gz, err = gzip.NewReader(dr); err != nil {
			return mapReadErr(err)
		}
		defer gz.Close()
		plain = gz
	}
	if _, err := io.Copy(io.Discard, ctxReader{ctx: ctx, r: plain}); err != nil {
		return fmt.Errorf("verification failed: %w", mapReadErr(err))
	}
	if gz != nil {
		if err := gz.Close(); err != nil {
			return fmt.Errorf("verification failed: %w", mapReadErr(err))
		}
	}
	return nil
}
