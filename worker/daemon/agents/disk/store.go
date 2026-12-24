// Package disk is the file with the journals of the agents that are on this computer, or were until lately. What it has
// written is still there after a power cut.
package disk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"modernc.org/sqlite"
	lib "modernc.org/sqlite/lib"

	"example.com/app/worker/daemon/keeper/apart"
)

// Every daemon that knows a file can read it: columns are only ever added, and each says what it is without a value.
const schema = `
CREATE TABLE IF NOT EXISTS stays (
	agent TEXT PRIMARY KEY, project TEXT NOT NULL, run TEXT NOT NULL, assigned BLOB NOT NULL, place BLOB,
	accepted INTEGER NOT NULL DEFAULT 0, over INTEGER NOT NULL DEFAULT 0, stored INTEGER NOT NULL DEFAULT 0, at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS lines (agent TEXT NOT NULL, n INTEGER NOT NULL, line BLOB NOT NULL, PRIMARY KEY (agent, n));
CREATE TABLE IF NOT EXISTS shots (agent TEXT NOT NULL, n INTEGER NOT NULL, shot BLOB NOT NULL, PRIMARY KEY (agent, n));`

// later are the columns of stays that a file of an earlier daemon does not have.
var later = map[string]string{"saved": "INTEGER NOT NULL DEFAULT 0"}

// Store is that file. One daemon at a time has it.
type Store struct {
	db   *sql.DB
	lock *os.File

	mu     sync.Mutex
	next   []*write
	closed bool
	news   chan struct{}
	over   chan struct{}
}

// write is a change that waits for the disk.
type write struct {
	do   func(*sql.Tx) error
	done chan error
}

// ErrClosed: this daemon does not have the file any more.
var ErrClosed = errors.New("the journals are closed")

// Open waits until no other daemon has the file. One that cannot be read is put aside: the project side has the journals
// too.
func Open(ctx context.Context, path string, log *slog.Logger) (*Store, error) {
	return openWith(ctx, path, log, "full")
}

// openWith is Open. Tests do without the wait for the disk.
func openWith(ctx context.Context, path string, log *slog.Logger, sync string) (*Store, error) {
	lock, err := take(ctx, path+".lock", log)
	if err != nil {
		return nil, err
	}
	s, err := open(path, sync)
	if broken(err) {
		log.Error("the agents' journals cannot be read, so they are put aside", "err", err)
		if err = aside(path); err == nil {
			s, err = open(path, sync)
		}
	}
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	s.lock = lock
	go s.write()
	return s, nil
}

func take(ctx context.Context, path string, log *slog.Logger) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	for said := false; ; said = true {
		if f, err := apart.Lock(path); f != nil || err != nil {
			return f, err
		}
		if !said {
			log.Warn("another daemon has the agents of this computer")
		}
		select {
		case <-time.After(200 * time.Millisecond):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func open(path, sync string) (*Store, error) {
	// SQLite gives the files beside it the rights that this one has.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	_ = f.Close()
	if err != nil {
		return nil, err
	}
	dsn := path + "?_busy_timeout=5000&_journal_mode=wal&_txlock=immediate&_pragma=synchronous(" + sync + ")" +
		"&_pragma=fullfsync(1)&_pragma=checkpoint_fullfsync(1)"
	if info.Size() == 0 {
		// Whether it gets smaller again is settled before there is anything in it.
		first, err := sql.Open("sqlite", dsn+"&_auto_vacuum=incremental")
		if err == nil {
			err = errors.Join(first.Ping(), first.Close())
		}
		if err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	s := &Store{db: db, news: make(chan struct{}, 1), over: make(chan struct{})}
	if _, err = db.Exec(schema); err == nil {
		err = s.extend()
	}
	if err == nil {
		err = s.read()
	}
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) extend() error {
	for name, kind := range later {
		var has bool
		err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM pragma_table_info('stays') WHERE name = ?)`, name).Scan(&has)
		if err == nil && !has {
			_, err = s.db.Exec(`ALTER TABLE stays ADD COLUMN ` + name + ` ` + kind)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// read says whether everything can be read that the next daemon goes on with.
func (s *Store) read() error {
	all, err := s.Stays()
	for k := range all {
		if _, lerr := s.Agent(all[k].Agent).Lines(0, 0); lerr != nil {
			return lerr
		}
	}
	return err
}

var errGarbled = errors.New("a line is garbled")

func broken(err error) bool {
	if e, ok := errors.AsType[*sqlite.Error](err); ok {
		return e.Code()&0xff == lib.SQLITE_CORRUPT || e.Code()&0xff == lib.SQLITE_NOTADB
	}
	return errors.Is(err, errGarbled)
}

// aside keeps the last file that could not be read, for whoever wants to know why.
func aside(path string) error {
	for _, end := range []string{"", "-wal"} {
		if err := os.Rename(path+end, path+".broken"+end); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	_ = os.Remove(path + "-shm")
	return nil
}

// Close returns when everything is written. The next daemon can have the file then.
func (s *Store) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.mu.Unlock()
	s.wake()
	<-s.over
	_ = s.db.Close()
	_ = s.lock.Close()
}

func (s *Store) wake() {
	select {
	case s.news <- struct{}{}:
	default:
	}
}

// put has a change written, after those before it. The channel says when it is on the disk.
func (s *Store) put(do func(*sql.Tx) error) <-chan error {
	w := &write{do, make(chan error, 1)}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		w.done <- ErrClosed
		return w.done
	}
	s.next = append(s.next, w)
	s.wake()
	return w.done
}

// write commits what all agents have for it at once: a disk takes as long for one as for many.
func (s *Store) write() {
	defer close(s.over)
	for range s.news {
		s.mu.Lock()
		all, closed := s.next, s.closed
		s.next = nil
		s.mu.Unlock()
		if err := s.commit(all...); err == nil || len(all) == 1 {
			for _, w := range all {
				w.done <- err
			}
		} else {
			// What is wrong with one is not the fault of the others.
			for _, w := range all {
				w.done <- s.commit(w)
			}
		}
		if closed {
			return
		}
	}
}

func (s *Store) commit(all ...*write) error {
	if len(all) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, w := range all {
		if err := w.do(tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Stay is an agent's last time on this computer, and what the next daemon needs to go on with it.
type Stay struct {
	Agent, Project, Run string
	// Assigned is what it came with, and Place what was made ready for it here, nil until that is done.
	Assigned, Place []byte
	// Accepted: the project side knows that its program runs.
	Accepted bool
}

// Stays are those that are not over.
func (s *Store) Stays() (all []Stay, err error) { return s.stays(`ORDER BY at`) }

func (s *Store) stays(which string, args ...any) (all []Stay, err error) {
	rows, err := s.db.Query(`SELECT agent, project, run, assigned, place, accepted FROM stays WHERE NOT over `+which, args...) //nolint:gosec // it is a constant of this package
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var y Stay
		if err := rows.Scan(&y.Agent, &y.Project, &y.Run, &y.Assigned, &y.Place, &y.Accepted); err != nil {
			return nil, err
		}
		all = append(all, y)
	}
	return all, rows.Err()
}

// Has says that an agent's journal is here, also after its stay.
func (s *Store) Has(agent string) (yes bool, err error) {
	err = s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM stays WHERE agent = ?)`, agent).Scan(&yes)
	return yes, err
}

// Forget deletes the journals of a project.
func (s *Store) Forget(project string) error { return s.forget(`project = ?`, project) }

// Sweep deletes those of agents that have not been here since a time. One that comes back gets its journal from the
// project side.
func (s *Store) Sweep(before time.Time) error { return s.forget(`over AND at < ?`, before.UnixMilli()) }

func (s *Store) forget(which string, arg any) error {
	err := <-s.put(func(tx *sql.Tx) error {
		for _, from := range []string{"lines", "shots", "stays"} {
			if _, err := tx.Exec(fmt.Sprintf(`DELETE FROM %s WHERE agent IN (SELECT agent FROM stays WHERE %s)`, from, which), arg); err != nil { //nolint:gosec // both are constants of this file
				return err
			}
		}
		return nil
	})
	if err == nil {
		_, err = s.db.Exec(`PRAGMA incremental_vacuum`)
	}
	return err
}
