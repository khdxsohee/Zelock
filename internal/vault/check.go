package vault

import (
	"context"
	"io"
	"path/filepath"
)

// Check decrypts a container without writing anything.
func Check(ctx context.Context, path, password string, kfHash []byte, emit func(Progress)) error {
	c, err := openContainer(ctx, path, password, kfHash, "verify", emit)
	if err != nil {
		return err
	}
	defer c.Close()

	if _, err := io.Copy(io.Discard, ctxReader{ctx: ctx, r: c.plain}); err != nil {
		return mapReadErr(err)
	}
	if c.gz != nil {
		if err := c.gz.Close(); err != nil {
			return mapReadErr(err)
		}
	}
	emit(Progress{Phase: "checked", File: filepath.Base(path), Percent: 100})
	return nil
}
