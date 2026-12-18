package vault

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func Lock(srcPath, password, outPath string) error {
	tmp := outPath + ".tmp"

	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}

	pr, pw := io.Pipe()
	zipErr := make(chan error, 1)

	go func() {
		zw := zip.NewWriter(pw)

		if err := addPathToZip(srcPath, zw); err != nil {
			zw.Close()
			pw.CloseWithError(err)
			zipErr <- err
			return
		}

		if err := zw.Close(); err != nil {
			pw.CloseWithError(err)
			zipErr <- err
			return
		}

		pw.Close()
		zipErr <- nil
	}()

	if err := EncryptStream(pr, out, password); err != nil {
		pr.CloseWithError(err)
		out.Close()
		<-zipErr
		os.Remove(tmp)
		return err
	}

	if err := out.Sync(); err != nil {
		out.Close()
		<-zipErr
		os.Remove(tmp)
		return err
	}

	if err := out.Close(); err != nil {
		<-zipErr
		os.Remove(tmp)
		return err
	}

	if err := <-zipErr; err != nil {
		os.Remove(tmp)
		return err
	}

	if err := Verify(tmp, password); err != nil {
		os.Remove(tmp)
		return err
	}

	if err := os.Rename(tmp, outPath); err != nil {
		os.Remove(tmp)
		return err
	}

	return ShredPath(srcPath)
}

func Verify(path, password string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return DecryptStream(f, io.Discard, password)
}

func Unlock(zPath, password, destDir string) error {
	tmp, err := os.CreateTemp(destDir, ".zelock-unlock-*.tmp")
	if err != nil {
		return err
	}

	tmpName := tmp.Name()
	defer func() {
		_ = ShredPath(tmpName)
	}()

	f, err := os.Open(zPath)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := DecryptStream(f, tmp, password); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	return extractZip(tmpName, destDir)
}

func addPathToZip(srcPath string, zw *zip.Writer) error {
	info, err := os.Stat(srcPath)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return filepath.WalkDir(srcPath, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.Type()&fs.ModeSymlink != 0 {
				return errors.New("symlink not supported")
			}

			rel, err := filepath.Rel(srcPath, p)
			if err != nil {
				return err
			}

			if rel == "." {
				return nil
			}

			name := filepath.ToSlash(rel)

			if d.IsDir() {
				_, err := zw.CreateHeader(&zip.FileHeader{
					Name: name + "/",
				})
				return err
			}

			fileInfo, err := d.Info()
			if err != nil {
				return err
			}

			fh, err := zip.FileInfoHeader(fileInfo)
			if err != nil {
				return err
			}

			fh.Name = name
			fh.Method = zip.Deflate

			w, err := zw.CreateHeader(fh)
			if err != nil {
				return err
			}

			f, err := os.Open(p)
			if err != nil {
				return err
			}
			defer f.Close()

			_, err = io.Copy(w, f)
			return err
		})
	}

	fh, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}

	fh.Name = filepath.Base(srcPath)
	fh.Method = zip.Deflate

	w, err := zw.CreateHeader(fh)
	if err != nil {
		return err
	}

	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(w, f)
	return err
}

func extractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	destDir = filepath.Clean(destDir)

	for _, f := range r.File {
		name := filepath.Clean(f.Name)

		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			return ErrInvalidFile
		}

		target := filepath.Join(destDir, name)

		if target != destDir && !strings.HasPrefix(target, destDir+string(os.PathSeparator)) {
			return ErrInvalidFile
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0700); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		if err != nil {
			rc.Close()
			return err
		}

		if _, err := io.Copy(out, rc); err != nil {
			out.Close()
			rc.Close()
			return err
		}

		if err := out.Sync(); err != nil {
			out.Close()
			rc.Close()
			return err
		}

		out.Close()
		rc.Close()
	}

	return nil
}
