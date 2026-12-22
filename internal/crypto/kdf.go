package crypto

import (
	"crypto/rand"

	"golang.org/x/crypto/argon2"
)

type Params struct {
	Time    uint32
	Memory  uint32 // KiB
	Threads uint8
}

// 64 MiB / 3 passes / 4 lanes. Roughly 100-300 ms on a desktop CPU, which is
// cheap for the user and expensive for a GPU cracker.
var DefaultParams = Params{Time: 3, Memory: 64 * 1024, Threads: 4}

func DeriveKey(password, salt []byte, p Params) []byte {
	return argon2.IDKey(password, salt, p.Time, p.Memory, p.Threads, KeyLen)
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
