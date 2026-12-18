package main

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"zelock/internal/strength"
	"zelock/internal/vault"
)

const Version = "1.0.0"

type App struct {
	ctx    context.Context
	mu     sync.Mutex
	cancel context.CancelFunc
	busy   bool
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context)  { a.ctx = ctx }
func (a *App) shutdown(ctx context.Context) { a.Cancel() }

// Options carries the per-job settings from the UI.
type Options struct {
	Shred bool `json:"shred"`
}

// Failed is one item that could not be processed.
type Failed struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// JobResult is returned after a lock or unlock run.
type JobResult struct {
	OK     []string `json:"ok"`
	Failed []Failed `json:"failed"`
}

func (a *App) begin() (context.Context, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.busy {
		return nil, errors.New("another job is already running")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel, a.busy = cancel, true
	return ctx, nil
}

func (a *App) end() {
	a.mu.Lock()
	if a.cancel != nil {
		a.cancel()
	}
	a.cancel, a.busy = nil, false
	a.mu.Unlock()
}

// Cancel stops the running job. Containers are only renamed into place after
// they verify, so cancelling never leaves a half-written .zelock behind.
func (a *App) Cancel() {
	a.mu.Lock()
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()
}

// Inspect returns size and type info for the dropped paths.
func (a *App) Inspect(paths []string) ([]vault.Item, error) {
	out := make([]vault.Item, 0, len(paths))
	for _, p := range paths {
		it, err := vault.Inspect(p)
		if err != nil {
			continue
		}
		out = append(out, it)
	}
	return out, nil
}

// CheckPassword returns a rough strength estimate. It never leaves the process.
func (a *App) CheckPassword(pw string) strength.Result { return strength.Check(pw) }

// Lock encrypts each path into its own .zelock container next to the source.
func (a *App) Lock(paths []string, password, confirm string, opts Options) (JobResult, error) {
	res := JobResult{}
	if len(paths) == 0 {
		return res, errors.New("nothing selected")
	}
	if len(password) < 8 {
		return res, errors.New("password must be at least 8 characters")
	}
	if password != confirm {
		return res, errors.New("passwords do not match")
	}

	ctx, err := a.begin()
	if err != nil {
		return res, err
	}
	defer a.end()

	for i, p := range paths {
		if ctx.Err() != nil {
			break
		}
		emit := func(pr vault.Progress) {
			pr.Index, pr.Total = i+1, len(paths)
			runtime.EventsEmit(a.ctx, "job:progress", pr)
		}
		out, err := vault.Lock(ctx, p, password, opts.Shred, emit)
		if err != nil {
			res.Failed = append(res.Failed, Failed{Path: filepath.Base(p), Error: err.Error()})
			continue
		}
		res.OK = append(res.OK, out)
	}
	return res, ctx.Err()
}

// Unlock restores each container next to itself.
func (a *App) Unlock(paths []string, password string) (JobResult, error) {
	res := JobResult{}
	if len(paths) == 0 {
		return res, errors.New("nothing selected")
	}
	if password == "" {
		return res, errors.New("password required")
	}

	ctx, err := a.begin()
	if err != nil {
		return res, err
	}
	defer a.end()

	for i, p := range paths {
		if ctx.Err() != nil {
			break
		}
		emit := func(pr vault.Progress) {
			pr.Index, pr.Total = i+1, len(paths)
			runtime.EventsEmit(a.ctx, "job:progress", pr)
		}
		out, err := vault.Unlock(ctx, p, password, emit)
		if err != nil {
			res.Failed = append(res.Failed, Failed{Path: filepath.Base(p), Error: err.Error()})
			continue
		}
		res.OK = append(res.OK, out)
	}
	return res, ctx.Err()
}

// PickFiles opens the native file picker.
func (a *App) PickFiles(mode string) ([]string, error) {
	opts := runtime.OpenDialogOptions{Title: "Select files"}
	if mode == "unlock" {
		opts.Filters = []runtime.FileFilter{
			{DisplayName: "Zelock container (*.zelock)", Pattern: "*.zelock"},
		}
	}
	return runtime.OpenMultipleFilesDialog(a.ctx, opts)
}

// PickFolder opens the native folder picker.
func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select folder"})
}
