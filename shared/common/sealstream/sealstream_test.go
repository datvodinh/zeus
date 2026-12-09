package sealstream

import (
	"bytes"
	"crypto/ecdh"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"

	"example.com/app/shared/common/sealbox"
)

func newKey(t *testing.T) *ecdh.PrivateKey {
	t.Helper()
	k, err := sealbox.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// seal writes plain in the given write sizes and returns the closed stream.
func seal(t *testing.T, key *ecdh.PrivateKey, info string, plain []byte, step int) []byte {
	t.Helper()
	var out bytes.Buffer
	w, err := NewWriter(&out, key.PublicKey().Bytes(), info)
	if err != nil {
		t.Fatal(err)
	}
	for len(plain) > 0 {
		n := min(step, len(plain))
		if _, err := w.Write(plain[:n]); err != nil {
			t.Fatal(err)
		}
		plain = plain[n:]
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func pattern(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i * 31)
	}
	return b
}

func TestStreamOpensToWhatWasWrittenAtEverySizeAroundAChunk(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	for _, n := range []int{0, 1, Chunk - 1, Chunk, Chunk + 1, 2 * Chunk, 2*Chunk + 7, 3*Chunk + 1} {
		for _, step := range []int{1 << 30, 100_000} {
			plain := pattern(n)
			sealed := seal(t, key, "info", plain, step)
			var got bytes.Buffer
			if err := Open(bytes.NewReader(sealed), key, "info", &got); err != nil {
				t.Fatalf("%d bytes in writes of %d: %v", n, step, err)
			}
			if !bytes.Equal(got.Bytes(), plain) {
				t.Fatalf("%d bytes in writes of %d opened to %d other bytes", n, step, got.Len())
			}
		}
	}
}

func TestStreamDoesNotHoldItsPlainText(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	plain := bytes.Repeat([]byte("project backup "), 1000)
	if bytes.Contains(seal(t, key, "info", plain, len(plain)), []byte("project backup")) {
		t.Fatal("the sealed stream holds the plain text")
	}
}

func TestOpenRefusesAnotherKeyOrInfo(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	sealed := seal(t, key, "project-backup-v1\np1", []byte("data"), 4)
	if err := Open(bytes.NewReader(sealed), newKey(t), "project-backup-v1\np1", io.Discard); err == nil {
		t.Fatal("opened with another key")
	}
	if err := Open(bytes.NewReader(sealed), key, "project-backup-v1\np2", io.Discard); err == nil {
		t.Fatal("opened as another project's backup")
	}
}

func TestStreamWithoutCloseDoesNotOpen(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	var out bytes.Buffer
	w, err := NewWriter(&out, key.PublicKey().Bytes(), "info")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(pattern(Chunk + 10)); err != nil {
		t.Fatal(err)
	}
	err = Open(bytes.NewReader(out.Bytes()), key, "info", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "cut short") {
		t.Fatalf("Open = %v, want cut short", err)
	}
}

// chunks splits a sealed stream into its head and its length-prefixed chunks.
func chunks(t *testing.T, sealed []byte) (head []byte, parts [][]byte) {
	t.Helper()
	n := 4 + 2 + int(binary.BigEndian.Uint16(sealed[4:6])) + 8
	head, rest := sealed[:n], sealed[n:]
	for len(rest) > 0 {
		size := 4 + int(binary.BigEndian.Uint32(rest[:4]))
		parts = append(parts, rest[:size])
		rest = rest[size:]
	}
	return head, parts
}

func join(head []byte, parts ...[]byte) []byte {
	out := bytes.Clone(head)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func TestOpenRefusesAStreamThatWasCutReorderedOrJoined(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	sealed := seal(t, key, "info", pattern(2*Chunk+100), 1<<30)
	head, parts := chunks(t, sealed)
	if len(parts) != 3 {
		t.Fatalf("the stream has %d chunks, want 3", len(parts))
	}
	otherHead, otherParts := chunks(t, seal(t, key, "info", pattern(2*Chunk+100), 1<<30))
	flipped := bytes.Clone(sealed)
	flipped[len(head)+4+50] ^= 1
	huge := join(head, binary.BigEndian.AppendUint32(nil, Chunk+65))

	cases := []struct {
		name   string
		stream []byte
		want   string
	}{
		{"last chunk dropped", join(head, parts[0], parts[1]), "cut short"},
		{"cut in the middle of a chunk", sealed[:len(head)+1000], "cut short"},
		{"cut in a chunk's length", sealed[:len(head)+2], "cut short"},
		{"no chunks", head, "cut short"},
		{"first two chunks swapped", join(head, parts[1], parts[0], parts[2]), "does not open"},
		{"a chunk dropped from the middle", join(head, parts[0], parts[2]), "does not open"},
		{"a chunk sent twice", join(head, parts[0], parts[0], parts[1], parts[2]), "does not open"},
		{"a chunk of another stream", join(head, otherParts[0], parts[1], parts[2]), "does not open"},
		{"another stream's head", join(otherHead, parts...), "does not open"},
		{"one changed bit", flipped, "does not open"},
		{"a chunk longer than any chunk", huge, "too large"},
		{"a chunk of no bytes", join(head, []byte{0, 0, 0, 0}), "does not open"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := Open(bytes.NewReader(tc.stream), key, "info", io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Open = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestOpenStopsAtTheLastChunkAndLeavesWhatFollows(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	sealed := seal(t, key, "info", []byte("first"), 5)
	r := bytes.NewReader(append(bytes.Clone(sealed), "tail"...))
	var got bytes.Buffer
	if err := Open(r, key, "info", &got); err != nil || got.String() != "first" {
		t.Fatalf("Open = %q, %v", got.String(), err)
	}
	if rest, _ := io.ReadAll(r); string(rest) != "tail" {
		t.Fatalf("Open read past the stream: %q is left", rest)
	}
}

func TestReadHeadRefusesWhatIsNotASealedStream(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	sealed := seal(t, key, "info", []byte("x"), 1)
	head, _ := chunks(t, sealed)
	cases := []struct {
		name string
		in   []byte
		want string
	}{
		{"empty", nil, "not a sealed stream"},
		{"three bytes", []byte("BKP"), "not a sealed stream"},
		{"another magic", append([]byte("BKP2"), sealed[4:]...), "not a sealed stream"},
		{"a zip file", []byte("PK\x03\x04 and more bytes here"), "not a sealed stream"},
		{"cut in the sealed key", head[:20], "cut short"},
		{"cut in the nonce prefix", head[:len(head)-1], "cut short"},
		{"a key length the stream does not have", []byte("BKP1\xff\xffshort"), "cut short"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, err := ReadHead(bytes.NewReader(tc.in))
			if err == nil || !strings.Contains(err.Error(), tc.want) || h != nil {
				t.Fatalf("ReadHead = %v, %v; want %q", h, err, tc.want)
			}
		})
	}
}

func TestOpenWithTheDataKeyOpensTheStreamAndAnotherKeyDoesNot(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	plain := pattern(Chunk + 5)
	sealed := seal(t, key, "info", plain, 1<<30)
	h, err := ReadHead(bytes.NewReader(sealed))
	if err != nil {
		t.Fatal(err)
	}
	data, err := sealbox.Open(key, "info", h.Sealed)
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	if err := OpenWith(bytes.NewReader(sealed), data, &got); err != nil || !bytes.Equal(got.Bytes(), plain) {
		t.Fatalf("OpenWith = %d bytes, %v", got.Len(), err)
	}
	wrong := bytes.Clone(data)
	wrong[0] ^= 1
	if err := OpenWith(bytes.NewReader(sealed), wrong, io.Discard); err == nil {
		t.Fatal("opened with another data key")
	}
	if err := OpenWith(bytes.NewReader(sealed), data[:5], io.Discard); err == nil {
		t.Fatal("opened with a data key of 5 bytes")
	}
	if err := OpenWith(strings.NewReader("junk"), data, io.Discard); err == nil {
		t.Fatal("opened junk")
	}
}

type failAfter struct {
	left int
}

func (f *failAfter) Write(b []byte) (int, error) {
	if f.left -= len(b); f.left < 0 {
		return 0, errors.New("disk full")
	}
	return len(b), nil
}

func TestWriterAndOpenPassOnAFailedWrite(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	if _, err := NewWriter(&failAfter{}, key.PublicKey().Bytes(), "info"); err == nil {
		t.Fatal("NewWriter hid a failed write of the head")
	}
	if _, err := NewWriter(io.Discard, []byte("short"), "info"); err == nil {
		t.Fatal("NewWriter took a key that is not a box key")
	}
	w, err := NewWriter(&failAfter{left: 200}, key.PublicKey().Bytes(), "info")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(pattern(Chunk + 1)); err == nil {
		t.Fatal("Write hid a failed chunk")
	}
	w, err = NewWriter(&failAfter{left: 100}, key.PublicKey().Bytes(), "info")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("small")); err != nil {
		t.Fatalf("a write that fits in the buffer failed: %v", err)
	}
	if err := w.Close(); err == nil {
		t.Fatal("Close hid a failed last chunk")
	}
	sealed := seal(t, key, "info", pattern(Chunk+5), 1<<30)
	if err := Open(bytes.NewReader(sealed), key, "info", &failAfter{left: 10}); err == nil || err.Error() != "disk full" {
		t.Fatalf("Open = %v, want the writer's own error", err)
	}
}
