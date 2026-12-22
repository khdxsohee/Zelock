package vault

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// uniquePath avoids overwriting an existing file or folder.
func uniquePath(p string, isDir bool) string {
	if _, err := os.Lstat(p); os.IsNotExist(err) {
		return p
	}
	dir, base := filepath.Split(p)
	ext := ""
	stem := base
	if !isDir {
		ext = filepath.Ext(base)
		stem = strings.TrimSuffix(base, ext)
	}
	for i := 2; i < 1000; i++ {
		c := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		if _, err := os.Lstat(c); os.IsNotExist(err) {
			return c
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d%s", stem, time.Now().Unix(), ext))
}

var reserved = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

func isReserved(name string) bool {
	stem := strings.ToUpper(name)
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	return reserved[stem]
}

func safeBaseName(name string) bool {
	if name == "" || len(name) > 255 {
		return false
	}
	if strings.ContainsAny(name, `/\:*?"<>|`) {
		return false
	}
	if name == "." || name == ".." || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return false
	}
	return !isReserved(name)
}

// safeJoin resolves an archive entry and refuses anything that escapes root.
func safeJoin(root, name string) (string, error) {
	if name == "" || strings.Contains(name, ":") || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) {
		return "", errors.New("unsafe path in archive")
	}
	clean := filepath.Clean(filepath.FromSlash(name))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", errors.New("unsafe path in archive")
	}
	for _, part := range strings.Split(clean, string(os.PathSeparator)) {
		if part == ".." || strings.ContainsAny(part, `\:*?"<>|`) || isReserved(part) {
			return "", errors.New("unsafe path in archive")
		}
	}
	target := filepath.Join(root, clean)
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("unsafe path in archive")
	}
	return target, nil
}

// guard blocks the obvious foot-guns.
func guard(src string) error {
	clean := filepath.Clean(src)
	rest := strings.TrimPrefix(clean, filepath.VolumeName(clean))
	if rest == "" || rest == string(os.PathSeparator) || rest == "/" {
		return errors.New("drive roots cannot be locked")
	}
	if win := os.Getenv("SystemRoot"); win != "" {
		low, w := strings.ToLower(clean), strings.ToLower(filepath.Clean(win))
		if low == w || strings.HasPrefix(low, w+`\`) {
			return errors.New("system folders cannot be locked")
		}
	}
	return nil
}

// resolveOut picks and validates the output directory.
func resolveOut(src, outDir string) (string, error) {
	if outDir == "" {
		return filepath.Dir(src), nil
	}
	dir, err := filepath.Abs(outDir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", errors.New("output folder does not exist")
	}
	if !info.IsDir() {
		return "", errors.New("output path is not a folder")
	}
	return dir, nil
}

// isInside reports whether child is parent itself or lives under it.
func isInside(parent, child string) bool {
	p := strings.ToLower(filepath.Clean(parent))
	c := strings.ToLower(filepath.Clean(child))
	rel, err := filepath.Rel(p, c)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}
