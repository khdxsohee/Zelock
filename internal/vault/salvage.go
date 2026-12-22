package vault

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Salvage recovers everything that still authenticates from a damaged container.
// Every chunk before the failure was verified by GCM, so the recovered prefix is
// trustworthy. The container itself is never modified or deleted.
//
// Output is named ".partial" so it can never be mistaken for a full restore. If
// the container turns out to be intact, the result is renamed normally.
func Salvage(ctx context.Context, src, password string, opts UnlockOptions, emit func(Progress)) (SalvageResult, error) {
	var res SalvageResult

	c, err := openContainer(ctx, src, password, opts.KeyfileHash, "decrypt", emit)
	if err != nil {
		return res, err
	}
	defer c.Close()

	abs, err := filepath.Abs(src)
	if err != nil {
		return res, err
	}
	outDir, err := resolveOut(abs, opts.OutDir)
	if err != nil {
		return res, err
	}

	isDir := c.isDir()
	partialName := c.name + ".partial"
	if isDir {
		partialName = c.name + " (partial)"
	}
	dest := uniquePath(filepath.Join(outDir, partialName), isDir)

	var n int64
	if isDir {
		n, err = extract(ctx, dest, c.plain)
	} else {
		n, err = writePlain(ctx, dest, c.plain)
	}
	res.Recovered = n

	if err != nil {
		if ctx.Err() != nil {
			os.RemoveAll(dest)
			return res, ctx.Err()
		}
		res.Output = dest
		res.Reason = mapReadErr(err).Error()
		emit(Progress{Phase: "warn", File: fmt.Sprintf("stopped after %s", humanBytes(n))})
		emit(Progress{Phase: "salvaged", File: filepath.Base(dest), Percent: 100})
		return res, nil
	}

	final := uniquePath(filepath.Join(outDir, c.name), isDir)
	if err := os.Rename(dest, final); err != nil {
		final = dest
	}
	res.Output, res.Complete = final, true
	emit(Progress{Phase: "salvaged", File: filepath.Base(final), Percent: 100})
	return res, nil
}
