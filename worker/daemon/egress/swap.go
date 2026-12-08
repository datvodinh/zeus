package egress

import (
	"bytes"
	"crypto/rand"
	"io"
	"regexp"
	"strings"
)

// Connector is a leased connection as the proxy holds it: the hosts its values may go to, and each stand-in the run
// holds with the value it stands for.
type Connector struct {
	Hosts []string
	// Values maps a stand-in to its value.
	Values map[string]string
}

// minEcho is the shortest value the proxy puts back as its stand-in in a response; a shorter one would match too
// much that is not it.
const minEcho = 8

// prefixPattern is a key's leading words that say what kind of key it is (sk_test_, ghp_, xoxb-): kept in a stand-in
// so an SDK that checks the prefix accepts it.
var prefixPattern = regexp.MustCompile(`^([a-z]+[_-])+`)

const standAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// StandIn is a new stand-in for value: its kind prefix, when it has one, then random letters and digits, at least
// as long as the value and never shorter than 24. It tells nothing of the value but that prefix.
func StandIn(value string) string {
	prefix := ""
	if len(value) >= 24 {
		head := value[:12]
		if m := prefixPattern.FindString(head); m != "" {
			prefix = m
		}
	}
	n := max(len(value)-len(prefix), 24)
	raw := make([]byte, n)
	_, _ = rand.Read(raw)
	for i, b := range raw {
		raw[i] = standAlphabet[int(b)%len(standAlphabet)]
	}
	return prefix + string(raw)
}

// hostMatches says whether host is pattern, or under it when pattern is *.domain.
func hostMatches(pattern, host string) bool {
	if rest, ok := strings.CutPrefix(pattern, "*"); ok {
		return strings.HasSuffix(host, rest) && len(host) > len(rest)
	}
	return host == pattern
}

func bindsHost(c Connector, host string) bool {
	for _, h := range c.Hosts {
		if hostMatches(strings.ToLower(h), host) {
			return true
		}
	}
	return false
}

type pair struct{ old, with []byte }

// replacer swaps each of a set of byte strings for another.
type replacer struct {
	pairs   []pair
	longest int
}

func (r *replacer) add(old, with string) {
	r.pairs = append(r.pairs, pair{[]byte(old), []byte(with)})
	r.longest = max(r.longest, len(old))
}

func (r *replacer) bytes(b []byte) []byte {
	for _, p := range r.pairs {
		b = bytes.ReplaceAll(b, p.old, p.with)
	}
	return b
}

func (r *replacer) str(s string) string { return string(r.bytes([]byte(s))) }

// reader swaps as src streams: it holds back the last bytes of what it read, since they may start a match.
func (r *replacer) reader(src io.Reader) io.Reader {
	if len(r.pairs) == 0 {
		return src
	}
	return &swapReader{src: src, r: r, buf: make([]byte, 32<<10)}
}

type swapReader struct {
	src            io.Reader
	r              *replacer
	buf, pend, out []byte
	err            error
}

func (s *swapReader) Read(p []byte) (int, error) {
	for len(s.out) == 0 {
		if s.err != nil {
			if len(s.pend) == 0 {
				return 0, s.err
			}
			s.out, s.pend = s.r.bytes(s.pend), nil
			break
		}
		n, err := s.src.Read(s.buf)
		s.pend = append(s.pend, s.buf[:n]...)
		s.err = err
		if err != nil {
			continue
		}
		s.pend = s.r.bytes(s.pend)
		cut := max(len(s.pend)-(s.r.longest-1), 0)
		s.out = append(s.out[:0], s.pend[:cut]...)
		s.pend = append([]byte(nil), s.pend[cut:]...)
	}
	n := copy(p, s.out)
	s.out = s.out[n:]
	return n, nil
}

// swapsFor are the swaps for a request to host: stand-in to value on the way out, value to stand-in on the way back.
// Only connectors that name host take part.
func (p *Proxy) swapsFor(host string) (out, back *replacer) {
	out, back = &replacer{}, &replacer{}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.conns {
		if !bindsHost(c, host) {
			continue
		}
		for stand, value := range c.Values {
			out.add(stand, value)
			if len(value) >= minEcho {
				back.add(value, stand)
			}
		}
	}
	return out, back
}

// bound says whether a connector of the run names host: only then does the proxy end TLS for it.
func (p *Proxy) bound(host string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ca == nil {
		return false
	}
	for _, c := range p.conns {
		if bindsHost(c, host) {
			return true
		}
	}
	return false
}
