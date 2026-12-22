package crypto

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"io"
)

const maxIndex = 0xFFFFFFFF

func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Nonce = 8 random bytes from the header + 32-bit chunk counter.
// Every container has its own salt, so its own key, so no cross-file reuse.
func nonceFor(prefix []byte, index uint64) []byte {
	n := make([]byte, 12)
	copy(n[:8], prefix)
	binary.BigEndian.PutUint32(n[8:], uint32(index))
	return n
}

// AAD binds the header, the chunk position and the final flag together.
func aadFor(header []byte, index uint64, final byte) []byte {
	a := make([]byte, len(header)+9)
	copy(a, header)
	binary.BigEndian.PutUint64(a[len(header):], index)
	a[len(header)+8] = final
	return a
}

type encryptWriter struct {
	w      io.Writer
	aead   cipher.AEAD
	header []byte
	prefix []byte
	buf    []byte
	out    []byte
	n      int
	index  uint64
	closed bool
	err    error
}

// NewEncryptWriter wraps w. Close always writes a final frame, even an empty
// one, so a truncated container can never pass verification.
func NewEncryptWriter(w io.Writer, key, header []byte, h Header) (io.WriteCloser, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	size := int(h.Chunk)
	return &encryptWriter{
		w: w, aead: aead, header: header, prefix: h.Prefix[:],
		buf: make([]byte, size), out: make([]byte, 0, size+TagLen),
	}, nil
}

func (e *encryptWriter) Write(p []byte) (int, error) {
	if e.err != nil {
		return 0, e.err
	}
	if e.closed {
		return 0, errors.New("write after close")
	}
	total := 0
	for len(p) > 0 {
		n := copy(e.buf[e.n:], p)
		e.n += n
		p = p[n:]
		total += n
		if e.n == len(e.buf) {
			if err := e.seal(false); err != nil {
				e.err = err
				return total, err
			}
		}
	}
	return total, nil
}

func (e *encryptWriter) seal(final bool) error {
	if e.index > maxIndex {
		return ErrTooBig
	}
	var flag byte
	if final {
		flag = 1
	}
	ct := e.aead.Seal(e.out[:0], nonceFor(e.prefix, e.index), e.buf[:e.n], aadFor(e.header, e.index, flag))
	var fh [5]byte
	fh[0] = flag
	binary.LittleEndian.PutUint32(fh[1:], uint32(len(ct)))
	if _, err := e.w.Write(fh[:]); err != nil {
		return err
	}
	if _, err := e.w.Write(ct); err != nil {
		return err
	}
	e.n = 0
	e.index++
	return nil
}

func (e *encryptWriter) Close() error {
	if e.closed {
		return e.err
	}
	e.closed = true
	if e.err != nil {
		return e.err
	}
	e.err = e.seal(true)
	return e.err
}

type decryptReader struct {
	r      *bufio.Reader
	aead   cipher.AEAD
	header []byte
	prefix []byte
	chunk  int
	plain  []byte
	pos    int
	index  uint64
	done   bool
	err    error
}

func NewDecryptReader(r io.Reader, key, header []byte, h Header) (io.Reader, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	br, ok := r.(*bufio.Reader)
	if !ok {
		br = bufio.NewReaderSize(r, 1<<20)
	}
	return &decryptReader{
		r: br, aead: aead, header: header,
		prefix: h.Prefix[:], chunk: int(h.Chunk),
	}, nil
}

func (d *decryptReader) Read(p []byte) (int, error) {
	if d.err != nil {
		return 0, d.err
	}
	for d.pos >= len(d.plain) {
		if d.done {
			d.err = io.EOF
			return 0, io.EOF
		}
		if err := d.next(); err != nil {
			d.err = err
			return 0, err
		}
	}
	n := copy(p, d.plain[d.pos:])
	d.pos += n
	return n, nil
}

func (d *decryptReader) next() error {
	if d.index > maxIndex {
		return ErrCorrupt
	}
	var fh [5]byte
	if _, err := io.ReadFull(d.r, fh[:]); err != nil {
		return ErrCorrupt // stream ended before the final frame
	}
	final := fh[0]
	if final > 1 {
		return ErrCorrupt
	}
	size := binary.LittleEndian.Uint32(fh[1:])
	if size < TagLen || size > uint32(d.chunk+TagLen) {
		return ErrCorrupt
	}
	ct := make([]byte, size)
	if _, err := io.ReadFull(d.r, ct); err != nil {
		return ErrCorrupt
	}
	pt, err := d.aead.Open(nil, nonceFor(d.prefix, d.index), ct, aadFor(d.header, d.index, final))
	if err != nil {
		return ErrPassword
	}
	d.plain, d.pos = pt, 0
	d.index++

	if final == 1 {
		d.done = true
		if _, err := d.r.Peek(1); err != io.EOF {
			if err == nil {
				return ErrCorrupt // trailing bytes appended after the final frame
			}
			return err
		}
	}
	return nil
}
