package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	magic      = "ZELK"
	version    = byte(1)
	headerSize = 46
	chunkSize  = uint32(1 << 20) // 1 MiB
)

type argonParams struct {
	Memory  uint32 // KiB
	Time    uint32
	Threads uint8
}

var defaultParams = argonParams{
	Memory:  64 * 1024, // 64 MiB
	Time:    3,
	Threads: 4,
}

var (
	ErrInvalidFile   = errors.New("invalid zelock file")
	ErrWrongPassword = errors.New("wrong password or corrupted file")
)

func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func buildHeader(salt, nonce []byte, p argonParams) []byte {
	h := make([]byte, 0, headerSize)

	h = append(h, []byte(magic)...)
	h = append(h, version)
	h = append(h, salt...)
	h = append(h, nonce...)

	var b [4]byte

	binary.LittleEndian.PutUint32(b[:], p.Memory)
	h = append(h, b[:]...)

	binary.LittleEndian.PutUint32(b[:], p.Time)
	h = append(h, b[:]...)

	h = append(h, p.Threads)

	binary.LittleEndian.PutUint32(b[:], chunkSize)
	h = append(h, b[:]...)

	return h
}

func chunkNonce(base []byte, index uint64) ([]byte, error) {
	if len(base) != 12 {
		return nil, ErrInvalidFile
	}

	nonce := make([]byte, 12)
	copy(nonce, base)

	start := binary.BigEndian.Uint64(nonce[4:])
	if ^uint64(0)-start < index {
		return nil, ErrInvalidFile
	}

	binary.BigEndian.PutUint64(nonce[4:], start+index)
	return nonce, nil
}

func chunkAAD(header []byte, final byte, index uint64) []byte {
	aad := make([]byte, 0, len(header)+9)
	aad = append(aad, header...)
	aad = append(aad, final)

	var idx [8]byte
	binary.BigEndian.PutUint64(idx[:], index)
	aad = append(aad, idx[:]...)

	return aad
}

func writeChunk(
	w io.Writer,
	gcm cipher.AEAD,
	baseNonce []byte,
	index uint64,
	plain []byte,
	final bool,
	header []byte,
) error {
	var finalByte byte
	if final {
		finalByte = 1
	}

	nonce, err := chunkNonce(baseNonce, index)
	if err != nil {
		return err
	}

	sealed := gcm.Seal(nil, nonce, plain, chunkAAD(header, finalByte, index))

	if _, err := w.Write([]byte{finalByte}); err != nil {
		return err
	}

	var lenBuf [4]byte
	binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(sealed)))

	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}

	_, err = w.Write(sealed)
	return err
}

func EncryptStream(r io.Reader, w io.Writer, password string) error {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}

	baseNonce := make([]byte, 12)
	if _, err := rand.Read(baseNonce[:4]); err != nil {
		return err
	}

	p := defaultParams
	header := buildHeader(salt, baseNonce, p)

	key := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, 32)
	defer zero(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	if _, err := w.Write(header); err != nil {
		return err
	}

	buf := make([]byte, chunkSize)
	var index uint64

	for {
		n, readErr := io.ReadFull(r, buf)
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			return readErr
		}

		final := readErr == io.EOF || readErr == io.ErrUnexpectedEOF

		if err := writeChunk(w, gcm, baseNonce, index, buf[:n], final, header); err != nil {
			return err
		}

		if final {
			break
		}

		index++
	}

	return nil
}

func DecryptStream(r io.Reader, w io.Writer, password string) error {
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return ErrInvalidFile
	}

	if string(header[:4]) != magic || header[4] != version {
		return ErrInvalidFile
	}

	salt := header[5:21]
	baseNonce := header[21:33]

	p := argonParams{
		Memory:  binary.LittleEndian.Uint32(header[33:37]),
		Time:    binary.LittleEndian.Uint32(header[37:41]),
		Threads: header[41],
	}

	fileChunkSize := binary.LittleEndian.Uint32(header[42:46])

	if p.Memory == 0 || p.Memory > 1024*1024 {
		return ErrInvalidFile
	}
	if p.Time == 0 || p.Time > 32 {
		return ErrInvalidFile
	}
	if p.Threads == 0 || p.Threads > 16 {
		return ErrInvalidFile
	}
	if fileChunkSize == 0 || fileChunkSize > 16<<20 {
		return ErrInvalidFile
	}

	key := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, 32)
	defer zero(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	maxSealed := fileChunkSize + uint32(gcm.Overhead())
	var index uint64

	for {
		var finalByte [1]byte
		if _, err := io.ReadFull(r, finalByte[:]); err != nil {
			return ErrInvalidFile
		}

		var lenBuf [4]byte
		if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
			return ErrInvalidFile
		}

		sealedLen := binary.LittleEndian.Uint32(lenBuf[:])
		if sealedLen < uint32(gcm.Overhead()) || sealedLen > maxSealed {
			return ErrInvalidFile
		}

		sealed := make([]byte, sealedLen)
		if _, err := io.ReadFull(r, sealed); err != nil {
			return ErrInvalidFile
		}

		nonce, err := chunkNonce(baseNonce, index)
		if err != nil {
			return err
		}

		plain, err := gcm.Open(nil, nonce, sealed, chunkAAD(header, finalByte[0], index))
		if err != nil {
			return ErrWrongPassword
		}

		if _, err := w.Write(plain); err != nil {
			return err
		}

		if finalByte[0] == 1 {
			break
		}

		index++
	}

	var extra [1]byte
	if _, err := r.Read(extra[:]); err != io.EOF {
		return ErrInvalidFile
	}

	return nil
}
