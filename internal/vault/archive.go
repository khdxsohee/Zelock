package vault

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// tarDir streams a folder into the encrypt writer. No temp archive, no plaintext
// on disk. Symlinks and special files are skipped.
//
// A file is opened before its TAR header is written, so an unreadable file can be
// skipped cleanly. Once bytes are on the wire a read failure aborts the job,
// because a half-written entry would desync the whole stream.
func tarDir(ctx context.Context, root string, w io.Writer, total int64, done *int64,
	emit func(Progress), skipped *[]string) error {

	tw := tar.NewWriter(w)
	note := func(name string) {
		*skipped = append(*skipped, name)
		if emit != nil {
			emit(Progress{Phase: "skip", File: name})
		}
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		name := filepath.ToSlash(rel)

		if walkErr != nil {
			note(name)
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			note(name)
			return nil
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

		f, err := os.Open(path)
		if err != nil {
			note(name)
			return nil
		}
		hdr := &tar.Header{
			Name: name, Mode: int64(info.Mode().Perm()), Size: info.Size(),
			Typeflag: tar.TypeReg, ModTime: info.ModTime(), Format: tar.FormatPAX,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			f.Close()
			return err
		}
		pr := &progressReader{ctx: ctx, r: f, done: done, total: total,
			file: name, phase: "encrypt", emit: emit}
		n, err := io.Copy(tw, pr)
		f.Close()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("could not read %s: %w", name, err)
		}
		if n != info.Size() {
			return fmt.Errorf("%s changed while reading, close the app using it and retry", name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return tw.Close()
}

// untar restores a folder. Entry names are validated before anything is created,
// so a crafted archive cannot write outside the destination.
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
