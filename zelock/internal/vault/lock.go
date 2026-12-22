package vault

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	zc "zelock/internal/crypto"
	"zelock/internal/shred"
)

// Lock writes src into a .zelock container, verifies it by decrypting the whole
// thing, and only then removes the original.
func Lock(ctx context.Context, src, password string, doShred bool, emit func(Progress)) (string, error) {
	src, err := filepath.Abs(src)
	if err != nil {
		return "", err
	}
	if err := guard(src); err != nil {
		return "", err
	}
	info, err := os.Lstat(src)
	if err != nil {
		return "", err
	}
	isDir := info.IsDir()
	if !isDir && !info.Mode().IsRegular() {
		return "", errors.New("only regular files and folders can be locked")
	}

	emit(Progress{Phase: "scan", File: filepath.Base(src)})
	total, err := measure(src)
	if err != nil {
		return "", err
	}

	kind := zc.KindFile
	if isDir {
		kind = zc.KindDir
	}

	out := uniquePath(src+".zelock", false)
	tmp := out + ".part"

	h := zc.Header{
		Kind: kind, Chunk: zc.ChunkSize,
		Time: zc.DefaultParams.Time, Memory: zc.DefaultParams.Memory, Threads: zc.DefaultParams.Threads,
	}
	copy(h.Salt[:], zc.RandomBytes(zc.SaltLen))
	copy(h.Prefix[:], zc.RandomBytes(zc.PrefixLen))
	hb := h.Bytes()

	key := zc.DeriveKey([]byte(password), h.Salt[:], zc.DefaultParams)
	defer zc.Wipe(key)

	if err := writeContainer(ctx, tmp, hb, h, key, src, isDir, total, emit); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := verify(ctx, tmp, key, emit); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, out); err != nil {
		os.Remove(tmp)
		return "", err
	}

	// The container is complete and verified at this point, so removing the
	// original is safe even if the user cancels halfway through the shred.
	var delErr error
	if doShred {
		var wiped int64
		delErr = shred.Path(ctx, src, func(n int64) {
			wiped += n
			emit(Progress{Phase: "shred", File: filepath.Base(src), Percent: pct(wiped, total)})
		})
	} else {
		delErr = os.RemoveAll(src)
	}
	if delErr != nil {
		emit(Progress{Phase: "warn", File: "locked, but the original could not be deleted"})
	}

	emit(Progress{Phase: "locked", File: filepath.Base(out), Percent: 100})
	return out, nil
}

func writeContainer(ctx context.Context, tmp string, hb []byte, h zc.Header, key []byte,
	src string, isDir bool, total int64, emit func(Progress)) error {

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

	// Original name lives inside the ciphertext, not in the header.
	name := filepath.Base(src)
	if len(name) == 0 || len(name) > 255 {
		return errors.New("invalid source name")
	}
	var lb [2]byte
	binary.LittleEndian.PutUint16(lb[:], uint16(len(name)))
	if _, err := ew.Write(lb[:]); err != nil {
		return err
	}
	if _, err := ew.Write([]byte(name)); err != nil {
		return err
	}

	var done int64
	if isDir {
		err = tarDir(ctx, src, ew, total, &done, emit)
	} else {
		var sf *os.File
		if sf, err = os.Open(src); err == nil {
			pr := &progressReader{ctx: ctx, r: sf, done: &done, total: total,
				file: name, phase: "encrypt", emit: emit}
			_, err = io.Copy(ew, pr)
			sf.Close()
		}
	}
	if err != nil {
		return err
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
	if _, err := io.Copy(io.Discard, dr); err != nil {
		return fmt.Errorf("verification failed: %w", err)
	}
	return nil
}
