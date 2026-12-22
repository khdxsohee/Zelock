# Zelock 1.2.0

The biggest build so far. Four modes, optional compression, optional key files,
bundles, a repair path for damaged containers, Explorer integration and a command line.

## Download

| File | What it is |
|---|---|
| `Zelock.exe` | The app. Portable, no installer. |
| `zelock-cli.exe` | Optional console version, same engine. For scripts and SSH sessions. |

Windows 10 (1809+) or Windows 11, 64-bit. WebView2 runtime required for the GUI,
already present on Windows 11. No admin rights needed.

## Compatibility

Plain containers are still written as format version 1, so they open in 1.0.0 and 1.1.0.
Containers using compression, a key file or a bundle are written as version 2. Older
builds refuse those with "unsupported container version" rather than misreading them.
Everything from 1.0.0 and 1.1.0 opens here.

## New: four modes

- **Lock** — encrypt files or folders, verify, then remove the originals.
- **Unlock** — restore containers.
- **Check** — decrypt and verify without writing anything to disk.
- **Salvage** — recover everything that still authenticates from a damaged container.

## New: optional compression

A Compress checkbox runs the data through gzip before encryption. Useful for documents,
text and logs. Pointless for photos and videos, and slower, so it is off by default.

## New: optional key file

Pick any file and Zelock requires it alongside the password. The file's SHA-256 digest is
appended to the password before Argon2id, so both are needed. This is a second factor,
not a password replacement. If the key file changes by a single byte, the data is gone.
Use something stable, and keep a copy.

## New: bundles

Select several items, tick "Combine into one container", give it a name, and everything
goes into a single `.zelock`. It restores as one folder with that name. Zelock rejects
duplicate item names and selections nested inside each other before it starts.

## New: Salvage

If a container is truncated or partly damaged, Salvage writes out everything up to the
first chunk that fails its authentication check. Every chunk before that point was
verified, so the recovered data is trustworthy. Output is named `name.partial` or
`name (partial)` so it can never be mistaken for a complete restore. If the container
turns out to be intact, the result is renamed normally. The container itself is never
modified or deleted. A wrong password produces no output at all.

## New: Explorer right-click menu

One click in the app adds per-user entries under HKEY_CURRENT_USER. No admin rights, no
machine-wide changes, and one click removes them again.

- Any file or folder: **Lock with Zelock**
- Any `.zelock`: **Unlock with Zelock**, **Check with Zelock**, **Salvage with Zelock**

Move `Zelock.exe` to its permanent folder before adding the menu, because the entries
store the exe path. Installing from a dev build is blocked on purpose.

## New: single instance

Selecting fifteen files in Explorer and using the menu opens one window with fifteen
items, not fifteen windows. Command line arguments (`--lock`, `--unlock`, `--check`,
`--salvage`) are forwarded to the running window.

## New: per-item queue

Each row shows its own status: queued, working, done or failed. Failed rows keep their
error, and a "Retry failed" button re-runs only those. Passwords are cleared after every
job; the list stays until you clear it.

## New: command line

```
zelock-cli lock --compress --out D:\Vault --yes D:\Docs
zelock-cli unlock box.zelock
zelock-cli check --keyfile key.bin box.zelock
zelock-cli salvage damaged.zelock
```

The password is prompted on the terminal with no echo, or read from stdin when piped.
It is never accepted as a command line argument, because argv is visible to other
processes and lands in shell history. Locking without a terminal requires `--yes`.
Flags come before paths. Exit codes: 0 ok, 1 something failed, 2 bad usage. Ctrl+C
cancels safely.

## Tests

41 automated tests. On top of the existing crypto and vault coverage, this build adds
compression round-trips, key file enforcement, bundle rules, salvage of truncated
containers, version compatibility, and command line parsing.

```
go test ./...
```

## Still true

- **No password recovery.** Lost password, or lost key file, means lost files.
- Shredding cannot guarantee erasure on SSD/NVMe, journaling filesystems, shadow copies
  or cloud-synced folders. Use BitLocker for that.
- One container per item unless you use a bundle. No appending to an existing container.
- Changing a password still means unlock and lock again.
- Container name, size and timestamps stay visible. With compression on, the size also
  reveals how compressible the contents were.
- Symlinks and special files are skipped.
- Restored single files get a new modified timestamp.
- Paths over 260 characters may fail without long path support.
- The binaries are unsigned, so SmartScreen may warn on first run.

## Build both binaries

```
git clone https://github.com/khdxsohee/Zelock.git
cd Zelock
go mod tidy
go test ./...
wails build -clean -platform windows/amd64
go build -trimpath -ldflags "-s -w" -o build/bin/zelock-cli.exe ./cmd/zelock-cli
```

Go 1.23+ and the Wails v2 CLI. No Node needed.

## Checksums

```
SHA256 (Zelock.exe)     = <paste>
SHA256 (zelock-cli.exe) = <paste>
```

```powershell
Get-FileHash .\Zelock.exe, .\zelock-cli.exe -Algorithm SHA256
```

## Feedback

https://github.com/khdxsohee/Zelock/issues

