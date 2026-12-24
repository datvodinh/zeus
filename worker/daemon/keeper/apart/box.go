package apart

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
)

// Box is where a process that was started apart lives: a folder with what it keeps, and with what any daemon needs to
// find it again and to end it. Nothing that is written down of a box is secret.
type Box struct {
	ID      string    `json:"id"`
	Socket  string    `json:"socket"`
	Boot    string    `json:"boot"`
	Version string    `json:"version"`
	Made    time.Time `json:"made"`

	dir string
}

const (
	boxFile  = "box.json"
	markFile = "keeper.json" // there until the process has ended everything itself
	lockFile = "lock"        // held while it lives
	logFile  = "log"
)

// NewBox makes the folder of one under root. Save writes down what it is.
func NewBox(root string) (Box, error) {
	b := Box{ID: ids.New("b"), Boot: Boot(), Version: common.Version, Made: time.Now()}
	b.dir = filepath.Join(root, b.ID)
	if b.Socket = b.path("sock"); len(b.Socket) > 100 {
		// There is no room for more in the address of a socket.
		b.Socket = filepath.Join(os.TempDir(), "ak-"+b.ID+".sock")
	}
	return b, os.MkdirAll(b.dir, 0o700)
}

// Save writes down whatever has the box in it, for Load.
func (b *Box) Save(whole any) error { return writeJSON(b.path(boxFile), whole) }

// Load reads what is written down in a folder into whatever has this box in it.
func (b *Box) Load(dir string, whole any) error {
	b.dir = dir
	raw, err := os.ReadFile(b.path(boxFile))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, whole)
}

// Folders are those of all boxes under root, also those whose process is gone or that nothing is written down of.
func Folders(root string) (dirs []string, err error) {
	es, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	for _, e := range es {
		dirs = append(dirs, filepath.Join(root, e.Name()))
	}
	return dirs, err
}

func (b *Box) path(name string) string { return filepath.Join(b.dir, name) }

// Dir is its folder.
func (b *Box) Dir() string { return b.dir }

// Start starts its process. argv is the command up to the folder. After an error nothing of the box is left.
func (b *Box) Start(ctx context.Context, argv []string) error {
	out, err := os.OpenFile(b.path(logFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return errors.Join(err, b.Remove())
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err = Start(ctx, b.ID, append(slices.Clip(argv), b.dir), out, b.Answers)
	_ = out.Close() // Windows deletes no file that is open
	if err != nil {
		err = fmt.Errorf("%w\n%s", err, b.Said())
		b.kill()
		_ = b.Remove()
	}
	return err
}

// Said is the last that its process printed.
func (b *Box) Said() string {
	said, _ := os.ReadFile(b.path(logFile))
	return string(said[max(0, len(said)-1000):])
}

// Take has the box for this process, which can be ended with mark from now on. What is returned listens at its socket.
// leave says that nothing is left to end.
func (b *Box) Take(mark *Mark) (l net.Listener, leave func(), err error) {
	lock, err := b.lock()
	if err != nil {
		return nil, nil, err
	}
	leave = func() {
		_ = os.Remove(b.path(markFile))
		_ = lock.Close()
	}
	if err = b.Mark(mark); err == nil {
		if l, err = net.Listen("unix", b.Socket); err == nil {
			err = os.Chmod(b.Socket, 0o600)
		}
	}
	if err != nil {
		leave()
	}
	return l, leave, err
}

// Mark writes down what a daemon needs to end the process with all that it has started.
func (b *Box) Mark(m *Mark) error { return writeJSON(b.path(markFile), m) }

// lock takes the box for a process. A daemon that looks whether somebody has it does so for a moment.
func (b *Box) lock() (*os.File, error) {
	for range 50 {
		if f, err := Lock(b.path(lockFile)); f != nil || err != nil {
			return f, err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil, errors.New("another process has the box")
}

// There says that the box was not removed. The process of one that was has nobody to work for.
func (b *Box) There() bool {
	_, err := os.Stat(b.path(boxFile))
	return !errors.Is(err, fs.ErrNotExist)
}

// Alive says that its process lives. For some milliseconds it may still say so of one that is gone.
func (b *Box) Alive() bool {
	f, err := Lock(b.path(lockFile))
	if f != nil {
		_ = f.Close()
	}
	return f == nil && err == nil
}

// Answers says that its process listens.
func (b *Box) Answers() bool {
	c, err := net.Dial("unix", b.Socket)
	if err == nil {
		_ = c.Close()
	}
	return err == nil
}

// End tells its process to end, with a line of its own. wait returns when it has ended. One that does not in time is ended
// by force, with everything that it has started.
func (b *Box) End(line any, in time.Duration) (wait func()) {
	var c net.Conn
	if b.Alive() {
		if c, _ = net.Dial("unix", b.Socket); c != nil {
			_ = c.SetDeadline(time.Now().Add(time.Second))
			_ = json.NewEncoder(c).Encode(line)
		}
	}
	return func() {
		if c != nil {
			defer func() { _ = c.Close() }() // only now, so that who told it can be looked at
		}
		for end := time.Now().Add(in); b.Alive() && time.Now().Before(end); {
			time.Sleep(10 * time.Millisecond)
		}
		b.kill()
	}
}

func (b *Box) kill() {
	var m Mark
	raw, err := os.ReadFile(b.path(markFile))
	if err != nil || json.Unmarshal(raw, &m) != nil || b.Boot != Boot() {
		return
	}
	m.End(b.ID)
	_ = os.Remove(b.path(markFile))
}

// Remove deletes the box, whose process is gone. One that only just starts may still write to it, until it sees that it
// has no box.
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

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
