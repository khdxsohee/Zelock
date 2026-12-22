# Zelock 1.0.0

First public build. A small Windows tool that locks files and folders with a password.
It runs offline. No account, no cloud, no recovery key.

## Download

**Zelock.exe** — portable, no installer. Save it anywhere and double-click.

- Windows 10 (1809 or newer) or Windows 11, 64-bit
- Microsoft WebView2 runtime (already installed on Windows 11 and most updated Windows 10 machines)
- No admin rights needed for normal use

If the app does not start, install the [WebView2 runtime](https://developer.microsoft.com/microsoft-edge/webview2/) and try again.

## What is in this build

- Lock a single file or a whole folder, including subfolders. Each item gets its own `.zelock` container.
- Drag files and folders straight onto the window, or use the browse buttons.
- Argon2id key derivation (64 MiB, 3 passes, 4 lanes) with a random 16-byte salt per container.
- AES-256-GCM encryption in 1 MiB chunks, so large files use very little memory.
- Every container is fully decrypted and checked before the originals are removed.
- Optional shredder: overwrites the original bytes, renames the file, then deletes it.
- Password strength meter with a short hint.
- Cancel button. A cancelled job never leaves a half-written container behind.
- No network code at all. The password is never written to disk.

## How to use

**Lock**

1. Stay on the Lock tab. Drop a file or folder onto the window.
2. Type a password (8 characters minimum) and confirm it.
3. Click Lock. The container appears next to the original, and the original is removed.

**Unlock**

1. Switch to the Unlock tab. Drop a `.zelock` file.
2. Type the password.
3. Click Unlock. The file or folder comes back next to the container.

If a file with the same name already exists, Zelock writes `name (2).zelock` instead of overwriting it.

## Read this before you lock anything important

- **There is no password recovery.** No hint, no backdoor, no reset. If the password is lost, the data is lost.
- Try it on a copy of a few files first, and unlock them again, before you trust it with anything you care about.
- Keep a backup of your containers. A damaged container cannot be repaired in this version.
- Shredding overwrites file data before deleting, but on SSD/NVMe drives, journaling filesystems, shadow copies and cloud-synced folders it cannot promise that older physical copies are gone. Use BitLocker if that matters to you.

## Known limits in 1.0.0

- Windows only.
- No compression. A container is about the same size as the source.
- One container per item. You cannot add files to an existing container or change its password without unlocking and locking again.
- The container name, its size and its timestamps stay visible. Only the contents and the original name are encrypted.
- Symlinks and special files are skipped when locking a folder.
- Restored single files get a new "modified" timestamp. Folders keep theirs.
- Paths longer than 260 characters may fail on systems without long path support.
- The exe is not code-signed, so SmartScreen or your antivirus may warn on first run.

## Build from source

```
git clone https://github.com/khdxsohee/Zelock.git
cd Zelock
go mod tidy
wails build -clean -platform windows/amd64
```

The binary lands in `build/bin/Zelock.exe`. Go 1.23+ and the Wails v2 CLI are required. Node is not needed.

## Checksum

```
SHA256 (Zelock.exe) = <paste your hash here>
```

Check it in PowerShell:

```powershell
Get-FileHash .\Zelock.exe -Algorithm SHA256
```

## Feedback

Bugs and ideas: https://github.com/khdxsohee/Zelock/issues
