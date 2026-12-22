package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	zc "zelock/internal/crypto"
	"zelock/internal/shell"
	"zelock/internal/strength"
	"zelock/internal/vault"
)

const Version = "1.2.0"

// OpenRequest is a mode plus paths coming from the command line or Explorer.
type OpenRequest struct {
	Mode  string   `json:"mode"`
	Paths []string `json:"paths"`
}

// ItemState drives the per-row queue status. Index -1 means every row.
type ItemState struct {
	Index   int    `json:"index"`
	Total   int    `json:"total"`
	State   string `json:"state"`
	Message string `json:"message"`
}

type App struct {
	ctx     context.Context
	mu      sync.Mutex
	cancel  context.CancelFunc
	busy    bool
	pending OpenRequest
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.pending = parseArgs(os.Args[1:])
}

func (a *App) shutdown(ctx context.Context) { a.Cancel() }

func (a *App) secondInstance(data options.SecondInstanceData) {
	req := parseArgs(data.Args)
	a.mu.Lock()
	if req.Mode != "" {
		a.pending.Mode = req.Mode
	}
	a.pending.Paths = append(a.pending.Paths, req.Paths...)
	a.mu.Unlock()

	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
	runtime.EventsEmit(a.ctx, "app:open")
}

// Pending hands over queued paths and clears the queue. The frontend calls it
// once on ready and again whenever app:open fires.
func (a *App) Pending() OpenRequest {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := a.pending
	a.pending = OpenRequest{}
	return r
}

// parseArgs understands --lock / --unlock / --check / --salvage plus bare paths.
func parseArgs(args []string) OpenRequest {
	var req OpenRequest
	if len(args) > 0 {
		if exe, err := os.Executable(); err == nil && strings.EqualFold(args[0], exe) {
			args = args[1:]
		}
	}
	for _, arg := range args {
		switch strings.ToLower(strings.TrimSpace(arg)) {
		case "--lock", "-l":
			req.Mode = "lock"
		case "--unlock", "-u":
			req.Mode = "unlock"
		case "--check", "-c":
			req.Mode = "check"
		case "--salvage", "-s":
			req.Mode = "salvage"
		default:
			if strings.HasPrefix(arg, "-") {
				continue
			}
			if p, err := filepath.Abs(arg); err == nil {
				req.Paths = append(req.Paths, p)
			}
		}
	}
	return req
}

type Options struct {
	Shred    bool   `json:"shred"`
	OutDir   string `json:"outDir"`
	Combine  bool   `json:"combine"`
	Name     string `json:"name"`
	Compress bool   `json:"compress"`
	Keyfile  string `json:"keyfile"`
}

type Failed struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

type JobResult struct {
	OK      []string `json:"ok"`
	Failed  []Failed `json:"failed"`
	Skipped []string `json:"skipped"`
	Notes   []string `json:"notes"`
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

func (a *App) Cancel() {
	a.mu.Lock()
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()
}

func (a *App) emitter(index, total int) func(vault.Progress) {
	return func(pr vault.Progress) {
		pr.Index, pr.Total = index+1, total
		runtime.EventsEmit(a.ctx, "job:progress", pr)
	}
}

func (a *App) item(index, total int, state, msg string) {
	runtime.EventsEmit(a.ctx, "job:item", ItemState{Index: index, Total: total, State: state, Message: msg})
}

func keyHash(path string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	d, err := zc.KeyfileDigest(path)
	if err != nil {
		return nil, fmt.Errorf("key file: %w", err)
	}
	return d, nil
}

func (a *App) Inspect(paths []string) ([]vault.Item, error) {
	out := make([]vault.Item, 0, len(paths))
	for _, p := range paths {
		if it, err := vault.Inspect(p); err == nil {
			out = append(out, it)
		}
	}
	return out, nil
}

func (a *App) CheckPassword(pw string) strength.Result { return strength.Check(pw) }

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
	kf, err := keyHash(opts.Keyfile)
	if err != nil {
		return res, err
	}
	defer zc.Wipe(kf)

	ctx, err := a.begin()
	if err != nil {
		return res, err
	}
	defer a.end()

	lo := vault.LockOptions{
		Shred: opts.Shred, OutDir: opts.OutDir, Compress: opts.Compress,
		Name: opts.Name, KeyfileHash: kf,
	}

	if opts.Combine && len(paths) > 1 {
		a.item(-1, 1, "working", "")
		r, err := vault.LockBundle(ctx, paths, password, lo, a.emitter(0, 1))
		if err != nil {
			a.item(-1, 1, "failed", err.Error())
			res.Failed = append(res.Failed, Failed{Path: "bundle", Error: err.Error()})
		} else {
			a.item(-1, 1, "done", r.Container)
			res.OK = append(res.OK, r.Container)
			res.Skipped = append(res.Skipped, r.Skipped...)
		}
		return res, ctx.Err()
	}

	for i, p := range paths {
		if ctx.Err() != nil {
			break
		}
		a.item(i, len(paths), "working", "")
		r, err := vault.Lock(ctx, p, password, lo, a.emitter(i, len(paths)))
		if err != nil {
			a.item(i, len(paths), "failed", err.Error())
			res.Failed = append(res.Failed, Failed{Path: filepath.Base(p), Error: err.Error()})
			continue
		}
		a.item(i, len(paths), "done", r.Container)
		res.OK = append(res.OK, r.Container)
		res.Skipped = append(res.Skipped, r.Skipped...)
	}
	return res, ctx.Err()
}

func (a *App) Unlock(paths []string, password string, opts Options) (JobResult, error) {
	res := JobResult{}
	if len(paths) == 0 {
		return res, errors.New("nothing selected")
	}
	if password == "" {
		return res, errors.New("password required")
	}
	kf, err := keyHash(opts.Keyfile)
	if err != nil {
		return res, err
	}
	defer zc.Wipe(kf)

	ctx, err := a.begin()
	if err != nil {
		return res, err
	}
	defer a.end()

	uo := vault.UnlockOptions{OutDir: opts.OutDir, KeyfileHash: kf}
	for i, p := range paths {
		if ctx.Err() != nil {
			break
		}
		a.item(i, len(paths), "working", "")
		out, err := vault.Unlock(ctx, p, password, uo, a.emitter(i, len(paths)))
		if err != nil {
			a.item(i, len(paths), "failed", err.Error())
			res.Failed = append(res.Failed, Failed{Path: filepath.Base(p), Error: err.Error()})
			continue
		}
		a.item(i, len(paths), "done", out)
		res.OK = append(res.OK, out)
	}
	return res, ctx.Err()
}

func (a *App) Check(paths []string, password string, opts Options) (JobResult, error) {
	res := JobResult{}
	if len(paths) == 0 {
		return res, errors.New("nothing selected")
	}
	if password == "" {
		return res, errors.New("password required")
	}
	kf, err := keyHash(opts.Keyfile)
	if err != nil {
		return res, err
	}
	defer zc.Wipe(kf)

	ctx, err := a.begin()
	if err != nil {
		return res, err
	}
	defer a.end()

	for i, p := range paths {
		if ctx.Err() != nil {
			break
		}
		a.item(i, len(paths), "working", "")
		if err := vault.Check(ctx, p, password, kf, a.emitter(i, len(paths))); err != nil {
			a.item(i, len(paths), "failed", err.Error())
			res.Failed = append(res.Failed, Failed{Path: filepath.Base(p), Error: err.Error()})
			continue
		}
		a.item(i, len(paths), "done", "")
		res.OK = append(res.OK, p)
	}
	return res, ctx.Err()
}

func (a *App) Salvage(paths []string, password string, opts Options) (JobResult, error) {
	res := JobResult{}
	if len(paths) == 0 {
		return res, errors.New("nothing selected")
	}
	if password == "" {
		return res, errors.New("password required")
	}
	kf, err := keyHash(opts.Keyfile)
	if err != nil {
		return res, err
	}
	defer zc.Wipe(kf)

	ctx, err := a.begin()
	if err != nil {
		return res, err
	}
	defer a.end()

	uo := vault.UnlockOptions{OutDir: opts.OutDir, KeyfileHash: kf}
	for i, p := range paths {
		if ctx.Err() != nil {
			break
		}
		a.item(i, len(paths), "working", "")
		r, err := vault.Salvage(ctx, p, password, uo, a.emitter(i, len(paths)))
		if err != nil {
			a.item(i, len(paths), "failed", err.Error())
			res.Failed = append(res.Failed, Failed{Path: filepath.Base(p), Error: err.Error()})
			continue
		}
		a.item(i, len(paths), "done", r.Output)
		res.OK = append(res.OK, r.Output)
		if r.Complete {
			res.Notes = append(res.Notes, filepath.Base(p)+": container was intact, restored in full")
		} else {
			res.Notes = append(res.Notes, fmt.Sprintf("%s: recovered %s, stopped at: %s",
				filepath.Base(p), humanSize(r.Recovered), r.Reason))
		}
	}
	return res, ctx.Err()
}

func humanSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	v := float64(n)
	units := []string{"KB", "MB", "GB", "TB"}
	i := -1
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	if v < 10 {
		return fmt.Sprintf("%.1f %s", v, units[i])
	}
	return fmt.Sprintf("%.0f %s", v, units[i])
}

func (a *App) Reveal(path string) error {
	if path == "" {
		return errors.New("nothing to show")
	}
	if _, err := os.Stat(path); err != nil {
		return errors.New("that path no longer exists")
	}
	return exec.Command("explorer.exe", "/select,", path).Start()
}

func (a *App) MenuInstalled() bool { return shell.Installed() }
func (a *App) InstallMenu() error  { return shell.Install() }
func (a *App) RemoveMenu() error   { return shell.Remove() }

func (a *App) PickFiles(mode string) ([]string, error) {
	opts := runtime.OpenDialogOptions{Title: "Select files"}
	if mode != "lock" {
		opts.Filters = []runtime.FileFilter{
			{DisplayName: "Zelock container (*.zelock)", Pattern: "*.zelock"},
		}
	}
	return runtime.OpenMultipleFilesDialog(a.ctx, opts)
}

func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select folder"})
}

func (a *App) PickKeyfile() (string, error) {
	files, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a key file"})
	if err != nil || len(files) == 0 {
		return "", err
	}
	return files[0], nil
}
