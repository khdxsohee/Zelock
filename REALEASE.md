# Zelock 1.1.0

Second build. Adds a verify-only mode, an output folder picker, and much better
behaviour when a file cannot be read. Also brings a real test suite.

Containers are unchanged. Anything made with 1.0.0 opens in 1.1.0, and anything
made with 1.1.0 opens in 1.0.0. The format is still version 1.

## Download

**Zelock.exe** — portable, no installer. Replace your old copy.

- Windows 10 (1809+) or Windows 11, 64-bit
- Microsoft WebView2 runtime
- No admin rights needed for normal use

## What is new

**Check tab.** Verify a container without unlocking it. Zelock decrypts the whole
thing in memory, checks every authentication tag, and writes nothing to disk. Use it
to test a backup, or to confirm you remember the password before deleting your only
other copy.

**Choose where files go.** A "Save to" row lets you pick an output folder for both
locking and unlocking. Leave it on "Same folder" for the old behaviour.

**Unreadable files no longer kill the job.** If a file inside a folder cannot be
opened or stat'ed, it is skipped and reported instead of aborting the whole lock.

**Originals are kept when anything is skipped.** This is the important one. A skipped
file is not inside the container, so deleting it would destroy data. If even one file
is skipped, Zelock keeps all the originals and shows a warning. Nothing is removed
unless the container holds everything.

**Free space check.** Zelock checks the target drive before starting and refuses with
a clear message instead of failing halfway through a 20 GB write.

**Show in Explorer.** After a job, a "Show" link selects the result in Explorer.

**Small UI additions.** Item count and total size under the list, a Caps Lock warning
in the password field, a green/red border on the confirm field, `Ctrl+O` to browse and
`Esc` to cancel.

**24 automated tests.** Round-trips at chunk boundaries, wrong passwords, flipped
bytes in the header/ciphertext/tag, truncation, dropped final frame, appended garbage,
reordered frames, spliced containers, absurd Argon2 parameters, folder round-trips,
shredding, cancellation, name collisions, output folder handling, and TAR path escapes.

## One new guard

The output folder cannot be inside the folder you are locking. Otherwise the archive
walk would try to include the container it is currently writing.

## Behaviour worth knowing

- A read failure *during* a file copy still aborts the job. A half-written archive
  entry would corrupt the rest of the stream, so stopping is the safe answer. The
  temporary file is removed and your originals stay put.
- Cancelling during encryption or verification leaves originals untouched.
- Cancelling during the shred step is safe for your data, because the container is
  already complete and verified, but some originals may already be overwritten.
  Restore them from the container.

## Still true in 1.1.0

- **No password recovery.** Lost password means lost files.
- Shredding cannot guarantee erasure on SSD/NVMe, journaling filesystems, shadow
  copies or cloud-synced folders. Use BitLocker for that.
- No compression. Containers are about the same size as the source.
- One container per item. No appending, no in-place password change.
- Container name, size and timestamps stay visible.
- Symlinks and special files are skipped.
- Restored single files get a new modified timestamp.
- Paths over 260 characters may fail without long path support.
- The exe is unsigned, so SmartScreen may warn on first run.

## Build and test

```
git clone https://github.com/khdxsohee/Zelock.git
cd Zelock
go mod tidy
go test ./...
wails build -clean -platform windows/amd64
```

Binary: `build/bin/Zelock.exe`. Go 1.23+ and the Wails v2 CLI. No Node needed.

## Checksum

```
SHA256 (Zelock.exe) = <paste your hash here>
```

```powershell
Get-FileHash .\Zelock.exe -Algorithm SHA256
```

## Feedback

https://github.com/khdxsohee/Zelock/issues
```

**Publish:**

```powershell
wails build -clean -platform windows/amd64
Get-FileHash build\bin\Zelock.exe -Algorithm SHA256

git add .
git commit -m "Zelock 1.1.0: check mode, output folder, skip handling, tests"
git tag -a v1.1.0 -m "Zelock 1.1.0"
git push origin main
git push origin v1.1.0
```

---

## 2. README updates

Sirf ye sections replace karo, baaki waisa hi rehne do.

### `## Features` (replace)

```markdown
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
```

### `## How to use` — ye 3 subsections add karo (Unlock ke baad, Cancel se pehle)

```markdown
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
```

### `## Error messages` (replace)

```markdown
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
```

### `## Build from source` — end mein ye add karo

```markdown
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
```

### `## Project layout` (replace)

```markdown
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
```

### `## FAQ` — ye 2 entries add karo

```markdown
**Can I check a container without extracting it?**
Yes, use the Check tab. It decrypts everything in memory, verifies each tag, and writes
nothing. Good for testing backups.

**What happens if a file inside my folder cannot be read?**
It is skipped and listed in the warning. Because that file is not in the container,
Zelock keeps all the originals rather than deleting them. Fix the cause, usually a file
being open or a permissions problem, and run it again.
```

### `## Roadmap` (replace)

```markdown
## Roadmap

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
