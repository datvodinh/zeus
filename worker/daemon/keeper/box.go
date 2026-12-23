package keeper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"example.com/app/shared/common"
	"example.com/app/shared/common/ids"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/keeper/apart"
)

// Box is where a keeper lives: a folder with its records, and what any daemon needs to go on with it. Nothing in it is
// secret.
type Box struct {
	ID string `json:"id"`
	// Agent and Stay say whose it is.
	Agent   string    `json:"agent"`
	Stay    string    `json:"stay"`
	Socket  string    `json:"socket"`
	Boot    string    `json:"boot"`
	Version string    `json:"version"`
	Made    time.Time `json:"made"`

	dir string
}

const (
	boxFile  = "box.json"
	markFile = "keeper.json" // there until the keeper has ended everything itself
	lockFile = "lock"        // held while it lives
	logFile  = "log"
)

// ErrGone: the keeper is over. What it wrote down is still there.
var ErrGone = errors.New("the keeper is gone")

// Make starts a keeper apart from this daemon, with a box of its own under root. argv is its command up to the folder.
func Make(ctx context.Context, root, owner, stay string, argv ...string) (*Box, error) {
	b, err := create(root, owner, stay)
	if err != nil {
		return nil, err
	}
	out, err := os.OpenFile(b.path(logFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, errors.Join(err, b.Remove())
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err = apart.Start(ctx, b.ID, append(slices.Clip(argv), b.dir), out, b.answers)
	_ = out.Close() // Windows deletes no file that is open
	if err != nil {
		said, _ := os.ReadFile(b.path(logFile))
		b.End()
		_ = b.Remove()
		return nil, fmt.Errorf("start a keeper: %w\n%s", err, said[max(0, len(said)-1000):])
	}
	return b, nil
}

func create(root, owner, stay string) (*Box, error) {
	b := &Box{ID: ids.New("b"), Agent: owner, Stay: stay, Boot: apart.Boot(), Version: common.Version, Made: time.Now()}
	b.dir = filepath.Join(root, b.ID)
	if b.Socket = b.path("sock"); len(b.Socket) > 100 {
		// There is no room for more in the address of a socket.
		b.Socket = filepath.Join(os.TempDir(), "ak-"+b.ID+".sock")
	}
	if err := os.MkdirAll(b.dir, 0o700); err != nil {
		return nil, err
	}
	return b, writeJSON(b.path(boxFile), b)
}

func open(dir string) (*Box, error) {
	raw, err := os.ReadFile(filepath.Join(dir, boxFile))
	if err != nil {
		return nil, err
	}
	b := &Box{}
	err = json.Unmarshal(raw, b)
	b.dir = dir
	return b, err
}

// Boxes are all that are under root, also those whose keeper is gone.
func Boxes(root string) (all []*Box, err error) {
	es, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	for _, e := range es {
		b, berr := open(filepath.Join(root, e.Name()))
		if berr != nil {
			// A daemon that ended while it made one.
			b = &Box{dir: filepath.Join(root, e.Name())}
		}
		all = append(all, b)
	}
	return all, err
}

func (b *Box) path(name string) string { return filepath.Join(b.dir, name) }

// lock takes the box for a keeper. A daemon that looks whether somebody has it does so for a moment.
func (b *Box) lock() (*os.File, error) {
	for range 50 {
		if f, err := apart.Lock(b.path(lockFile)); f != nil || err != nil {
			return f, err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil, errors.New("the box has a keeper")
}

// Alive says that its keeper lives. For some milliseconds it may still say so of one that is gone.
func (b *Box) Alive() bool {
	f, err := apart.Lock(b.path(lockFile))
	if f != nil {
		_ = f.Close()
	}
	return f == nil && err == nil
}

func (b *Box) answers() bool {
	c, err := net.Dial("unix", b.Socket)
	if err == nil {
		_ = c.Close()
	}
	return err == nil
}

// Rest hears the records after one from the box of a keeper that is gone, up to the last that is whole.
func (b *Box) Rest(after uint64, hear func(*agent.Record) error) error {
	r := &reader{dir: b.dir, n: after}
	defer r.close()
	for {
		line, err := r.next()
		if line == nil || err != nil {
			if err != nil && !errors.Is(err, ErrGap) {
				// A power cut leaves anything in the last lines.
				err = nil
			}
			return err
		}
		rec, err := decode(line)
		if err != nil {
			return nil // as above
		}
		if err := hear(rec); err != nil {
			return err
		}
	}
}

// End ends the keeper, which ends its program first and writes that down. One that does not is ended with everything it
// has started.
func (b *Box) End() {
	if b.Alive() {
		if c, err := net.Dial("unix", b.Socket); err == nil {
			_ = c.SetDeadline(time.Now().Add(time.Second))
			_ = json.NewEncoder(c).Encode(&told{Order: &agent.Order{ID: "end:" + b.ID, Do: agent.Shut}})
			defer func() { _ = c.Close() }()
		}
		for end := time.Now().Add(8 * time.Second); b.Alive() && time.Now().Before(end); {
			time.Sleep(10 * time.Millisecond)
		}
	}
	var m apart.Mark
	raw, err := os.ReadFile(b.path(markFile))
	if err != nil || json.Unmarshal(raw, &m) != nil || b.Boot != apart.Boot() {
		return
	}
	m.End(b.ID)
	_ = os.Remove(b.path(markFile))
}

// Remove deletes the box, whose keeper is gone and whose records are in the journal. A keeper that only just starts may
// still write to it, until it sees that it has no box.
func (b *Box) Remove() (err error) {
	if b.Socket != "" && !strings.HasPrefix(b.Socket, b.dir) {
		_ = os.Remove(b.Socket)
	}
	for range 40 {
		if err = os.RemoveAll(b.dir); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return err
}
