package crypto

import (
	"encoding/binary"
	"errors"
	"io"
)

// Container layout:
//
//	0   4   magic "ZELK"
//	4   1   version
//	5   1   kind (0 = file, 1 = folder)
//	6   2   reserved
//	8   16  argon2id salt
//	24  8   nonce prefix
//	32  4   chunk size (LE)
//	36  4   argon2 time (LE)
//	40  4   argon2 memory in KiB (LE)
//	44  1   argon2 threads
//	45  3   reserved
//	48  ..  frames: [final flag 1][cipher len 4 LE][ciphertext+tag]
//
// The whole header is used as additional authenticated data on every frame,
// so changing any header byte breaks decryption.
const (
	HeaderLen = 48
	SaltLen   = 16
	PrefixLen = 8
	KeyLen    = 32
	TagLen    = 16
	ChunkSize = 1 << 20
	Version   = 1
)

const (
	KindFile byte = 0
	KindDir  byte = 1
)

var (
	ErrNotZelock = errors.New("not a Zelock container")
	ErrCorrupt   = errors.New("container is damaged or was modified")
	ErrPassword  = errors.New("wrong password or damaged container")
	ErrTooBig    = errors.New("data exceeds the container limit")
)

type Header struct {
	Kind    byte
	Salt    [SaltLen]byte
	Prefix  [PrefixLen]byte
	Chunk   uint32
	Time    uint32
	Memory  uint32
	Threads uint8
}

func (h Header) Bytes() []byte {
	b := make([]byte, HeaderLen)
	copy(b[0:4], "ZELK")
	b[4] = Version
	b[5] = h.Kind
	copy(b[8:24], h.Salt[:])
	copy(b[24:32], h.Prefix[:])
	binary.LittleEndian.PutUint32(b[32:36], h.Chunk)
	binary.LittleEndian.PutUint32(b[36:40], h.Time)
	binary.LittleEndian.PutUint32(b[40:44], h.Memory)
	b[44] = h.Threads
	return b
}

// ParseHeader validates every field. The bounds matter: a hostile header must
// not be able to ask for gigabytes of Argon2 memory.
func ParseHeader(b []byte) (Header, error) {
	var h Header
	if len(b) != HeaderLen || string(b[0:4]) != "ZELK" {
		return h, ErrNotZelock
	}
	if b[4] != Version {
		return h, errors.New("unsupported container version")
	}
	h.Kind = b[5]
	if h.Kind != KindFile && h.Kind != KindDir {
		return h, ErrCorrupt
	}
	copy(h.Salt[:], b[8:24])
	copy(h.Prefix[:], b[24:32])
	h.Chunk = binary.LittleEndian.Uint32(b[32:36])
	h.Time = binary.LittleEndian.Uint32(b[36:40])
	h.Memory = binary.LittleEndian.Uint32(b[40:44])
	h.Threads = b[44]

	if h.Chunk < 4096 || h.Chunk > 16<<20 {
		return h, ErrCorrupt
	}
	if h.Time < 1 || h.Time > 10 {
		return h, ErrCorrupt
	}
	if h.Memory < 8*1024 || h.Memory > 1024*1024 {
		return h, ErrCorrupt
	}
	if h.Threads < 1 || h.Threads > 16 {
		return h, ErrCorrupt
	}
	return h, nil
}

func ReadHeader(r io.Reader) (Header, []byte, error) {
	b := make([]byte, HeaderLen)
	if _, err := io.ReadFull(r, b); err != nil {
		return Header{}, nil, ErrNotZelock
	}
	h, err := ParseHeader(b)
	return h, b, err
}
