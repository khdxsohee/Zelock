package vault

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func ShredPath(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}

	if info.Mode()&fs.ModeSymlink != 0 {
		return errors.New("symlink not supported")
	}

	_ = os.Chmod(path, 0700)

	if info.IsDir() {
		return shredDir(path)
	}

	return shredFile(path)
}

func shredFile(path string) error {
	_ = os.Chmod(path, 0600)

	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}

	size := info.Size()
	buf := make([]byte, 1<<20)
	var pos int64

	for pos < size {
		n := int(size - pos)
		if n > len(buf) {
			n = len(buf)
		}

		if _, err := f.WriteAt(buf[:n], pos); err != nil {
			f.Close()
			return err
		}

		pos += int64(n)
	}

	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return os.Remove(path)
}

func shredDir(root string) error {
	var dirs []string

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			dirs = append(dirs, p)
			return nil
		}

		return shredFile(p)
	})

	if err != nil {
		return err
	}

	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Chmod(dirs[i], 0700)
		_ = os.Remove(dirs[i])
	}

	return nil
}
