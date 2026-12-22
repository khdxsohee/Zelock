# Zelock

Lock files and folders with a password. Offline, portable, and small.

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078d4)
![Release](https://img.shields.io/github/v/release/khdxsohee/Zelock)
![License](https://img.shields.io/github/license/khdxsohee/Zelock)

Zelock turns a file or a folder into a single encrypted `.zelock` container. You need the
password to get it back. Nothing is uploaded, nothing is stored online, and there is no
recovery option if you forget the password.

<img width="445" height="671" alt="image" src="https://github.com/user-attachments/assets/33bb8411-1400-48d7-b459-f146d0a12f14" />


## Contents

- [Why this exists](#why-this-exists)
- [Features](#features)
- [Download and install](#download-and-install)
- [How to use](#how-to-use)
- [Explorer right-click menu](#explorer-right-click-menu)
- [Command line](#command-line)
- [Choosing a password](#choosing-a-password)
- [Key files](#key-files)
- [How it works](#how-it-works)
- [The .zelock format](#the-zelock-format)
- [Salvage](#salvage)
- [What it protects against](#what-it-protects-against)
- [About the shredder](#about-the-shredder)
- [Speed and memory](#speed-and-memory)
- [Error messages](#error-messages)
- [Build from source](#build-from-source)
- [Project layout](#project-layout)
- [FAQ](#faq)
- [Known limits](#known-limits)
- [Roadmap](#roadmap)
- [License](#license)

## Why this exists

Most "folder lock" tools on Windows do not encrypt anything. They set a hidden attribute,
move the folder into a weird shell namespace, or put a password prompt in front of it.
Open Command Prompt, or boot a Linux USB, or pull the drive out and plug it into another
PC, and the files are just sitting there.

Zelock actually encrypts the bytes. Take the drive to another machine, boot from a USB
stick, or open the container in a hex editor: without the password you get noise.

The trade-off is honest and simple. There is no password reset. Nobody can help you get
the data back, including me.

## Features

- **Files and folders.** Lock one PDF, one video, or a folder with thousands of files and
  nested subfolders.
- **Four modes.** Lock, Unlock, Check (verify without writing), Salvage (recover from a
  damaged container).
- **Drag and drop**, or browse buttons, or the Explorer right-click menu.
- **Real encryption.** Argon2id for the key, AES-256-GCM for the data.
- **Streaming.** Data is processed in 1 MiB chunks. A 40 GB folder does not need 40 GB of RAM.
- **Tamper detection.** Change one byte and unlocking fails instead of giving you broken files.
- **Verify before delete.** After writing, Zelock decrypts the whole container again and
  checks every tag. Only then does it touch your originals.
- **Optional compression.** gzip before encryption. Good for documents, useless for video.
- **Optional key file.** Require a file alongside the password as a second factor.
- **Bundles.** Pack several items into one container.
- **Choose the output folder**, or keep the default of writing next to the source.
- **Skips what it cannot read.** And if anything is skipped, the originals are kept,
  because those files are not in the container.
- **Free space check.** Refuses to start a job that will not fit.
- **Per-item queue.** Each row has its own status, and failed items can be retried alone.
- **Optional shredder.** Overwrite the original bytes, rename, then delete.
- **Explorer menu.** Per-user, one click to add, one click to remove, no admin rights.
- **Command line.** A separate console binary with the same engine.
- **Offline.** No account, no server, no telemetry, no update check, no networking code.
- **Tested.** 41 automated tests across the crypto, the archive handling, the
  delete-after-verify ordering and argument parsing.

## Download and install

From the [latest release](https://github.com/khdxsohee/Zelock/releases/latest):

| File | What it is |
|---|---|
| `Zelock.exe` | The app. Put it in a folder you like and run it. |
| `zelock-cli.exe` | Optional. Console version for scripts and remote sessions. |

That is the whole installation. Nothing is written to the registry unless you click
"Add to Explorer menu".

**Requirements**

| | |
|---|---|
| OS | Windows 10 (1809+) or Windows 11, 64-bit |
| Runtime | Microsoft WebView2 for the GUI. Not needed for the CLI. |
| Disk | ~10 MB for the app, plus space for your containers |
| Rights | Standard user is enough |

WebView2 ships with Windows 11 and arrives on Windows 10 through Windows Update. If the
window never opens, install it from
[Microsoft's site](https://developer.microsoft.com/microsoft-edge/webview2/).

The binaries are not code-signed, so SmartScreen may warn the first time. Click
"More info" then "Run anyway", or build from source.

## How to use

### Lock

1. Stay on the **Lock** tab.
2. Drop files or folders onto the drop area, or use the browse buttons.
3. Type a password (8 characters minimum) and repeat it.
4. Set the options you want: Shred originals, Compress, Combine, Key file, Save to.
5. Click **Lock**.

`Photos` becomes `Photos.zelock`, `report.pdf` becomes `report.pdf.zelock`, written next to
the source unless you chose another folder. When the job finishes, the originals are gone
and the password fields are cleared.

If a name is already taken, Zelock writes `name (2).zelock` instead of overwriting.

### Unlock

1. Switch to **Unlock**.
2. Drop one or more `.zelock` files.
3. Type the password, add the key file if the container needs one, click **Unlock**.

Files come back using the original name stored inside the encrypted data.

### Check

Same as Unlock, but nothing is written. Zelock decrypts the container in memory and
reports whether every tag passed. Use it to test an old backup, or to confirm you still
remember the password before deleting your only other copy.

### Salvage

For damaged containers. See [Salvage](#salvage) below.

### Save to

The **Save to** row applies to Lock, Unlock and Salvage. "Same folder" writes next to the
source. **Change** picks a folder, **Reset** goes back to the default.

The output folder cannot be inside a folder you are locking. Zelock blocks that, because
the archive walk would otherwise try to include the container it is writing.

### Combine into one container

With two or more items selected, tick **Combine** and give the bundle a name. Everything
goes into one container, and it restores as a single folder with that name.

Zelock refuses the job up front if two selected items share a name, or if one selection
sits inside another.

### The queue

Each row has a status dot: grey queued, blue working, green done, red failed. Hover a row
to see its error. **Retry failed** re-runs only the failures and asks for the password
again. **Clear** empties the list.

Passwords are always cleared after a job. The list is not, so you can see what happened.

### Shortcuts

| Key | Action |
|---|---|
| `Ctrl+O` | Browse for files |
| `Enter` | Run the job (from a password field) |
| `Esc` | Cancel the running job |

After a job, a **Show** link selects the result in Explorer.

### Cancelling

Cancelling during encryption or verification removes the temporary `.part` file and
leaves your originals alone. Cancelling during the shred step is safe for your data,
because the container is already complete and verified, but some originals may already be
overwritten. Restore them from the container.

## Explorer right-click menu

Move `Zelock.exe` to the folder it will live in, then click **Add to Explorer menu** at the
bottom of the window. The entries store the exe path, so moving it later breaks them.
Remove and add again if you move it.

You get:

| Where | Entry |
|---|---|
| Any file | Lock with Zelock |
| Any folder | Lock with Zelock |
| Any `.zelock` | Unlock with Zelock |
| Any `.zelock` | Check with Zelock |
| Any `.zelock` | Salvage with Zelock |

Everything lives under `HKEY_CURRENT_USER\Software\Classes`. No admin rights, no
machine-wide changes. **Remove from Explorer menu** deletes it all, and Explorer picks up
the change without a logoff.

Selecting many files and using the menu opens one window with all of them, thanks to the
single-instance lock. Installing from a `wails dev` build is blocked, because that binary
is temporary.

## Command line

`zelock-cli.exe` uses the same engine as the app.

```
zelock-cli <command> [flags] <paths...>
```

| Command | Action |
|---|---|
| `lock` | Encrypt, verify, then remove the originals |
| `unlock` | Restore containers |
| `check` | Verify without writing |
| `salvage` | Recover the readable part of a damaged container |

| Flag | Meaning |
|---|---|
| `--out DIR` | Output folder. Default is next to the source. |
| `--keyfile FILE` | Require this file as well as the password |
| `--compress` | Compress before encrypting |
| `--shred` | Overwrite originals before deleting |
| `--combine` | Pack all paths into one container |
| `--name NAME` | Bundle name, default `Bundle` |
| `--yes` | Skip the confirmation prompt |

**Put flags before the paths.** `zelock-cli lock --compress D:\Docs` works,
`zelock-cli lock D:\Docs --compress` does not.

Examples:

```powershell
zelock-cli lock --compress --out D:\Vault --yes D:\Docs D:\Photos
zelock-cli lock --combine --name Tax2026 --keyfile key.bin D:\Tax D:\receipts.pdf
zelock-cli unlock box.zelock
zelock-cli check --keyfile key.bin box.zelock
zelock-cli salvage --out D:\Recovered damaged.zelock
```

**The password is never a command line argument.** argv is visible to other processes and
ends up in shell history. Zelock prompts on the terminal with no echo, or reads one line
from stdin when piped:

```powershell
Get-Content pass.txt | zelock-cli unlock --yes box.zelock
```

Locking removes originals, so it asks for confirmation. Without a terminal you must pass
`--yes`.

Results go to stdout, one path per line, so you can pipe them. Progress and errors go to
stderr. Exit codes: `0` all good, `1` something failed, `2` bad usage. `Ctrl+C` cancels
safely.

## Choosing a password

Length matters more than symbols. Four or five random words beat `P@ssw0rd1!` by a wide
margin, and you will actually remember them.

- Minimum accepted length is 8 characters. That is a floor, not a recommendation.
- Aim for 12 or more, ideally a short phrase.
- Do not reuse a password from an online account.
- Write it down somewhere safe, or keep it in a password manager.

The strength meter is a rough estimate based on length, character variety, common words
and keyboard patterns. Treat "Strong" as "not obviously bad", not as a guarantee.

There is no confirmation email, no hint and no reset. Lost password means lost files.

## Key files

A key file is an optional second factor. Pick any file and Zelock hashes it with SHA-256,
appends that digest to your password, and feeds the result into Argon2id. Both the
password and the exact file are then required.

The container header records that a key file is needed, but not which file or its hash.
Unlocking without one says "this container needs a key file" rather than pretending the
password was wrong.

Read this before using one:

- **Any change to the file breaks it.** A single flipped byte, a re-saved photo, an edited
  ID3 tag, a synced "optimised" copy. The data is then unrecoverable.
- Use something stable: a generated random file, a PDF you never touch. Not a photo your
  phone might re-encode.
- **Keep a backup of the key file.** Two copies, different places.
- A key file is not a password replacement. A weak password plus a key file is still a
  weak password if the attacker has the file.
- Anyone who has both your password and the file can decrypt. It protects against a stolen
  container, not a compromised machine.

## How it works

### 1. Password to key

Your password is not used directly. It goes through **Argon2id**:

| Setting | Value |
|---|---|
| Memory | 64 MiB |
| Passes | 3 |
| Lanes | 4 |
| Salt | 16 random bytes, new for every container |
| Output | 32 bytes (256-bit key) |

With a key file, the input is `password || SHA-256(keyfile)`. The digest is always the last
32 bytes, so the pairing is unambiguous.

Argon2id is memory-hard. A GPU cracker has to spend real memory on every guess, which is
what makes large-scale guessing expensive. On a desktop this takes roughly 100 to 300 ms.

The parameters live in the container header, so containers keep working if defaults change
later.

### 2. Encrypting the data

The key drives **AES-256-GCM**. Data is split into 1 MiB chunks and each chunk is sealed on
its own:

- The nonce is an 8-byte random prefix from the header plus a 32-bit chunk counter. Every
  container has its own salt and therefore its own key, so nonces never repeat across files.
- The additional authenticated data covers the full 48-byte header, the chunk index and a
  flag marking the last chunk.

Because the index and the final flag are authenticated, an attacker cannot reorder chunks,
drop the tail of a file, splice chunks between containers, or edit header fields. Any of
that makes the tag check fail.

GCM is authenticated encryption: confidentiality and integrity together. A wrong password
and a modified file both surface as an error, never as silently corrupted output.

### 3. Compression

With Compress on, the plaintext is passed through gzip before encryption. The stored name
is inside that stream too. Compression is off by default because most personal files are
already compressed and the extra pass costs time.

One honest consequence: the container size then reveals how compressible your contents
were. For static file encryption this is not a practical attack, but it is not hidden either.

### 4. Folders and bundles

A folder is packed as a **TAR stream** written directly into the encryptor. TAR is
sequential, so it works with a forward-only stream. ZIP needs random access and a known
size, which would force a plaintext temporary archive onto the disk. Zelock never writes
plaintext anywhere.

A bundle is the same TAR stream with each selected item at the top level. It always
restores as one folder.

Symlinks, junctions, devices and other special entries are skipped. Regular files and
directories keep their names, permissions and modified times.

### 5. Verify, then delete

The order is the important part:

1. Write the container to `name.zelock.part`.
2. Close it, flush it, fsync it.
3. Open it again and decrypt the entire thing to nowhere, checking every tag.
4. Rename `.part` to `.zelock`.
5. Only now remove the originals, and only if nothing was skipped.

If anything fails at step 1 to 3, the temporary file is deleted and your originals are
still there. If a file could not be read, it is not in the container, so nothing is deleted
at all. If an original cannot be deleted, for example because it is open in another
program, you get a warning and the container is kept.

## The .zelock format

48-byte header, then length-prefixed frames.

| Offset | Size | Field |
|--------|------|-------|
| 0 | 4 | magic `ZELK` |
| 4 | 1 | version: 1 plain, 2 uses key file / compression / bundle |
| 5 | 1 | kind: 0 file, 1 folder, 2 bundle |
| 6 | 1 | flags, bit 0 = key file required |
| 7 | 1 | codec: 0 none, 1 gzip |
| 8 | 16 | Argon2id salt |
| 24 | 8 | nonce prefix |
| 32 | 4 | chunk size, little endian |
| 36 | 4 | Argon2 time cost |
| 40 | 4 | Argon2 memory in KiB |
| 44 | 1 | Argon2 lanes |
| 45 | 3 | reserved |
| 48 | ... | frames |

Each frame:

```
[1 byte final flag][4 bytes ciphertext length, LE][ciphertext + 16-byte GCM tag]
```

The stream always ends with a frame flagged as final, even if it carries no data. That is
how truncation is caught.

The plaintext is a 2-byte little-endian length, the original name, then the raw file bytes
or the TAR stream. With codec 1, that whole plaintext is gzipped before encryption. The
name is encrypted like everything else.

**Version rule.** A container that uses no key file, no compression and no bundle is
written as version 1, so older builds can still open it. Anything else is written as
version 2, and older builds refuse it with a clear message instead of misreading it. A
version 1 header claiming a codec or a key file is rejected as corrupt.

Header fields are bounds-checked on read. A crafted container cannot ask the app to
allocate gigabytes of Argon2 memory.

## Salvage

GCM authenticates each chunk independently. If chunk 500 fails, chunks 0 to 499 were
verified and their plaintext is trustworthy. Salvage writes exactly that much and stops.

- Output is `name.partial` for a file, `name (partial)` for a folder, so it can never be
  mistaken for a complete restore.
- If the container turns out to be intact, the result is renamed normally and you are told.
- The container is never modified and never deleted.
- A wrong password fails on the first chunk, so nothing is written.
- A half-extracted archive entry is removed rather than left behind.

What it cannot do: bring back anything after the first bad chunk. There is no redundancy in
the format, so damaged bytes are gone. Salvage limits the loss, it does not undo it. Keep
backups.

## What it protects against

**Covered**

- Someone opening your locked files without the password.
- Someone copying the container to another machine, or reading the drive directly.
- Offline password guessing at scale, made expensive by Argon2id.
- Silent tampering: edited bytes, reordered chunks, truncated files, patched headers.
- A stolen container when a key file is used and the file was not stolen with it.
- Recovery tools looking for deleted originals, when the shredder is used on a mechanical
  hard drive.

**Not covered**

- A weak password. `summer2024` falls to a dictionary attack regardless of the cipher.
- Malware running while the files are unlocked. Zelock protects data at rest.
- A keylogger capturing your password as you type it.
- Someone watching your screen.
- Copies you forgot about: cloud sync, email attachments, backups, shadow copies,
  Explorer thumbnails, recent-file lists in other apps.
- Metadata. `Tax.zelock` still tells people you have tax documents.
- Rubber-hose situations. No tool solves that.

If your threat model includes someone with continuous access to your running machine, use
full-disk encryption and lock the machine when you walk away.

## About the shredder

With **Shred originals** on, Zelock does this per file:

1. Clear the read-only flag.
2. Overwrite the whole file with random bytes.
3. Flush to disk, truncate to zero, flush again.
4. Rename it to a random name.
5. Delete it.

One pass is enough on modern drives. The "35 passes" advice comes from 1980s magnetic
encoding and does not apply today.

Now the honest part. Overwriting works through the filesystem, and the filesystem does not
always write to the same physical spot:

- **SSD and NVMe** use wear leveling. The controller may write your random bytes elsewhere
  and leave the old block mapped out but not erased.
- **Journaling filesystems** such as NTFS keep metadata, and sometimes small file contents,
  in the journal.
- **Volume Shadow Copies** and File History may hold older versions.
- **Cloud folders** like OneDrive or Dropbox keep their own copies and version history.

On an SSD, treat shredding as "makes casual recovery harder", not as a guarantee. If that
distinction matters to you, turn on BitLocker. Zelock is still useful for files you send
elsewhere.

If a file is locked by another process, Zelock falls back to a normal delete and warns you.

## Speed and memory

Everything streams. Nothing loads a whole file into RAM.

- Memory stays roughly flat regardless of file size. Expect around 100 to 150 MB in Task
  Manager, most of it the WebView2 UI, plus 64 MiB during key derivation.
- On a CPU with AES-NI, encryption is far faster than your disk. The drive is the bottleneck.
- Compression moves the bottleneck to the CPU. Expect tens of MB/s instead of hundreds.
- Locking with shred does roughly three passes over the data size: write the container,
  read it back to verify, overwrite the originals. A 10 GB folder is not instant.
- Unlocking is one read plus one write. Check is one read and no write.

Progress is based on bytes processed and updates about twelve times a second.

## Error messages

| Message | What it means |
|---|---|
| `not a Zelock container` | Not a `.zelock`, or the header is gone. |
| `unsupported container version` | Made by a newer version. Update Zelock. |
| `wrong password or damaged container` | Typo, or the data was altered. Both look identical on purpose. |
| `container is damaged or was modified` | Truncated, missing final frame, or extra bytes appended. |
| `this container needs a key file` | Pick the key file it was locked with. |
| `this container does not use a key file` | Clear the key file field. |
| `key file: ...` | The key file could not be read. |
| `password must be at least 8 characters` | Lock mode needs 8 or more. |
| `passwords do not match` | The two fields differ. |
| `password required` | Unlock, Check and Salvage need a password. |
| `nothing selected` | The list is empty. |
| `another job is already running` | Wait or cancel. |
| `only regular files and folders can be locked` | A symlink, device or similar was dropped. |
| `drive roots cannot be locked` | You tried to lock `C:\` or similar. |
| `system folders cannot be locked` | The Windows directory is blocked on purpose. |
| `a bundle needs at least two items` | Combine was ticked with one item. |
| `invalid bundle name` | Empty, too long, or contains characters Windows rejects. |
| `two selected items are both named ...` | Rename one, or lock them separately. |
| `one selected item is inside another` | Deselect the nested item. |
| `output folder does not exist` | The chosen Save to folder is gone. |
| `output path is not a folder` | Save to points at a file. |
| `output folder cannot be inside ...` | Pick a folder outside the source. |
| `not enough free space in ...` | Checked before the job starts. |
| `could not read ...` | A file failed mid-read. Job stopped, originals untouched. |
| `... changed while reading ...` | Something wrote to the file during the job. |
| `unsafe path in archive` | An entry tried to escape the output folder. Treated as hostile. |
| `verification failed: ...` | The new container failed its own check. Originals kept. Usually a disk problem. |
| `N files could not be read, originals kept` | Warning. Container is fine but incomplete, so nothing was deleted. |
| `locked, but the original could not be deleted` | Container is fine, original still there, often open somewhere. |
| `install the menu from the built Zelock.exe ...` | You are running a dev build. Use the release binary. |
| `that path no longer exists` | The Show link pointed at something that moved. |
| `Cancelled` | You stopped the job. |

CLI only:

| Message | What it means |
|---|---|
| `no paths given` | Nothing to work on. |
| `unknown command` | Use lock, unlock, check or salvage. |
| `--combine only applies to lock` | Combine is a lock-side option. |
| `lock removes the originals; pass --yes ...` | No terminal to confirm on. |
| `no password on stdin` | Nothing was piped in. |

## Build from source

You need:

- [Go](https://go.dev/dl/) 1.23 or newer
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation) for the GUI
- WebView2 runtime
- Windows 10/11 x64

No Node, no npm. The frontend is plain HTML, CSS and JavaScript served from `frontend/dist`.

```powershell
git clone https://github.com/khdxsohee/Zelock.git
cd Zelock
go mod tidy
wails doctor      # optional, checks your setup
wails dev         # GUI with hot reload
```

Both binaries:

```powershell
wails build -clean -platform windows/amd64
go build -trimpath -ldflags "-s -w" -o build/bin/zelock-cli.exe ./cmd/zelock-cli
```

Output: `build/bin/Zelock.exe` and `build/bin/zelock-cli.exe`.

The CLI is a separate console binary on purpose. Building the GUI with a console subsystem
would pop a black window on every launch.

Useful Wails flags:

| Flag | Effect |
|---|---|
| `-webview2 embed` | Bundles the WebView2 bootstrapper. Bigger exe, works without the runtime. |
| `-nsis` | Builds an installer instead of a bare exe. |

Avoid packing with UPX. It saves a few megabytes and gets you flagged by antivirus engines.

### Tests

```powershell
go test ./...
go vet ./...
```

41 tests, no network and no fixtures. They take 10 to 20 seconds because Argon2id is
deliberately slow.

- **Crypto:** round-trips at exact chunk boundaries, empty input, wrong passwords,
  single-byte changes in header, ciphertext and tag, truncated tails, dropped final frame,
  appended garbage, reordered frames, frames spliced between containers, absurd Argon2
  parameters, and a version 1 header claiming a codec.
- **Vault:** file and folder round-trips, shredding, cancellation leaving originals
  untouched, name collisions, output folder rules, tamper detection, Check writing nothing,
  compression round-trips, key file enforcement, bundle rules, salvage of truncated
  containers, salvage refusing a wrong password, and TAR path escapes.
- **Args:** mode flags, short flags, unknown flags, exe path stripping, bare paths.

## Project layout

```
zelock/
├── main.go                  window setup, single instance, embeds the frontend
├── app.go                   bound methods, job state, args, dialogs
├── main_test.go
├── wails.json
├── cmd/
│   └── zelock-cli/
│       └── main.go          console front end
├── internal/
│   ├── crypto/
│   │   ├── format.go        header layout, versions, validation
│   │   ├── kdf.go           Argon2id, key file digest, key wiping
│   │   ├── stream.go        chunked AES-GCM writer and reader
│   │   └── stream_test.go
│   ├── vault/
│   │   ├── vault.go         types, options, progress reporting
│   │   ├── container.go     open, authenticate, read the stored name
│   │   ├── lock.go          encrypt, verify, remove originals, bundles
│   │   ├── unlock.go        decrypt and restore
│   │   ├── check.go         verify without writing
│   │   ├── salvage.go       recover the verified prefix
│   │   ├── archive.go       TAR streaming in and out, skip handling
│   │   ├── paths.go         name collisions, path safety, guards
│   │   ├── space_windows.go free space check
│   │   ├── space_other.go   no-op for non-Windows builds
│   │   ├── vault_test.go
│   │   └── v2_test.go
│   ├── shell/
│   │   ├── menu_windows.go  per-user Explorer entries
│   │   └── menu_other.go
│   ├── shred/
│   │   └── shred.go         overwrite, rename, delete
│   └── strength/
│       └── strength.go      password estimate
└── frontend/
    └── dist/
        ├── index.html
        ├── style.css
        └── app.js
```

The Go side does all the work. The frontend calls bound methods and listens for progress
events, so there is no crypto logic in JavaScript.

## FAQ

**I forgot my password. Can you help?**
No. The password is never stored, and the key only exists while you type it. There is no
backdoor and no reset. This is the point of the design.

**I lost the key file.**
Same answer. If the exact file is gone, the data is gone. Keep two copies.

**Can I open my container on another PC?**
Yes. Copy the `.zelock` and `Zelock.exe`, and the key file if one was used. Containers are
self-contained: salt, parameters and nonce live in the header.

**Do old containers still work?**
Yes. Anything from 1.0.0 or 1.1.0 opens here. Plain containers made now are still written
as version 1, so they open in older builds too.

**Can I check a container without extracting it?**
Yes, the Check tab. It decrypts in memory and writes nothing.

**My container is damaged. Is everything lost?**
Not necessarily. Try Salvage. It recovers everything up to the first chunk that fails its
check. Anything after that is gone.

**What happens if a file inside my folder cannot be read?**
It is skipped and reported. Because it is not in the container, Zelock keeps all the
originals rather than deleting them.

**Can I add files to an existing container?**
No. Unlock it, add your files, lock it again.

**Can I change the password?**
Unlock, then lock with the new password. A cheap re-key needs a key-wrapping layer, which
is on the roadmap.

**Does it compress?**
Only if you tick Compress. Otherwise containers are about the same size as the source.

**Does Zelock connect to the internet?**
No. There is no networking code in the project.

**Why does my antivirus complain?**
The binaries are unsigned and the shredder overwrites files, which looks suspicious to
heuristics. Build from source, and check the SHA256 of your download.

**Do I need admin rights?**
No, including for the Explorer menu. You need them only if the folder you are working on
requires them.

**The right-click menu stopped working.**
You moved `Zelock.exe`. Remove the menu and add it again from the new location.

**Where is my password kept while the app is open?**
In memory only, and the derived key buffer is zeroed after use. Go strings cannot be
wiped, so this is best effort, not a guarantee against memory scraping.

**Does it keep my file timestamps?**
Folders yes. A restored single file gets a new modified time in this version.

**How big can a file be?**
Far beyond any current drive. The chunk counter allows about 4 PiB per container.

## Known limits

- Windows only for now.
- Compression is gzip only, and off by default.
- No appending to a container, no in-place password change.
- Container name, size and timestamps are not hidden. With compression, size also reveals
  compressibility.
- Symlinks and special files are skipped.
- Restored single files get a new modified timestamp.
- Paths over 260 characters may fail without long path support enabled in Windows.
- Salvage cannot recover data after the first bad chunk. There is no redundancy.
- The Explorer menu stores the exe path, so moving the exe breaks it.
- CLI flags must come before paths.
- No code signing yet, so first-run warnings are expected.
- The strength meter is a heuristic, not a real cracking estimate.

## Roadmap

- Password change without a full unlock and re-lock. Needs a key-wrapping layer.
- Preserve timestamps for single files.
- Long path support beyond 260 characters.
- Remember the shred and compress settings between runs.
- Optional Linux and macOS builds. The shell and free-space code is Windows-specific.
- Signed binaries.

Ideas and pull requests are welcome. Open an
[issue](https://github.com/khdxsohee/Zelock/issues) first if it is a big change.

## License

MIT. See [LICENSE](LICENSE).

## Disclaimer

This software is provided as is, without warranty of any kind. Encryption is unforgiving:
a lost password, a lost key file or a corrupted container means lost data. Test on copies,
keep backups, and do not make Zelock the only place where something important exists.
