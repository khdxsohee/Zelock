package vault

import (
	"bufio"
	"context"
	"os"
	"path/filepath"

	zc "zelock/internal/crypto"
)

// Check decrypts a container without writing anything. Use it to test a backup,
// or to confirm a password before deleting your only other copy.
func Check(ctx context.Context, path, password string, emit func(Progress)) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	h, _, err := zc.ReadHeader(bufio.NewReader(f))
	f.Close()
	if err != nil {
		return err
	}

	key := zc.DeriveKey([]byte(password), h.Salt[:], zc.Params{Time: h.Time, Memory: h.Memory, Threads: h.Threads})
	defer zc.Wipe(key)

	if err := verify(ctx, path, key, emit); err != nil {
		return err
	}
	emit(Progress{Phase: "checked", File: filepath.Base(path), Percent: 100})
	return nil
}
