// Package pieces reads what comes in pieces of one size, and tells its end from a break.
package pieces

import (
	"errors"
	"io"
)

// Next fills piece from r. over says that r ended in it. An error is that r broke off: io.ReadFull says the same of a short
// last piece as an upload does whose connection broke, so one that is cut short would count as whole.
func Next(r io.Reader, piece []byte) (n int, over bool, err error) {
	for n < len(piece) && err == nil {
		var k int
		k, err = r.Read(piece[n:])
		n += k
	}
	if errors.Is(err, io.EOF) {
		return n, true, nil
	}
	return n, false, err
}
