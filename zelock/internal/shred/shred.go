package shred

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Path overwrites file contents with random bytes, renames the file, then
// deletes it. One pass is enough for modern drives; extra passes are theatre.
//
// Honest limit: on SSD/NVMe (wear leveling), journaling filesystems, shadow
// copies and cloud-synced folders, overwriting cannot guarantee that older
// physical copies are gone. Full-disk encryption is the answer there.
func Path(ctx context.Context, path string, cb func(int64)) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return file(ctx, path, cb)
	}

	var files, dirs []string
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			dirs = append(dirs, p)
		} else {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return err
	}

	var firstErr error
	for _, f := range files {
		if err := file(ctx, f, cb); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dirs))) // children before parents
	for _, d := range dirs {
		if err := os.Remove(d); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func file(ctx context.Context, path string, cb func(int64)) error {
	_ = os.Chmod(path, 0600)

	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return os.Remove(path) // in use or protected: plain delete
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		f.Close()
		return os.Remove(path)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return os.Remove(path)
	}

	buf := make([]byte, 256*1024)
	left := size
	for left > 0 {
		if err := ctx.Err(); err != nil {
			f.Close()
			return err
		}
		n := int64(len(buf))
		if n > left {
			n = left
		}
		if _, err := rand.Read(buf[:n]); err != nil {
			break
		}
		if _, err := f.Write(buf[:n]); err != nil {
			break
		}
		left -= n
		if cb != nil {
			cb(n)
		}
	}
	f.Sync()
	f.Truncate(0)
	f.Sync()
	f.Close()

	tmp := filepath.Join(filepath.Dir(path), randomName())
	if err := os.Rename(path, tmp); err != nil {
		return os.Remove(path)
	}
	return os.Remove(tmp)
}

func randomName() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}
