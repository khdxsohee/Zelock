# Zelock

Lock files and folders with a password. Offline, portable, and small.

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078d4)
![Release](https://img.shields.io/github/v/release/khdxsohee/Zelock)
![License](https://img.shields.io/github/license/khdxsohee/Zelock)

Zelock turns a file or a folder into a single encrypted `.zelock` container. You need the
password to get it back. Nothing is uploaded, nothing is stored online, and there is no
recovery option if you forget the password.

<!-- Add a screenshot later and uncomment this line -->
<!-- ![Zelock](docs/screenshot.png) -->

## Contents

- [Why this exists](#why-this-exists)
- [Features](#features)
- [Download and install](#download-and-install)
- [How to use](#how-to-use)
- [Choosing a password](#choosing-a-password)
- [How it works](#how-it-works)
- [The .zelock format](#the-zelock-format)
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

- **Files and folders.** Lock one PDF, one video, or a folder with thousands of files
  and nested subfolders. Everything ends up in one container.
- **Drag and drop.** Drop items from Explorer onto the window. Browse buttons are there
  if you prefer clicking.
- **Real encryption.** Argon2id for the key, AES-256-GCM for the data.
- **Streaming.** Data is processed in 1 MiB chunks. A 40 GB folder does not need 40 GB of RAM.
- **Tamper detection.** Change one byte of a container and unlocking fails instead of
  giving you broken files.
- **Verify before delete.** After writing, Zelock decrypts the whole container again and
  checks every authentication tag. Only then does it touch your originals.
- **Check mode.** Verify any container without unlocking it. Nothing is written to disk.
- **Choose the output folder.** Save containers and restored files wherever you like,
  or keep the default of writing next to the source.
- **Skips what it cannot read.** One locked file does not ruin a folder job. And if
  anything is skipped, the originals are kept, because those files are not in the container.
- **Free space check.** Refuses to start a job that will not fit on the target drive.
- **Optional shredder.** Overwrite the original bytes, rename, then delete.
- **Password strength meter.** A rough estimate with a one-line hint, calculated locally.
- **Cancel.** Stop a job mid-way. Originals stay untouched until verification has passed.
- **Offline.** No account, no server, no telemetry, no update check. The app has no
  networking code.
- **Portable.** One exe, around 10 MB. No installer.
- **Tested.** 24 automated tests cover the crypto, the archive handling and the
  delete-after-verify ordering.

## Download and install

Grab `Zelock.exe` from the [latest release](https://github.com/khdxsohee/Zelock/releases/latest).
Put it in a folder you like and run it. That is the whole installation.

**Requirements**

| | |
|---|---|
| OS | Windows 10 (1809+) or Windows 11, 64-bit |
| Runtime | Microsoft WebView2 |
| Disk | ~10 MB for the app, plus space for your containers |
| Rights | Standard user is enough |

WebView2 ships with Windows 11 and arrives on Windows 10 through Windows Update. If the
window never opens, install it from
[Microsoft's site](https://developer.microsoft.com/microsoft-edge/webview2/) and try again.

The binary is not code-signed, so Windows SmartScreen may show a warning the first time.
Click "More info" then "Run anyway", or build it yourself from source.

## How to use

### Lock something

1. Open Zelock. The **Lock** tab is selected by default.
2. Drop a file or folder onto the drop area, or use **Browse files** / **Browse folder**.
3. Type a password and repeat it. The meter under the field shows how strong it looks.
4. Leave **Shred originals after locking** checked if you want the originals overwritten
   before deletion. Uncheck it for a normal delete.
5. Click **Lock**.

The container is written next to the source. `Photos` becomes `Photos.zelock`,
`report.pdf` becomes `report.pdf.zelock`. When the job finishes, the original is gone and
the password fields are cleared.

You can queue several items at once. Each one gets its own container and its own progress.

### Unlock something

1. Switch to the **Unlock** tab.
2. Drop a `.zelock` file (or several) onto the window.
3. Type the password and click **Unlock**.

The file or folder is restored next to the container, using the original name stored
inside the encrypted data. If that name is already taken, Zelock writes `name (2)` rather
than overwriting anything.

### Check a container

1. Switch to the **Check** tab.
2. Drop one or more `.zelock` files.
3. Type the password and click **Check**.

Zelock decrypts the whole container in memory and reports whether every tag passed.
Nothing is extracted, nothing is written. Use it to test an old backup, or to make sure
you still remember the password before you delete your only other copy.

### Choose where files go

The **Save to** row applies to both Lock and Unlock. By default it says "Same folder",
which writes next to the source. Click **Change** to pick a folder, **Reset** to go back
to the default.

The output folder cannot be inside the folder you are locking. Zelock blocks that,
because the archive walk would otherwise try to include the container it is writing.

### Shortcuts

| Key | Action |
|---|---|
| `Ctrl+O` | Browse for files |
| `Enter` | Run the current job (from a password field) |
| `Esc` | Cancel the running job |

After a job finishes, a **Show** link appears in the status line and selects the result
in Explorer.

### Cancel

The **Cancel** link appears next to the status line while a job runs. Cancelling during
encryption or verification removes the temporary `.part` file and leaves your originals
alone. Cancelling during the shred step is safe for your data too, because the container
is already complete and verified at that point, but some originals may already be
overwritten. Restore them from the container instead.

### Where things go

| Action | Result |
|---|---|
| Lock `D:\Docs\Tax` | `D:\Docs\Tax.zelock` |
| Lock `D:\Docs\scan.pdf` | `D:\Docs\scan.pdf.zelock` |
| Unlock `D:\Docs\Tax.zelock` | `D:\Docs\Tax\` |
| Name already exists | `Tax (2).zelock` or `Tax (2)\` |

## Choosing a password

Length matters more than symbols. Four or five random words beat `P@ssw0rd1!` by a wide
margin, and you will actually remember them.

- Minimum accepted length is 8 characters. That is a floor, not a recommendation.
- Aim for 12 or more, ideally a short phrase.
- Do not reuse a password from an account you use online.
- Write it down and keep the paper somewhere safe, or store it in a password manager.

The strength meter is a rough estimate based on length, character variety, common words
and keyboard patterns. It has never seen a real password database and it cannot promise
anything. Treat "Strong" as "not obviously bad", not as a guarantee.

There is no confirmation email, no hint and no reset. Lost password means lost files.

## How it works

### 1. Password to key

Your password is not used directly. It goes through **Argon2id** with:

| Setting | Value |
|---|---|
| Memory | 64 MiB |
| Passes | 3 |
| Lanes | 4 |
| Salt | 16 random bytes, new for every container |
| Output | 32 bytes (256-bit key) |

Argon2id is memory-hard. A GPU cracker has to spend real memory on every single guess,
which is what makes large-scale guessing expensive. On a normal desktop this takes roughly
100 to 300 ms, so you barely notice it.

The parameters are stored in the container header, so containers keep working if the
defaults change in a later version.

### 2. Encrypting the data

The key drives **AES-256-GCM**. Data is split into 1 MiB chunks and each chunk is sealed
on its own:

- The nonce is an 8-byte random prefix from the header plus a 32-bit chunk counter.
  Every container has its own salt and therefore its own key, so nonces never repeat
  across files.
- The additional authenticated data covers the full 48-byte header, the chunk index and
  a flag marking the last chunk.

That last part matters. Because the index and the final flag are authenticated, an
attacker cannot reorder chunks, drop the tail of a file, splice chunks between two
containers, or edit header fields. Any of that makes the tag check fail.

GCM is authenticated encryption: it protects confidentiality and integrity at the same
time. A wrong password and a modified file both surface as an error, never as silently
corrupted output.

### 3. Folders

A folder is packed as a **TAR stream** written directly into the encryptor. TAR is a
sequential format, which means it works with a forward-only stream. ZIP needs random
access and a known size, which would force a plaintext temporary archive onto the disk.
Zelock never writes plaintext anywhere.

Symlinks, junctions, devices and other special entries are skipped. Regular files and
directories are stored with their names, permissions and modified times.

There is no compression in this version. Photos, videos and archives are already
compressed, and skipping the step keeps things fast.

### 4. Verify, then delete

The order of operations is the important part:

1. Write the container to `name.zelock.part`.
2. Close it, flush it, fsync it.
3. Open it again and decrypt the entire thing to nowhere, checking every tag.
4. Rename `.part` to `.zelock`.
5. Only now remove the originals (shred or plain delete).

If anything fails at step 1 to 3, the temporary file is deleted and your originals are
still there. If the originals cannot be deleted, for example because a file is open in
another program, you get a warning and the container is kept.

## The .zelock format

48-byte header, then a series of length-prefixed frames.

| Offset | Size | Field |
|--------|------|-------|
| 0 | 4 | magic `ZELK` |
| 4 | 1 | format version (currently 1) |
| 5 | 1 | kind: 0 = file, 1 = folder |
| 6 | 2 | reserved |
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

The stream always ends with a frame flagged as final, even if that frame carries no data.
That is how truncation is caught.

Inside the encrypted payload, the first bytes are a 2-byte little-endian length followed
by the original file or folder name, then the raw file bytes or the TAR stream. The name
is encrypted like everything else.

Header fields are bounds-checked on read. A crafted container cannot ask the app to
allocate gigabytes of Argon2 memory.

## What it protects against

**Covered**

- Someone opening your locked files without the password.
- Someone copying the container to another machine, or reading the drive directly.
- Offline password guessing at scale, made expensive by Argon2id.
- Silent tampering: edited bytes, reordered chunks, truncated files, patched headers.
- Recovery tools that look for deleted originals, when the shredder is used on a
  mechanical hard drive.

**Not covered**

- A weak password. `summer2024` falls to a dictionary attack no matter how good the
  cipher is.
- Malware running while the files are unlocked. Zelock protects data at rest, not a live
  session.
- A keylogger or a compromised machine capturing your password as you type it.
- Someone watching your screen.
- Copies you forgot about: cloud sync, email attachments, backups, shadow copies,
  thumbnails cached by Explorer, recent-file lists in other apps.
- Metadata. The container's name, size and timestamps are visible. `Tax.zelock` still
  tells people you have tax documents.
- Rubber-hose situations. No tool solves that.

Zelock is a file encryption utility, not a full security suite. If your threat model
includes someone with continuous access to your running machine, use full-disk encryption
and lock the machine when you walk away.

## About the shredder

When **Shred originals** is checked, Zelock does this for each original file:

1. Clear the read-only flag.
2. Overwrite the whole file with random bytes.
3. Flush to disk, truncate to zero, flush again.
4. Rename it to a random name.
5. Delete it.

One pass is enough on modern drives. The old "35 passes" advice comes from 1980s magnetic
encoding and does not apply today.

Now the honest part. Overwriting works through the filesystem, and the filesystem does not
always write to the same physical spot:

- **SSD and NVMe** use wear leveling. The controller may write your random bytes to a
  different block and leave the old one mapped out but not erased.
- **Journaling filesystems** such as NTFS keep metadata, and sometimes small file contents,
  in the journal.
- **Volume Shadow Copies** and File History may hold older versions.
- **Cloud folders** like OneDrive or Dropbox keep their own copies and version history.

So on an SSD, treat shredding as "makes casual recovery harder", not as a guarantee. If
that distinction matters to you, turn on BitLocker and let the whole drive be encrypted.
Zelock will still be useful for the files you send elsewhere.

If a file is locked by another process, Zelock falls back to a normal delete and reports
a warning.

## Speed and memory

Everything streams. Nothing loads a whole file into RAM.

- Memory stays roughly flat regardless of file size. Expect around 100 to 150 MB in Task
  Manager, most of which is the WebView2 UI, plus 64 MiB during key derivation.
- On a CPU with AES-NI, encryption itself is far faster than your disk. The drive is the
  bottleneck.
- Locking with shred does roughly three passes of I/O over the data size: write the
  container, read it back to verify, overwrite the original. A 10 GB folder is not instant.
  Uncheck shred if you only need a normal delete.
- Unlocking is one read plus one write.

Progress is based on bytes processed and updates about twelve times a second. During
unlock it tracks container bytes read, so it moves in small steps rather than perfectly
smoothly.

## Error messages

| Message | What it means |
|---|---|
| `not a Zelock container` | The file is not a `.zelock`, or its header is gone. |
| `unsupported container version` | The container was made by a newer version of Zelock. |
| `wrong password or damaged container` | Typo in the password, or the encrypted data was altered. Both look identical on purpose. |
| `container is damaged or was modified` | Truncated file, missing final frame, or extra bytes appended. |
| `password must be at least 8 characters` | Lock mode needs 8 or more. |
| `passwords do not match` | The two fields differ. |
| `password required` | Unlock and Check need a password. |
| `nothing selected` | The list is empty. |
| `another job is already running` | Wait for the current job or cancel it. |
| `only regular files and folders can be locked` | You dropped a symlink, device or similar. |
| `drive roots cannot be locked` | You tried to lock `C:\` or similar. |
| `system folders cannot be locked` | The Windows directory is blocked on purpose. |
| `output folder does not exist` | The chosen Save to folder is gone. |
| `output path is not a folder` | You pointed Save to at a file. |
| `output folder cannot be inside the folder being locked` | Pick a folder outside the source. |
| `not enough free space in ...` | The target drive cannot hold the result. Zelock checks before starting. |
| `could not read ...` | A file failed mid-read. The job stopped, the temporary file was removed, originals are untouched. |
| `... changed while reading, close the app using it and retry` | Something wrote to the file during the job. |
| `unsafe path in archive` | An entry inside the container tried to escape the output folder. Treated as hostile. |
| `verification failed: ...` | The freshly written container did not pass its own check. Originals were kept. Usually a disk problem. |
| `N files could not be read, originals kept` | Warning, not a failure. The container is fine but incomplete, so nothing was deleted. |
| `locked, but the original could not be deleted` | Container is fine. The original is still there, often because it is open somewhere. |
| `that path no longer exists` | The Show link pointed at something that has since moved. |
| `Cancelled` | You stopped the job. |

## Build from source

You need:

- [Go](https://go.dev/dl/) 1.23 or newer
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation) (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- WebView2 runtime
- Windows 10/11 x64 to build the Windows binary

No Node, no npm. The frontend is plain HTML, CSS and JavaScript served straight from
`frontend/dist`.

```powershell
git clone https://github.com/khdxsohee/Zelock.git
cd Zelock
go mod tidy
wails doctor      # optional, checks your setup
wails dev         # run with hot reload
```

Release binary:

```powershell
wails build -clean -platform windows/amd64
```

Output: `build/bin/Zelock.exe`.

Useful flags:

### Tests

```powershell
go test ./...
go vet ./...
```

24 tests, no network and no fixtures. They take 10 to 20 seconds because Argon2id is
deliberately slow.

The crypto tests cover round-trips at exact chunk boundaries, empty input, wrong
passwords, single-byte changes in the header, ciphertext and tag, truncated tails,
a dropped final frame, appended garbage, reordered frames, frames spliced between two
containers, and a header asking for an absurd amount of Argon2 memory.

The vault tests cover file and folder round-trips, shredding, cancellation leaving the
original untouched, name collisions, the output folder rules, tamper detection, Check
mode writing nothing, and a TAR entry trying to escape the destination.

| Flag | Effect |
|---|---|
| `-webview2 embed` | Bundles the WebView2 bootstrapper. Bigger exe, works on machines without the runtime. |
| `-nsis` | Builds an installer instead of a bare exe. |

Avoid packing the exe with UPX. It saves a few megabytes and gets you flagged by antivirus
engines.

Quick check without the Wails toolchain:

```powershell
go build ./...
go vet ./...
```

## Project layout

```
zelock/
├── main.go                  window setup, embeds the frontend
├── app.go                   methods exposed to the UI, job state, dialogs
├── wails.json
├── internal/
│   ├── crypto/
│   │   ├── format.go        header layout and validation
│   │   ├── kdf.go           Argon2id, random bytes, key wiping
│   │   ├── stream.go        chunked AES-GCM writer and reader
│   │   └── stream_test.go
│   ├── vault/
│   │   ├── vault.go         shared types, options, progress reporting
│   │   ├── lock.go          encrypt, verify, remove originals
│   │   ├── unlock.go        decrypt and restore
│   │   ├── check.go         verify a container without writing
│   │   ├── archive.go       TAR streaming in and out, skip handling
│   │   ├── paths.go         name collisions, path safety, guards
│   │   ├── space_windows.go free space check
│   │   ├── space_other.go   no-op for non-Windows builds
│   │   └── vault_test.go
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

The Go side does all the work. The frontend only calls bound methods and listens for
progress events, so there is no crypto logic in JavaScript.

## FAQ

**I forgot my password. Can you help?**
No. The password is never stored anywhere, and the key only exists while you type it.
There is no backdoor and no reset. This is the point of the design.

**Can I open my container on another PC?**
Yes. Copy the `.zelock` file and `Zelock.exe` to the other machine and unlock with the same
password. Containers are self-contained: salt, parameters and nonce all live in the header.

**Does it work on USB sticks and external drives?**
Yes. Containers are ordinary files.

**Can I lock a file that is open in another program?**
Reading usually works, so the container gets created. Deleting the original may fail, and
you will see a warning. Close the other program and delete it yourself.

**Does it compress my files?**
No. A container is about the same size as the source, plus a small overhead.

**Can I add files to an existing container?**
Not in this version. Unlock it, add your files, lock it again.

**Can I change the password?**
Unlock, then lock with the new password. There is no re-key operation yet.

**Does Zelock connect to the internet?**
No. There is no networking code in the project. You can block it in the firewall and
nothing changes.

**Why does my antivirus complain?**
The exe is unsigned and it overwrites files when shredding, which looks suspicious to
heuristics. Build from source if you prefer, and check the SHA256 of the release download.

**Do I need admin rights?**
Not for your own files. You need them only if the folder you are working on requires them.

**Can I lock an already locked container?**
Yes. It works, it just adds a second layer and a second password to remember.

**Where is my password kept while the app is open?**
In memory only, and the derived key buffer is zeroed after use. Go strings cannot be
wiped, so this is best effort, not a guarantee against memory scraping.

**Does it keep my file timestamps?**
Folders yes. A restored single file gets a new modified time in this version.

**How big can a file be?**
Far beyond any current drive. The chunk counter allows about 4 PiB per container.

**Can I check a container without extracting it?**
Yes, use the Check tab. It decrypts everything in memory, verifies each tag, and writes
nothing. Good for testing backups.

**What happens if a file inside my folder cannot be read?**
It is skipped and listed in the warning. Because that file is not in the container,
Zelock keeps all the originals rather than deleting them. Fix the cause, usually a file
being open or a permissions problem, and run it again.

## Known limits

- Windows only for now.
- No compression.
- One container per item, no appending, no in-place password change.
- Container name, size and timestamps are not hidden.
- Symlinks and special files are skipped.
- Restored single files get a new modified timestamp.
- Paths over 260 characters may fail without long path support enabled in Windows.
- No repair tool for damaged containers. Keep backups.
- No code signing yet, so first-run warnings are expected.
- The strength meter is a heuristic, not a real password-cracking estimate.

Next up:

- Explorer right-click entries for lock, unlock and check.
- Optional compression.
- Password change without a full unlock and re-lock.
- Preserve timestamps for single files.
- Long path support beyond 260 characters.
- Remember the shred setting and last tab between runs.
- Per-item queue with retry.

Ideas and pull requests are welcome. Open an
[issue](https://github.com/khdxsohee/Zelock/issues) first if it is a big change.

## License

MIT. See [LICENSE](LICENSE).

## Disclaimer

This software is provided as is, without warranty of any kind. Encryption is unforgiving:
a lost password or a corrupted container means lost data. Test on copies, keep backups,
and do not make Zelock the only place where something important exists.

