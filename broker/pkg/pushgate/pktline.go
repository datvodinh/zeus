package pushgate

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// command is one ref update a push asks for.
type command struct {
	Old, New, Ref string
}

// zeroID is git's object id for "no object": a command with it as New deletes its ref.
const zeroID = "0000000000000000000000000000000000000000"

// errSigned is a push with a certificate, which the gate does not check and so does not pass.
var errSigned = errors.New("a signed push cannot pass the broker's gate: push without --signed")

// pkt reads one pkt-line: its payload, and flush for the flush packet that ends a section.
func pkt(r *bufio.Reader, read *bytes.Buffer) (payload []byte, flush bool, err error) {
	head := make([]byte, 4)
	if _, err := io.ReadFull(r, head); err != nil {
		return nil, false, fmt.Errorf("the push ends early: %w", err)
	}
	read.Write(head)
	n, err := strconv.ParseUint(string(head), 16, 16)
	if err != nil {
		return nil, false, fmt.Errorf("not a pkt-line: %q", head)
	}
	if n == 0 {
		return nil, true, nil
	}
	if n < 4 {
		return nil, false, fmt.Errorf("a pkt-line of length %d", n)
	}
	payload = make([]byte, n-4)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, false, fmt.Errorf("the push ends early: %w", err)
	}
	read.Write(payload)
	return payload, false, nil
}

// readCommands reads a receive-pack request up to the end of its commands: the updates, the capabilities the client
// asked for, and every byte read, which the request carries on to GitHub ahead of the rest.
func readCommands(r *bufio.Reader) (cmds []command, caps []string, read []byte, err error) {
	var buf bytes.Buffer
	for {
		payload, flush, err := pkt(r, &buf)
		if err != nil {
			return nil, nil, buf.Bytes(), err
		}
		if flush {
			return cmds, caps, buf.Bytes(), nil
		}
		line, more, found := strings.Cut(strings.TrimSuffix(string(payload), "\n"), "\x00")
		if found && caps == nil {
			caps = strings.Fields(more)
		}
		switch {
		case strings.HasPrefix(line, "shallow "):
			continue
		case strings.HasPrefix(line, "push-cert"):
			return nil, nil, buf.Bytes(), errSigned
		}
		f := strings.Fields(line)
		if len(f) != 3 || len(f[0]) != len(f[1]) || !strings.HasPrefix(f[2], "refs/") {
			return nil, nil, buf.Bytes(), fmt.Errorf("not a ref update: %q", line)
		}
		cmds = append(cmds, command{Old: f[0], New: f[1], Ref: f[2]})
	}
}

// line is one pkt-line holding s.
func line(s string) []byte { return fmt.Appendf(nil, "%04x%s", len(s)+4, s) }

// sideBandMax is the most a side-band-64k packet carries, its band byte left out; the older side-band carries 995.
const (
	sideBandMax    = 65515
	sideBandOldMax = 995
)

// report is a receive-pack result that refuses every command with why, in the form the client asked for: report-status
// lines, inside side-band 1 when it asked for a side band.
func report(caps []string, cmds []command, why func(command) string) []byte {
	var inner bytes.Buffer
	inner.Write(line("unpack ok\n"))
	for _, c := range cmds {
		inner.Write(line("ng " + c.Ref + " " + why(c) + "\n"))
	}
	inner.WriteString("0000")
	most := sideBandMax
	switch {
	case slices.Contains(caps, "side-band-64k"):
	case slices.Contains(caps, "side-band"):
		most = sideBandOldMax
	default:
		return inner.Bytes()
	}
	var out bytes.Buffer
	b := inner.Bytes()
	for len(b) > 0 {
		n := min(len(b), most)
		out.Write(line("\x01" + string(b[:n])))
		b = b[n:]
	}
	out.WriteString("0000")
	return out.Bytes()
}
