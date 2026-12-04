// Package sealstream seals a long stream for the holder of a box key (ADR 0007): a project's backup, written on the
// computer that holds the project and kept by a broker that cannot read it. A fresh data key is sealed for the box key
// as in sealbox (HPKE), and the stream follows in chunks under AES-256-GCM, each bound to its place and to whether it
// is the last, so a stream that was cut short, reordered or joined to another does not open.
package sealstream

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"

	"example.com/app/services/internal/common/sealbox"
)

const (
	magic = "BKP1"
	// Chunk is how much plain text one chunk holds.
	Chunk = 256 << 10
)

// Writer seals what is written to it. Close ends the stream; without it the stream does not open.
type Writer struct {
	w      io.Writer
	aead   cipher.AEAD
	prefix []byte
	n      uint32
	buf    []byte
}

// NewWriter starts a stream on w for the holder of the box key; info names what the stream is, and opening it with
// another info fails.
func NewWriter(w io.Writer, key []byte, info string) (*Writer, error) {
	data := make([]byte, 32)
	prefix := make([]byte, 8)
	if _, err := rand.Read(data); err != nil {
		return nil, err
	}
	if _, err := rand.Read(prefix); err != nil {
		return nil, err
	}
	sealed, err := sealbox.Seal(key, info, data)
	if err != nil {
		return nil, err
	}
	a, err := newAEAD(data)
	if err != nil {
		return nil, err
	}
	head := append([]byte(magic), binary.BigEndian.AppendUint16(nil, uint16(len(sealed)))...)
	head = append(append(head, sealed...), prefix...)
	if _, err := w.Write(head); err != nil {
		return nil, err
	}
	return &Writer{w: w, aead: a, prefix: prefix}, nil
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(blk)
}

func (s *Writer) Write(b []byte) (int, error) {
	s.buf = append(s.buf, b...)
	for len(s.buf) > Chunk {
		if err := s.chunk(s.buf[:Chunk], false); err != nil {
			return 0, err
		}
		s.buf = s.buf[Chunk:]
	}
	return len(b), nil
}

// Close writes the last chunk.
func (s *Writer) Close() error { return s.chunk(s.buf, true) }

func (s *Writer) chunk(plain []byte, last bool) error {
	aad := []byte{0}
	if last {
		aad[0] = 1
	}
	sealed := s.aead.Seal(nil, binary.BigEndian.AppendUint32(append([]byte(nil), s.prefix...), s.n), plain, aad)
	s.n++
	if _, err := s.w.Write(binary.BigEndian.AppendUint32(nil, uint32(len(sealed)))); err != nil {
		return err
	}
	_, err := s.w.Write(sealed)
	return err
}

// Head is the start of a sealed stream: the data key as it is sealed for the box key, and the nonce prefix.
type Head struct {
	Sealed, Prefix []byte
}

// ReadHead reads the start of a sealed stream.
func ReadHead(r io.Reader) (*Head, error) {
	head := make([]byte, len(magic)+2)
	if _, err := io.ReadFull(r, head); err != nil || string(head[:len(magic)]) != magic {
		return nil, errors.New("not a sealed stream")
	}
	h := &Head{Sealed: make([]byte, binary.BigEndian.Uint16(head[len(magic):])), Prefix: make([]byte, 8)}
	if _, err := io.ReadFull(r, h.Sealed); err != nil {
		return nil, errors.New("the sealed stream was cut short")
	}
	if _, err := io.ReadFull(r, h.Prefix); err != nil {
		return nil, errors.New("the sealed stream was cut short")
	}
	return h, nil
}

// Open writes the plain stream in r to w, for the holder of the box key's private half.
func Open(r io.Reader, key *ecdh.PrivateKey, info string, w io.Writer) error {
	h, err := ReadHead(r)
	if err != nil {
		return err
	}
	data, err := sealbox.Open(key, info, h.Sealed)
	if err != nil {
		return err
	}
	return h.Body(r, data, w)
}

// OpenWith writes the plain stream in r to w for someone who was handed its data key.
func OpenWith(r io.Reader, data []byte, w io.Writer) error {
	h, err := ReadHead(r)
	if err != nil {
		return err
	}
	return h.Body(r, data, w)
}

// Body writes what follows the head, opened with the data key.
func (h *Head) Body(r io.Reader, data []byte, w io.Writer) error {
	prefix := h.Prefix
	a, err := newAEAD(data)
	if err != nil {
		return err
	}
	for n := uint32(0); ; n++ {
		var size [4]byte
		if _, err := io.ReadFull(r, size[:]); err != nil {
			return errors.New("the sealed stream was cut short")
		}
		if binary.BigEndian.Uint32(size[:]) > Chunk+64 {
			return errors.New("a chunk of the sealed stream is too large")
		}
		chunk := make([]byte, binary.BigEndian.Uint32(size[:]))
		if _, err := io.ReadFull(r, chunk); err != nil {
			return errors.New("the sealed stream was cut short")
		}
		nonce := binary.BigEndian.AppendUint32(append([]byte(nil), prefix...), n)
		if plain, err := a.Open(nil, nonce, chunk, []byte{1}); err == nil {
			_, err = w.Write(plain)
			return err
		}
		plain, err := a.Open(nil, nonce, chunk, []byte{0})
		if err != nil {
			return errors.New("the sealed stream does not open")
		}
		if _, err := w.Write(plain); err != nil {
			return err
		}
	}
}
