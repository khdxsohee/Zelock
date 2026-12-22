package vault

import (
	"context"
	"io"
	"io/fs"
	"os"
	"time"
)

// Item describes a path shown in the UI list.
type Item struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	IsDir bool   `json:"isDir"`
	Files int    `json:"files"`
}

// Progress is emitted to the frontend while a job runs.
type Progress struct {
	Phase   string  `json:"phase"`
	File    string  `json:"file"`
	Percent float64 `json:"percent"`
	Index   int     `json:"index"`
	Total   int     `json:"total"`
}

func Inspect(path string) (Item, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return Item{}, err
	}
	it := Item{Path: path, Name: info.Name(), IsDir: info.IsDir(), Size: info.Size(), Files: 1}
	if info.IsDir() {
		it.Size, it.Files = 0, 0
		_ = fs.WalkDir(os.DirFS(path), ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			if fi, err := d.Info(); err == nil {
				it.Size += fi.Size()
				it.Files++
			}
			return nil
		})
	}
	return it, nil
}

func measure(path string) (int64, error) {
	it, err := Inspect(path)
	return it.Size, err
}

func pct(done, total int64) float64 {
	if total <= 0 {
		return 100
	}
	p := float64(done) / float64(total) * 100
	if p > 99.9 {
		p = 99.9
	}
	if p < 0 {
		p = 0
	}
	return p
}

// progressReader counts bytes and reports at most ~12 updates per second.
type progressReader struct {
	ctx   context.Context
	r     io.Reader
	done  *int64
	total int64
	file  string
	phase string
	emit  func(Progress)
	last  time.Time
}

func (p *progressReader) Read(b []byte) (int, error) {
	if err := p.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := p.r.Read(b)
	if n > 0 && p.done != nil {
		*p.done += int64(n)
		if p.emit != nil && time.Since(p.last) > 80*time.Millisecond {
			p.last = time.Now()
			p.emit(Progress{Phase: p.phase, File: p.file, Percent: pct(*p.done, p.total)})
		}
	}
	return n, err
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(b []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(b)
}
