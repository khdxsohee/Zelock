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

// tarTree streams one folder. prefix is empty for a plain folder container, or
// the item's base name when it goes into a bundle.
//
// A file is opened before its TAR header is written, so an unreadable file can be
// skipped cleanly. Once bytes are on the wire a read failure aborts the job,
// because a half-written entry would desync the whole stream.
func tarTree(ctx context.Context, tw *tar.Writer, root, prefix string, total int64,
	done *int64, emit func(Progress), skipped *[]string) error {

	note := func(name string) {
		*skipped = append(*skipped, name)
		if emit != nil {
			emit(Progress{Phase: "skip", File: name})
		}
	}

	return filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if prefix != "" {
			if rel == "." {
				name = prefix + "/"
			} else {
				name = prefix + "/" + name
			}
		} else if rel == "." {
			return nil
		}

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
				Name: name, Mode: 0755, Typeflag: tar.TypeDir,
				ModTime: info.ModTime(), Format: tar.FormatPAX,
			})
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		n, err := tarFile(ctx, tw, path, name, info, total, done, emit)
		if err != nil {
			return err
		}
		if n < 0 {
			note(name)
		}
		return nil
	})
}

// tarFile writes one regular file. Returns -1 when the file could not be opened,
// which the caller treats as a clean skip.
func tarFile(ctx context.Context, tw *tar.Writer, path, name string, info fs.FileInfo,
	total int64, done *int64, emit func(Progress)) (int64, error) {

	f, err := os.Open(path)
	if err != nil {
		return -1, nil
	}
	defer f.Close()

	hdr := &tar.Header{
		Name: name, Mode: int64(info.Mode().Perm()), Size: info.Size(),
		Typeflag: tar.TypeReg, ModTime: info.ModTime(), Format: tar.FormatPAX,
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return 0, err
	}
	pr := &progressReader{ctx: ctx, r: f, done: done, total: total,
		file: name, phase: "encrypt", emit: emit}
	n, err := io.Copy(tw, pr)
	if err != nil {
		if ctx.Err() != nil {
			return n, ctx.Err()
		}
		return n, fmt.Errorf("could not read %s: %w", name, err)
	}
	if n != info.Size() {
		return n, fmt.Errorf("%s changed while reading, close the app using it and retry", name)
	}
	return n, nil
}

// extract restores a TAR stream. Entry names are validated before anything is
// created. On error the caller decides whether to keep what landed.
func extract(ctx context.Context, root string, r io.Reader) (int64, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return 0, err
	}
	tr := tar.NewReader(r)
	var written int64
	for {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		hdr, err := tr.Next()
		if err == io.EOF {
			return written, nil
		}
		if err != nil {
			return written, err
		}
		target, err := safeJoin(root, hdr.Name)
		if err != nil {
			return written, err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0700); err != nil {
				return written, err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				return written, err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return written, err
			}
			n, err := io.Copy(out, ctxReader{ctx: ctx, r: tr})
			out.Close()
			written += n
			if err != nil {
				os.Remove(target) // do not keep a half-written entry
				return written, err
			}
			if !hdr.ModTime.IsZero() {
				os.Chtimes(target, hdr.ModTime, hdr.ModTime)
			}
		default:
			// links, devices and other special entries are not restored
		}
	}
}

func untar(ctx context.Context, root string, r io.Reader) error {
	_, err := extract(ctx, root, r)
	return err
}
