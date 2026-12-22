package crypto

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"io"
	"testing"
)

const testPass = "correct horse battery staple"

func testHeader() (Header, []byte) {
	h := Header{Kind: KindFile, Chunk: 64 * 1024, Time: 1, Memory: 8 * 1024, Threads: 1}
	copy(h.Salt[:], RandomBytes(SaltLen))
	copy(h.Prefix[:], RandomBytes(PrefixLen))
	return h, h.Bytes()
}

func testKey(h Header, pass string) []byte {
	return DeriveKey([]byte(pass), h.Salt[:], Params{h.Time, h.Memory, h.Threads})
}

func seal(t *testing.T, data []byte) ([]byte, Header) {
	t.Helper()
	h, hb := testHeader()
	var buf bytes.Buffer
	buf.Write(hb)
	w, err := NewEncryptWriter(&buf, testKey(h, testPass), hb, h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), h
}

func open(container []byte, h Header, pass string) ([]byte, error) {
	hh, hb, err := ReadHeader(bytes.NewReader(container))
	if err != nil {
		return nil, err
	}
	r, err := NewDecryptReader(bytes.NewReader(container[HeaderLen:]), testKey(hh, pass), hb, hh)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}

// frames splits the payload so tests can reorder, drop or splice chunks.
func frames(t *testing.T, c []byte) [][]byte {
	t.Helper()
	var out [][]byte
	for i := HeaderLen; i < len(c); {
		if i+5 > len(c) {
			t.Fatal("short frame header")
		}
		n := int(binary.LittleEndian.Uint32(c[i+1 : i+5]))
		end := i + 5 + n
		if end > len(c) {
			t.Fatal("short frame body")
		}
		out = append(out, c[i:end])
		i = end
	}
	return out
}

func join(header []byte, fs [][]byte) []byte {
	var b bytes.Buffer
	b.Write(header)
	for _, f := range fs {
		b.Write(f)
	}
	return b.Bytes()
}

func randData(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func TestRoundTripSizes(t *testing.T) {
	for _, n := range []int{0, 1, 4096, 64*1024 - 1, 64 * 1024, 64*1024 + 1, 300 * 1024} {
		data := randData(n)
		c, h := seal(t, data)
		got, err := open(c, h, testPass)
		if err != nil {
			t.Fatalf("size %d: %v", n, err)
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("size %d: data mismatch", n)
		}
	}
}

func TestFinalFrameFlagged(t *testing.T) {
	c, _ := seal(t, randData(64*1024)) // exact chunk multiple
	fs := frames(t, c)
	if fs[len(fs)-1][0] != 1 {
		t.Fatal("last frame is not flagged final")
	}
}

func TestWrongPassword(t *testing.T) {
	c, h := seal(t, randData(5000))
	if _, err := open(c, h, "wrong password entirely"); err == nil {
		t.Fatal("expected failure with wrong password")
	}
}

func TestTamperKindByte(t *testing.T) {
	c, h := seal(t, randData(5000))
	c[5] ^= 1 // kind flips 0 -> 1, still a valid header
	if _, err := open(c, h, testPass); err == nil {
		t.Fatal("header change was not detected")
	}
}

func TestTamperCiphertext(t *testing.T) {
	c, h := seal(t, randData(5000))
	c[HeaderLen+5] ^= 0x80
	if _, err := open(c, h, testPass); err == nil {
		t.Fatal("ciphertext change was not detected")
	}
}

func TestTamperTag(t *testing.T) {
	c, h := seal(t, randData(5000))
	n := int(binary.LittleEndian.Uint32(c[HeaderLen+1 : HeaderLen+5]))
	c[HeaderLen+5+n-1] ^= 0x01
	if _, err := open(c, h, testPass); err == nil {
		t.Fatal("tag change was not detected")
	}
}

func TestTruncatedTail(t *testing.T) {
	c, h := seal(t, randData(200*1024))
	if _, err := open(c[:len(c)-20], h, testPass); err == nil {
		t.Fatal("truncation was not detected")
	}
}

func TestDroppedFinalFrame(t *testing.T) {
	c, h := seal(t, randData(200*1024))
	fs := frames(t, c)
	short := join(c[:HeaderLen], fs[:len(fs)-1])
	if _, err := open(short, h, testPass); err != ErrCorrupt {
		t.Fatalf("expected ErrCorrupt, got %v", err)
	}
}

func TestAppendedGarbage(t *testing.T) {
	c, h := seal(t, randData(5000))
	c = append(c, randData(8)...)
	if _, err := open(c, h, testPass); err != ErrCorrupt {
		t.Fatalf("expected ErrCorrupt, got %v", err)
	}
}

func TestReorderedFrames(t *testing.T) {
	c, h := seal(t, randData(200*1024))
	fs := frames(t, c)
	if len(fs) < 3 {
		t.Fatal("need at least 3 frames")
	}
	fs[0], fs[1] = fs[1], fs[0]
	if _, err := open(join(c[:HeaderLen], fs), h, testPass); err == nil {
		t.Fatal("reordering was not detected")
	}
}

func TestSplicedContainers(t *testing.T) {
	a, ha := seal(t, randData(200*1024))
	b, _ := seal(t, randData(200*1024))
	fa, fb := frames(t, a), frames(t, b)
	mixed := append([][]byte{fa[0]}, fb[1:]...)
	if _, err := open(join(a[:HeaderLen], mixed), ha, testPass); err == nil {
		t.Fatal("splice was not detected")
	}
}

func TestHeaderBounds(t *testing.T) {
	h, hb := testHeader()
	bad := append([]byte(nil), hb...)
	binary.LittleEndian.PutUint32(bad[40:44], 8*1024*1024) // 8 GiB of Argon2 memory
	if _, err := ParseHeader(bad); err == nil {
		t.Fatal("absurd memory cost was accepted")
	}
	_ = h
}
