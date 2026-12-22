// Command zelock-cli is the console front end. Same engine as the GUI.
// The password is read from the terminal or from stdin, never from argv.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	zc "zelock/internal/crypto"
	"zelock/internal/vault"
)

const usage = `Zelock 1.2.0 - offline file and folder encryption

  zelock-cli <command> [flags] <paths...>

Commands
  lock      encrypt files or folders, then remove the originals
  unlock    restore containers
  check     verify containers without writing anything
  salvage   recover the readable part of a damaged container

Flags (put flags before the paths)
  --out DIR        output folder, default is next to the source
  --keyfile FILE   require this file as well as the password
  --compress       compress the data before encrypting
  --shred          overwrite originals before deleting them
  --combine        pack all paths into one container
  --name NAME      bundle name, default "Bundle"
  --yes            do not ask for confirmation

The password is prompted on the terminal. With a pipe, send it on stdin:
  echo my-password | zelock-cli unlock --yes box.zelock

Exit codes: 0 ok, 1 something failed, 2 bad usage.
`

func main() { os.Exit(run()) }

func run() int {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	verb := strings.ToLower(os.Args[1])
	switch verb {
	case "lock", "unlock", "check", "salvage":
	case "-h", "--help", "help":
		fmt.Print(usage)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", verb, usage)
		return 2
	}

	fs := flag.NewFlagSet(verb, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "", "output folder")
	keyfile := fs.String("keyfile", "", "key file")
	compress := fs.Bool("compress", false, "compress")
	shred := fs.Bool("shred", false, "shred originals")
	combine := fs.Bool("combine", false, "one container")
	name := fs.String("name", "Bundle", "bundle name")
	yes := fs.Bool("yes", false, "no confirmation")
	if err := fs.Parse(os.Args[2:]); err != nil {
		return 2
	}
	paths := fs.Args()
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "no paths given")
		return 2
	}
	if verb != "lock" && *combine {
		fmt.Fprintln(os.Stderr, "--combine only applies to lock")
		return 2
	}

	tty := term.IsTerminal(int(os.Stdin.Fd()))
	if verb == "lock" && !*yes {
		if !tty {
			fmt.Fprintln(os.Stderr, "lock removes the originals; pass --yes when running without a terminal")
			return 2
		}
		fmt.Fprintf(os.Stderr, "This will remove %d original item(s) after verification. Continue? [y/N] ", len(paths))
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if s := strings.ToLower(strings.TrimSpace(line)); s != "y" && s != "yes" {
			fmt.Fprintln(os.Stderr, "aborted")
			return 1
		}
	}

	password, err := readPassword("Password: ", tty)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if verb == "lock" {
		if len(password) < 8 {
			fmt.Fprintln(os.Stderr, "password must be at least 8 characters")
			return 2
		}
		again, err := readPassword("Confirm:  ", tty)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		if password != again {
			fmt.Fprintln(os.Stderr, "passwords do not match")
			return 2
		}
	}

	var kf []byte
	if *keyfile != "" {
		if kf, err = zc.KeyfileDigest(*keyfile); err != nil {
			fmt.Fprintf(os.Stderr, "key file: %v\n", err)
			return 2
		}
		defer zc.Wipe(kf)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	emit := newPrinter()
	failed := 0

	if verb == "lock" {
		lo := vault.LockOptions{
			Shred: *shred, OutDir: *out, Compress: *compress, Name: *name, KeyfileHash: kf,
		}
		if *combine && len(paths) > 1 {
			r, err := vault.LockBundle(ctx, paths, password, lo, emit)
			failed += report(err, r.Container, r.Skipped)
		} else {
			for i, p := range paths {
				if ctx.Err() != nil {
					break
				}
				emit(vault.Progress{Phase: "scan", File: filepath.Base(p), Index: i + 1, Total: len(paths)})
				r, err := vault.Lock(ctx, p, password, lo, emit)
				failed += report(err, r.Container, r.Skipped)
			}
		}
	} else {
		uo := vault.UnlockOptions{OutDir: *out, KeyfileHash: kf}
		for i, p := range paths {
			if ctx.Err() != nil {
				break
			}
			var outPath string
			switch verb {
			case "unlock":
				outPath, err = vault.Unlock(ctx, p, password, uo, emit)
			case "check":
				err = vault.Check(ctx, p, password, kf, emit)
				outPath = p
			case "salvage":
				var r vault.SalvageResult
				r, err = vault.Salvage(ctx, p, password, uo, emit)
				outPath = r.Output
				if err == nil && !r.Complete {
					fmt.Fprintf(os.Stderr, "\nrecovered %d bytes, stopped at: %s\n", r.Recovered, r.Reason)
				}
			}
			failed += report(err, outPath, nil)
		}
	}

	fmt.Fprintln(os.Stderr)
	if ctx.Err() != nil {
		fmt.Fprintln(os.Stderr, "cancelled")
		return 1
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "%d item(s) failed\n", failed)
		return 1
	}
	return 0
}

func report(err error, out string, skipped []string) int {
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nerror: %v\n", err)
		return 1
	}
	for _, s := range skipped {
		fmt.Fprintf(os.Stderr, "\nskipped %s (originals kept)\n", s)
	}
	if out != "" {
		fmt.Println(out)
	}
	return 0
}

func readPassword(prompt string, tty bool) (string, error) {
	if tty {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", errors.New("no password on stdin")
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// newPrinter writes a single updating line on a terminal, and phase changes only
// when the output is redirected.
func newPrinter() func(vault.Progress) {
	tty := term.IsTerminal(int(os.Stderr.Fd()))
	last := ""
	return func(p vault.Progress) {
		if p.Phase == "warn" || p.Phase == "skip" {
			fmt.Fprintf(os.Stderr, "\n%s: %s\n", p.Phase, p.File)
			last = ""
			return
		}
		file := p.File
		if len(file) > 38 {
			file = "..." + file[len(file)-35:]
		}
		line := fmt.Sprintf("%-9s %5.1f%%  %s", p.Phase, p.Percent, file)
		if tty {
			fmt.Fprintf(os.Stderr, "\r%-70s", line)
		} else if p.Phase != last {
			fmt.Fprintln(os.Stderr, line)
		}
		last = p.Phase
	}
}
