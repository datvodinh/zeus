// Package grants keeps secret values in the broker while a computer that holds a project hands them out.
// That computer decides which run gets which secret, and never reads one: what it is given is a stand-in, a random
// name for the value, and the broker puts the value in its place only on the way to the computer the grant names.
package grants

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// mark starts every stand-in.
const mark = "stand-in:"

// life is how long a stand-in can be swapped for its value.
const life = 5 * time.Minute

// held is one value and who may have it.
type held struct {
	// value is what the broker uses for host at GitHub, and out what leaves it for machine: the same value, but for a
	// GitHub token, which leaves only as one that reads.
	value, out string
	// host is the computer that asked for it, and machine the one it granted it to ("" for none: the value then
	// never leaves the broker, which uses it for that computer at GitHub).
	host, machine string
	until         time.Time
}

// Book is the values standing by.
type Book struct {
	mu   sync.Mutex
	held map[string]held
}

// New is an empty book.
func New() *Book { return &Book{held: map[string]held{}} }

// Stand keeps value for machine and returns its stand-in, for host to pass on. An empty value has none.
func (b *Book) Stand(host, machine, value string) string {
	return b.StandOut(host, machine, value, value)
}

// StandOut is Stand for a value the broker uses for host as it is, and puts out to machine as out ("" for nothing).
func (b *Book) StandOut(host, machine, value, out string) string {
	if value == "" {
		return ""
	}
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	name := mark + hex.EncodeToString(raw)
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()
	for k, h := range b.held {
		if now.After(h.until) {
			delete(b.held, k)
		}
	}
	b.held[name] = held{value: value, out: out, host: host, machine: machine, until: now.Add(life)}
	return name
}

// Token is the value host may have the broker use on its behalf: s itself when it is no stand-in, the value of one
// host was given, and nothing for any other.
func (b *Book) Token(host, s string) string {
	if !strings.HasPrefix(s, mark) {
		return s
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	h, ok := b.held[s]
	if !ok || h.host != host || time.Now().After(h.until) {
		return ""
	}
	return h.value
}

// value is what a stand-in from host is worth on its way to machine.
func (b *Book) value(host, machine, s string) (string, bool) {
	if !strings.HasPrefix(s, mark) {
		return s, true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	h, ok := b.held[s]
	if !ok || h.host != host || h.machine == "" || h.machine != machine || h.out == "" || time.Now().After(h.until) {
		return "", false
	}
	return h.out, true
}

// Fill puts the values in a response host sends to machine, where host left stand-ins it granted to that machine.
// A stand-in that is not machine's is dropped, never passed on.
func (b *Book) Fill(host, machine string, res *pb.Response) {
	if l := res.GetLease(); l != nil {
		for k, v := range l.Env {
			if got, ok := b.value(host, machine, v); ok {
				l.Env[k] = got
			} else {
				delete(l.Env, k)
			}
		}
	}
	if c := res.GetGitCredential(); c != nil {
		if got, ok := b.value(host, machine, c.Password); ok {
			c.Password = got
		} else {
			c.Username, c.Password = "", ""
		}
	}
}
