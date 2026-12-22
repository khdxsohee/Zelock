package vault

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"

	zc "zelock/internal/crypto"
)

// container is an opened, authenticated container ready to read plaintext from.
type container struct {
	f     *os.File
	h     zc.Header
	key   []byte
	name  string
	plain io.Reader
	gz    *gzip.Reader
	size  int64
}

func deriveFor(password string, kfHash []byte, h zc.Header) []byte {
	p := zc.Params{Time: h.Time, Memory: h.Memory, Threads: h.Threads}
	if len(kfHash) > 0 {
		return zc.DeriveKeyWithKeyfile([]byte(password), h.Salt[:], kfHash, p)
	}
	return zc.DeriveKey([]byte(password), h.Salt[:], p)
}

// openContainer reads the header, derives the key, opens the decrypt stream and
// pulls out the stored name. Nothing is written to disk.
func openContainer(ctx context.Context, path, password string, kfHash []byte,
	phase string, emit func(Progress)) (*container, error) {

	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}

	var done int64
	cr := &progressReader{ctx: ctx, r: f, done: &done, total: st.Size(),
		file: filepath.Base(path), phase: phase, emit: emit}
	br := bufio.NewReaderSize(cr, 1<<20)

	h, hb, err := zc.ReadHeader(br)
	if err != nil {
		f.Close()
		return nil, err
	}
	if h.UsesKeyfile() && len(kfHash) == 0 {
		f.Close()
		return nil, errors.New("this container needs a key file")
	}
	if !h.UsesKeyfile() && len(kfHash) > 0 {
		f.Close()
		return nil, errors.New("this container does not use a key file")
	}

	key := deriveFor(password, kfHash, h)
	dr, err := zc.NewDecryptReader(br, key, hb, h)
	if err != nil {
		zc.Wipe(key)
		f.Close()
		return nil, err
	}

	c := &container{f: f, h: h, key: key, plain: dr, size: st.Size()}
	if h.Codec == zc.CodecGzip {
		if c.gz, err = gzip.NewReader(dr); err != nil {
			c.Close()
			return nil, mapReadErr(err)
		}
		c.plain = c.gz
	}

	var lb [2]byte
	if _, err := io.ReadFull(c.plain, lb[:]); err != nil {
		c.Close()
		return nil, mapReadErr(err)
	}
	n := binary.LittleEndian.Uint16(lb[:])
	if n == 0 || n > 255 {
		c.Close()
		return nil, zc.ErrCorrupt
	}
	nb := make([]byte, n)
	if _, err := io.ReadFull(c.plain, nb); err != nil {
		c.Close()
		return nil, mapReadErr(err)
	}
	c.name = string(nb)
	if !safeBaseName(c.name) {
		c.Close()
		return nil, zc.ErrCorrupt
	}
	return c, nil
}

func (c *container) Close() {
	if c.gz != nil {
		c.gz.Close()
	}
	zc.Wipe(c.key)
	c.f.Close()
}

func (c *container) isDir() bool { return c.h.Kind != zc.KindFile }

func mapReadErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, zc.ErrPassword):
		return zc.ErrPassword
	case errors.Is(err, zc.ErrCorrupt):
		return zc.ErrCorrupt
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF),
		errors.Is(err, gzip.ErrHeader), errors.Is(err, gzip.ErrChecksum):
		return zc.ErrCorrupt
	}
	return err
}
