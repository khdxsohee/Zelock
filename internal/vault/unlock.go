package vault

import (
	"context"
	"io"
	"os"
	"path/filepath"
)

// Unlock restores a container using the name stored inside the encrypted payload.
func Unlock(ctx context.Context, src, password string, opts UnlockOptions, emit func(Progress)) (string, error) {
	c, err := openContainer(ctx, src, password, opts.KeyfileHash, "decrypt", emit)
	if err != nil {
		return "", err
	}
	defer c.Close()

	abs, err := filepath.Abs(src)
	if err != nil {
		return "", err
	}
	outDir, err := resolveOut(abs, opts.OutDir)
	if err != nil {
		return "", err
	}
	if err := ensureSpace(outDir, c.size); err != nil {
		return "", err
	}

	dest := uniquePath(filepath.Join(outDir, c.name), c.isDir())
	if c.isDir() {
		_, err = extract(ctx, dest, c.plain)
	} else {
		_, err = writePlain(ctx, dest, c.plain)
		if err == nil && c.gz != nil {
			err = c.gz.Close()
		}
	}
	if err != nil {
		os.RemoveAll(dest)
		return "", mapReadErr(err)
	}

	emit(Progress{Phase: "unlocked", File: filepath.Base(dest), Percent: 100})
	return dest, nil
}

func writePlain(ctx context.Context, dest string, r io.Reader) (int64, error) {
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, ctxReader{ctx: ctx, r: r})
	cerr := out.Close()
	if err != nil {
		return n, err
	}
	return n, cerr
}
