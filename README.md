# Zelock

Offline file and folder encryption for Windows. No account, no network, no recovery key.
If you lose the password, the data is gone.

## How it works

- Argon2id derives a 256-bit key from your password (64 MiB, 3 passes, 4 lanes, 16-byte random salt).
- AES-256-GCM encrypts the data in 1 MiB chunks. Each chunk has its own nonce, and the
  header, chunk index and final-chunk flag are authenticated as additional data.
- Folders are packed as a TAR stream straight into the encryptor. No plaintext temp file
  is ever written.
- After writing, Zelock decrypts the whole container again to verify every auth tag.
  Only then are the originals removed.

## Container format (.zelock)

| Offset | Size | Field |
|--------|------|-------|
| 0 | 4 | magic `ZELK` |
| 4 | 1 | version |
| 5 | 1 | kind (0 file, 1 folder) |
| 6 | 2 | reserved |
| 8 | 16 | Argon2id salt |
| 24 | 8 | nonce prefix |
| 32 | 4 | chunk size |
| 36 | 4 | Argon2 time |
| 40 | 4 | Argon2 memory (KiB) |
| 44 | 1 | Argon2 threads |
| 45 | 3 | reserved |
| 48 | ... | frames: `[final flag][len][ciphertext+tag]` |

The original file name is stored inside the encrypted payload, not in the header.

## Build

    go mod tidy
    wails dev
    wails build -clean

Output: `build/bin/Zelock.exe`. Requires the WebView2 runtime (preinstalled on Windows 11).

## Limits you should know about

- Shredding overwrites file contents before deleting. On SSD/NVMe, journaling filesystems,
  shadow copies and cloud-synced folders this cannot guarantee that old physical copies
  are gone. Use full-disk encryption (BitLocker) if that is part of your threat model.
- Locked files keep their original size and the `.zelock` name. Metadata such as timestamps
  and the container name is not hidden.
- The password strength meter is a rough estimate, not a guarantee.
- Symlinks and special files are skipped when locking a folder.
- Very long paths (> 260 chars) may fail on systems without long path support.

## Roadmap

- Optional output folder
- Password reveal delay and clipboard-free autofill
- Container repair tool for damaged headers