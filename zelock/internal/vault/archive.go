package vault

import (
	"archive/tar"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// tarDir streams a folder into the encrypt writer. No temp archive, no
// plaintext ever hits the disk. Symlinks and special files are skipped.
func tarDir(ctx context.Context, root string, w io.Writer, total int64, done *int64, emit func(Progress)) error {
	tw := tar.NewWriter(w)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." {
			return err
		}
		name := filepath.ToSlash(rel)
		info, err := d.Info()
		if err != nil {
			return err
		}

		if d.IsDir() {
			return tw.WriteHeader(&tar.Header{
				Name: name + "/", Mode: 0755, Typeflag: tar.TypeDir,
				ModTime: info.ModTime(), Format: tar.FormatPAX,
			})
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		hdr := &tar.Header{
			Name: name, Mode: int64(info.Mode().Perm()), Size: info.Size(),
			Typeflag: tar.TypeReg, ModTime: info.ModTime(), Format: tar.FormatPAX,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		pr := &progressReader{ctx: ctx, r: f, done: done, total: total,
			file: name, phase: "encrypt", emit: emit}
		n, err := io.Copy(tw, pr)
		f.Close()
		if err != nil {
			return err
		}
		if n != info.Size() {
			return errors.New("file changed while reading: " + name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return tw.Close()
}

// untar restores a folder. Entry names are validated before anything is
// created, so a crafted archive cannot write outside the destination.
func untar(ctx context.Context, root string, r io.Reader) error {
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	tr := tar.NewReader(r)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		target, err := safeJoin(root, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0700); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, ctxReader{ctx: ctx, r: tr})
			out.Close()
			if err != nil {
				return err
			}
			if !hdr.ModTime.IsZero() {
				os.Chtimes(target, hdr.ModTime, hdr.ModTime)
			}
		default:
			// links, devices and other special entries are not restored
		}
	}
}
