package vault

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"

	zc "zelock/internal/crypto"
)

// Unlock restores a container using the name stored inside the encrypted payload.
func Unlock(ctx context.Context, src, password string, opts UnlockOptions, emit func(Progress)) (string, error) {
	src, err := filepath.Abs(src)
	if err != nil {
		return "", err
	}
	f, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	outDir, err := resolveOut(src, opts.OutDir)
	if err != nil {
		return "", err
	}
	if err := ensureSpace(outDir, st.Size()); err != nil {
		return "", err
	}

	var done int64
	cr := &progressReader{ctx: ctx, r: f, done: &done, total: st.Size(),
		file: filepath.Base(src), phase: "decrypt", emit: emit}
	br := bufio.NewReaderSize(cr, 1<<20)

	h, hb, err := zc.ReadHeader(br)
	if err != nil {
		return "", err
	}
	key := zc.DeriveKey([]byte(password), h.Salt[:], zc.Params{Time: h.Time, Memory: h.Memory, Threads: h.Threads})
	defer zc.Wipe(key)

	dr, err := zc.NewDecryptReader(br, key, hb, h)
	if err != nil {
		return "", err
	}

	var lb [2]byte
	if _, err := io.ReadFull(dr, lb[:]); err != nil {
		return "", mapReadErr(err)
	}
	n := binary.LittleEndian.Uint16(lb[:])
	if n == 0 || n > 255 {
		return "", zc.ErrCorrupt
	}
	nb := make([]byte, n)
	if _, err := io.ReadFull(dr, nb); err != nil {
		return "", mapReadErr(err)
	}
	name := string(nb)
	if !safeBaseName(name) {
		return "", zc.ErrCorrupt
	}

	isDir := h.Kind == zc.KindDir
	dest := uniquePath(filepath.Join(outDir, name), isDir)

	if isDir {
		err = untar(ctx, dest, dr)
	} else {
		err = writePlain(ctx, dest, dr)
	}
	if err != nil {
		os.RemoveAll(dest)
		return "", err
	}

	emit(Progress{Phase: "unlocked", File: filepath.Base(dest), Percent: 100})
	return dest, nil
}

func writePlain(ctx context.Context, dest string, r io.Reader) error {
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, ctxReader{ctx: ctx, r: r})
	cerr := out.Close()
	if err != nil {
		return err
	}
	return cerr
}

func mapReadErr(err error) error {
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		return zc.ErrCorrupt
	}
	return err
}
