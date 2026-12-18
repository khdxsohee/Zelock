package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"zelock/internal/vault"
)

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) fileDrop(x, y int, paths []string) {
	if len(paths) > 0 {
		runtime.EventsEmit(a.ctx, "zelock:drop", paths)
	}
}

func (a *App) SelectFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select file",
	})
}

func (a *App) SelectFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select folder",
	})
}

func (a *App) SelectZelock() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select .zelock",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Zelock files (*.zelock)",
				Pattern:     "*.zelock",
			},
		},
	})
}

func (a *App) Lock(path, password string) error {
	if path == "" {
		return errors.New("missing file or folder")
	}
	if password == "" {
		return errors.New("missing password")
	}

	clean := strings.TrimRight(path, "\\/")
	out := clean + ".zelock"

	if _, err := os.Stat(out); err == nil {
		return errors.New("target .zelock already exists")
	}

	return vault.Lock(clean, password, out)
}

func (a *App) Unlock(path, password string) error {
	if path == "" {
		return errors.New("missing .zelock file")
	}
	if password == "" {
		return errors.New("missing password")
	}

	dest := strings.TrimSuffix(path, ".zelock")
	if dest == path {
		dest = path + "-unlocked"
	}

	if _, err := os.Stat(dest); err == nil {
		return errors.New("destination already exists")
	}

	if err := os.MkdirAll(dest, 0700); err != nil {
		return err
	}

	if err := vault.Unlock(path, password, dest); err != nil {
		os.RemoveAll(dest)
		return err
	}

	return nil
}

func (a *App) Shred(path string) error {
	if path == "" {
		return errors.New("missing path")
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	return vault.ShredPath(abs)
}
