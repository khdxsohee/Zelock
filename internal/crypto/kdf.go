package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"io"
	"os"

	"golang.org/x/crypto/argon2"
)

type Params struct {
	Time    uint32
	Memory  uint32 // KiB
	Threads uint8
}

// 64 MiB / 3 passes / 4 lanes. Roughly 100-300 ms on a desktop CPU.
var DefaultParams = Params{Time: 3, Memory: 64 * 1024, Threads: 4}

func DeriveKey(password, salt []byte, p Params) []byte {
	return argon2.IDKey(password, salt, p.Time, p.Memory, p.Threads, KeyLen)
}

// DeriveKeyWithKeyfile appends the key file digest to the password. The digest is
// always 32 bytes at the end, so the pairing is unambiguous.
func DeriveKeyWithKeyfile(password, salt, digest []byte, p Params) []byte {
	buf := make([]byte, 0, len(password)+len(digest))
	buf = append(buf, password...)
	buf = append(buf, digest...)
	defer Wipe(buf)
	return argon2.IDKey(buf, salt, p.Time, p.Memory, p.Threads, KeyLen)
}

// KeyfileDigest streams a file through SHA-256. Any size, constant memory.
func KeyfileDigest(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

func RandomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return b
}

// Wipe clears a key buffer. Go strings are immutable, so this is best effort.
func Wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
