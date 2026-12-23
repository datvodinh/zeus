package keeper

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
)

// piece is about how many bytes of records one file holds.
const piece = 1 << 20

// records is what happened in a box, on its disk: a line of JSON for each, in files named by the number of the first
// one in them. The keeper sends from there, and a daemon reads there what a keeper that is gone has left.
type records struct {
	dir   string
	made  time.Time
	piece int64

	mu     sync.Mutex
	n      uint64     // the last one
	rest   [][]byte   // the last ones, which the disk did not take yet
	firsts []uint64   // the first one in each file
	files  []*os.File // that are open: the last one is written to
	size   int64      // of that one
	had    uint64     // the journal has those
	dirty  bool
	more   chan struct{} // closed when there is something new in the files
}

type record struct {
	N       uint64          `json:"n"`
	Ms      int64           `json:"ms"`
	Program string          `json:"program,omitempty"`
	Event   json.RawMessage `json:"event,omitempty"`
	Usage   json.RawMessage `json:"usage,omitempty"`
	Session string          `json:"session,omitempty"`
	Took    string          `json:"took,omitempty"`
	Call    *agent.Call     `json:"call,omitempty"`
	Ask     string          `json:"ask,omitempty"`
	Asked   string          `json:"asked,omitempty"`
	Did     string          `json:"did,omitempty"`
	Ended   bool            `json:"ended,omitempty"`
	Err     string          `json:"err,omitempty"`
}

func encode(r *agent.Record) []byte {
	w := record{N: r.N, Ms: r.Ms, Program: r.Program, Session: r.Session, Took: r.Took, Call: r.Call, Ask: r.Ask, Asked: r.Asked, Did: r.Did, Ended: r.Ended, Err: r.Err}
	if r.Event != nil {
		w.Event = pack(r.Event)
	}
	if r.Usage != nil {
		w.Usage = pack(r.Usage)
	}
	b, _ := json.Marshal(w)
	return append(b, '\n')
}

func decode(b []byte) (*agent.Record, error) {
	var w record
	if err := json.Unmarshal(b, &w); err != nil {
		return nil, err
	}
	r := &agent.Record{N: w.N, Ms: w.Ms, Program: w.Program, Session: w.Session, Took: w.Took, Call: w.Call, Ask: w.Ask, Asked: w.Asked, Did: w.Did, Ended: w.Ended, Err: w.Err}
	if len(w.Event) > 0 {
		r.Event = &pb.StreamEvent{}
		if err := unpack(w.Event, r.Event); err != nil {
			return nil, err
		}
	}
	if len(w.Usage) > 0 {
		r.Usage = &pb.Usage{}
		return r, unpack(w.Usage, r.Usage)
	}
	return r, nil
}

func newRecords(dir string) *records {
	return &records{dir: dir, made: time.Now(), piece: piece, more: make(chan struct{})}
}

// add writes a record down and returns its number. What the disk does not take, because it is full, is written later.
func (l *records) add(r *agent.Record) uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n++
	r.N, r.Ms = l.n, time.Since(l.made).Milliseconds()
	l.rest = append(l.rest, encode(r))
	l.write()
	return l.n
}

func (l *records) write() {
	some := false
	for len(l.rest) > 0 && l.put(l.n+1-uint64(len(l.rest)), l.rest[0]) == nil {
		l.rest = l.rest[1:]
		some = true
	}
	if some {
		l.dirty = true
		close(l.more)
		l.more = make(chan struct{})
	}
}

func (l *records) put(n uint64, b []byte) error {
	if len(l.files) == 0 || l.size > l.piece {
		f, err := os.OpenFile(filepath.Join(l.dir, name(n)), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		l.files, l.firsts, l.size = append(l.files, f), append(l.firsts, n), 0
	}
	// A line that is only half there is written again over itself.
	if _, err := l.files[len(l.files)-1].WriteAt(b, l.size); err != nil {
		return err
	}
	l.size += int64(len(b))
	return nil
}

func name(first uint64) string { return fmt.Sprintf("%020d", first) }

// last is the number of the last record, and a channel that is closed when there is something new to read.
func (l *records) last() (uint64, <-chan struct{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n, l.more
}

// room waits while the disk is full: whoever makes the records has to wait too.
func (l *records) room(over <-chan struct{}) {
	for {
		l.mu.Lock()
		full, more := len(l.rest) > 0, l.more
		l.mu.Unlock()
		if !full {
			return
		}
		select {
		case <-more:
		case <-over:
			return
		}
	}
}

// tick comes each second. What the journal does not have yet is put on the disk itself, for a power cut.
func (l *records) tick() {
	l.mu.Lock()
	l.write()
	files := slices.Clone(l.files)
	if len(files) > 0 {
		l.files = l.files[len(l.files)-1:]
	}
	sync := l.dirty && l.had < l.n
	l.dirty = l.dirty && !sync
	l.mu.Unlock()
	for k, f := range files {
		if sync {
			_ = f.Sync()
		}
		if k < len(files)-1 {
			_ = f.Close()
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.drop()
}

// have says that the journal has the records up to n. Files that nobody needs any more go.
func (l *records) have(n uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.had = n
	l.drop()
}

// drop deletes them, and leaves for later what cannot be deleted now: on Windows a file that somebody reads.
func (l *records) drop() {
	for len(l.firsts) > 1 && l.firsts[1] <= l.had+1 && os.Remove(filepath.Join(l.dir, name(l.firsts[0]))) == nil {
		l.firsts = l.firsts[1:]
	}
}

func (l *records) close() {
	l.tick()
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, f := range l.files {
		_ = f.Close()
	}
}

func pieces(dir string) (firsts []uint64, err error) {
	es, err := os.ReadDir(dir)
	for _, e := range es {
		if n, err := strconv.ParseUint(e.Name(), 10, 64); err == nil {
			firsts = append(firsts, n)
		}
	}
	slices.Sort(firsts)
	return firsts, err
}

// ErrGap: there are records that the journal does not have and the box does not have any more. It cannot be gone on with.
var ErrGap = errors.New("records of the box are missing")

// reader reads the records of a box in order, also while they are written.
type reader struct {
	dir   string
	n     uint64 // the last one that was read
	f     *os.File
	first uint64 // the number of the first one in that file
	whole bool   // nothing is written to it any more
	r     *bufio.Reader
	rest  []byte // of a line that is not whole yet
}

// next is the line of the next record, or nil while there is none.
func (r *reader) next() ([]byte, error) {
	for {
		if r.f == nil {
			if ok, err := r.open(); !ok || err != nil {
				return nil, err
			}
		}
		b, err := r.r.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		r.rest = append(r.rest, b...)
		if err != nil {
			firsts, err := pieces(r.dir)
			if err != nil || len(firsts) == 0 || firsts[len(firsts)-1] <= r.first {
				return nil, err
			}
			// There is a newer file, so this one is read to its end once more, and then the other.
			if r.whole {
				r.close()
			}
			r.whole = true
			continue
		}
		b, r.rest = r.rest, nil
		var at struct {
			N uint64 `json:"n"`
		}
		switch err := json.Unmarshal(b, &at); {
		case err != nil:
			return nil, fmt.Errorf("the record after %d: %w", r.n, err)
		case at.N <= r.n:
			continue
		case at.N != r.n+1:
			return nil, ErrGap
		}
		r.n = at.N
		return b, nil
	}
}

// open finds the file with the next record. When that is the one it comes from, the record is nowhere.
func (r *reader) open() (bool, error) {
	firsts, err := pieces(r.dir)
	if err != nil || len(firsts) == 0 {
		return false, err
	}
	first := firsts[0]
	for _, f := range firsts {
		if f <= r.n+1 {
			first = f
		}
	}
	if first == r.first {
		return false, ErrGap
	}
	if r.f, err = os.Open(filepath.Join(r.dir, name(first))); err != nil {
		return false, err
	}
	r.r, r.rest, r.first, r.whole = bufio.NewReaderSize(r.f, 64<<10), nil, first, false
	return true, nil
}

func (r *reader) close() {
	if r.f != nil {
		_ = r.f.Close()
		r.f = nil
	}
}
