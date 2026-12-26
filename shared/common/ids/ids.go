// Package ids makes short, sortable, prefixed ids (th_..., r_..., m_...).
package ids

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"strings"
	"time"
)

var enc = base32.NewEncoding("0123456789abcdefghjkmnpqrstvwxyz").WithPadding(base32.NoPadding)

// New returns prefix + "_" + 16 chars: 6 bytes of time, 4 random bytes.
func New(prefix string) string {
	var b [10]byte
	binary.BigEndian.PutUint64(b[:8], uint64(time.Now().UnixMilli())<<16)
	_, _ = rand.Read(b[6:])
	return prefix + "_" + strings.ToLower(enc.EncodeToString(b[:]))
}

// Of returns the one id that these names make, of the same form.
func Of(prefix string, names ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(names, "\x00")))
	return prefix + "_" + strings.ToLower(enc.EncodeToString(sum[:10]))
}

// Token returns n random bytes, base32, for codes and secrets.
func Token(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return strings.ToLower(enc.EncodeToString(b))
}
