package disk

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
)

// Disk is one agent's part of the file (agent.Disk). One goroutine at a time uses it.
type Disk struct {
	s      *Store
	agent  string
	there  *there
	begins *Stay
}

// there is what the project side has: the lines up to one, and the work folder as it was after one of them.
type there struct{ lines, work uint64 }

// Agent is the part of one that was here, or comes now.
func (s *Store) Agent(id string) *Disk { return &Disk{s: s, agent: id} }

// Lines are those after one, with the pictures that the project side does not have yet.
func (d *Disk) Lines(after uint64, most int) ([]agent.Line, error) {
	if most == 0 {
		most = -1
	}
	rows, err := d.s.db.Query(`SELECT n, line, shot FROM lines LEFT JOIN shots USING (agent, n) WHERE agent = ? AND n > ? ORDER BY n LIMIT ?`,
		d.agent, int64(after), most)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []agent.Line
	for rows.Next() {
		var n int64
		var line, shot []byte
		if err := rows.Scan(&n, &line, &shot); err != nil {
			return nil, err
		}
		l, err := unpack(line, shot)
		if err != nil || l.N != uint64(n) {
			return nil, fmt.Errorf("%w: %s %d: %w", errGarbled, d.agent, n, err)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func unpack(line, shot []byte) (agent.Line, error) {
	w := &pb.AgentLine{}
	if err := proto.Unmarshal(line, w); err != nil {
		return agent.Line{}, err
	}
	if st := w.Event.GetStep(); st != nil {
		st.Screenshot = shot
	}
	return agent.Unwire(w)
}

// packed is a line as the file has it, its picture beside it.
type packed struct {
	n          int64
	line, shot []byte
}

func pack(lines []agent.Line) ([]packed, error) {
	out := make([]packed, len(lines))
	for k := range lines {
		w, err := lines[k].Wire()
		if err != nil {
			return nil, err
		}
		p := &out[k]
		p.n = int64(w.N)
		if shot := w.Event.GetStep().GetScreenshot(); len(shot) > 0 {
			p.shot, w.Event = shot, proto.CloneOf(w.Event)
			w.Event.GetStep().Screenshot = nil
		}
		if p.line, err = proto.Marshal(w); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (d *Disk) add(tx *sql.Tx, lines []packed) error {
	st, err := tx.Prepare(`INSERT INTO lines (agent, n, line) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()
	for _, l := range lines {
		if _, err := st.Exec(d.agent, l.n, l.line); err != nil {
			return err
		}
		if l.shot == nil {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO shots (agent, n, shot) VALUES (?, ?, ?)`, d.agent, l.n, l.shot); err != nil {
			return err
		}
	}
	return nil
}

// Append adds lines: all of them or none.
func (d *Disk) Append(lines []agent.Line) error {
	all, err := pack(lines)
	if err != nil {
		return err
	}
	return <-d.s.put(func(tx *sql.Tx) error { return d.add(tx, all) })
}

// Begins has the next Replace begin a stay, together with its lines.
func (d *Disk) Begins(y *Stay) { d.begins = y }

// Replace puts lines in the place of all that are after one.
func (d *Disk) Replace(after uint64, lines []agent.Line) error {
	all, err := pack(lines)
	if err != nil {
		return err
	}
	y := d.begins
	err = <-d.s.put(func(tx *sql.Tx) error {
		for _, from := range []string{"lines", "shots"} {
			if _, err := tx.Exec(`DELETE FROM `+from+` WHERE agent = ? AND n > ?`, d.agent, int64(after)); err != nil {
				return err
			}
		}
		if y != nil {
			_, err := tx.Exec(`INSERT INTO stays (agent, project, run, assigned, at) VALUES (?1, ?2, ?3, ?4, ?5)
				ON CONFLICT (agent) DO UPDATE SET project = ?2, run = ?3, assigned = ?4, at = ?5, place = NULL, accepted = 0, over = 0`,
				d.agent, y.Project, y.Run, y.Assigned, time.Now().UnixMilli())
			if err != nil {
				return err
			}
		}
		return d.add(tx, all)
	})
	if err == nil {
		d.begins = nil
	}
	return err
}

func (d *Disk) has() (*there, error) {
	if d.there == nil {
		var lines, work int64
		err := d.s.db.QueryRow(`SELECT stored, saved FROM stays WHERE agent = ?`, d.agent).Scan(&lines, &work)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		d.there = &there{uint64(lines), uint64(work)}
	}
	return d.there, nil
}

// Stored is how far the project side has the journal.
func (d *Disk) Stored() (uint64, error) {
	t, err := d.has()
	if err != nil {
		return 0, err
	}
	return t.lines, nil
}

// SetStored waits for the disk only when it is less than before: what the project side has it can be sent again. One
// that lost lines may have lost what was saved after them.
func (d *Disk) SetStored(n uint64) error {
	t, err := d.has()
	if err != nil {
		return err
	}
	done := d.s.put(func(tx *sql.Tx) error {
		_, err := tx.Exec(`DELETE FROM shots WHERE agent = ? AND n <= ?`, d.agent, int64(n))
		return errors.Join(err, d.set(tx, `stored = ?1, saved = min(saved, ?1)`, int64(n)))
	})
	if n <= t.lines {
		err = <-done
	}
	if err == nil {
		t.lines, t.work = n, min(t.work, n)
	}
	return err
}

// Saved is the line after which the project side has the work folder.
func (d *Disk) Saved() (uint64, error) {
	t, err := d.has()
	if err != nil {
		return 0, err
	}
	return t.work, nil
}

// SetSaved does not wait for the disk: the folder can be saved again.
func (d *Disk) SetSaved(n uint64) error {
	t, err := d.has()
	if err == nil {
		t.work = n
		d.s.put(func(tx *sql.Tx) error { return d.set(tx, `saved = ?`, int64(n)) })
	}
	return err
}

// Stay is the agent's here, without a run when none lasts.
func (d *Disk) Stay() (y Stay, err error) {
	all, err := d.s.stays(`AND agent = ?`, d.agent)
	if len(all) > 0 {
		y = all[0]
	}
	return y, err
}

// Place keeps what was made ready for the stay. It may be called beside everything else, as Accepted and Over may.
func (d *Disk) Place(kept []byte) error { return d.note(`place = ?`, kept) }

// Accepted keeps that the project side knows of its program.
func (d *Disk) Accepted() error { return d.note(`accepted = ?`, true) }

// Over ends the stay: the next daemon does not go on with it.
func (d *Disk) Over() error { return d.note(`over = 1, at = ?`, time.Now().UnixMilli()) }

func (d *Disk) note(what string, arg any) error {
	return <-d.s.put(func(tx *sql.Tx) error { return d.set(tx, what, arg) })
}

func (d *Disk) set(tx *sql.Tx, what string, arg any) error {
	_, err := tx.Exec(`UPDATE stays SET `+what+` WHERE agent = ?`, arg, d.agent)
	return err
}
