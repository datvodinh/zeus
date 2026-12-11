package forge

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// waiter is a machine asked for a thread's changes.
type waiter struct {
	machine string
	ch      chan *pb.DiffReport
}

// diffWait is how long a machine has to read a thread's changes. It stays inside the 15 s the broker's relay gives a
// project's computer, so a project there still falls back to the saved turn when the machine says nothing.
const diffWait = 10 * time.Second

// ThreadDiff is a thread's work against its base: live from the machine that has it, else from its last saved turn.
func (s *Service) ThreadDiff(ctx context.Context, thread string) (*pb.ChangedFiles, error) {
	t, err := s.q.GetThread(ctx, thread)
	if err != nil {
		return nil, wire.Errf("not_found", "no such thread")
	}
	repo := s.host.Repo(t)
	machine := ""
	if r, err := s.q.LastRunForThread(ctx, t.ID); err == nil {
		machine = pgval.Text(r.MachineID)
	}
	out := s.liveDiff(ctx, t, machine, repo)
	if out == nil {
		out = s.savedDiff(ctx, t)
	}
	if out == nil {
		out = &pb.ChangedFiles{Source: "none"}
	}
	out.Repo = repo
	out.MachineName = s.host.MachineName(ctx, machine)
	out.MachineOnline = s.online.Get(machine) != nil
	return out, nil
}

// liveDiff asks the machine the thread last ran on; nil when it is off, has no folder for it or does not answer.
func (s *Service) liveDiff(ctx context.Context, t store.Thread, machine, repo string) *pb.ChangedFiles {
	d := s.online.Get(machine)
	if d == nil || repo == "" {
		return nil
	}
	id := ids.New("diff")
	w := waiter{machine, make(chan *pb.DiffReport, 1)}
	s.mu.Lock()
	s.waiting[id] = w
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.waiting, id)
		s.mu.Unlock()
	}()
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DiffGet{DiffGet: &pb.DiffGet{Id: id, Thread: t.ID, Repo: repo}}}); err != nil {
		return nil
	}
	select {
	case res := <-w.ch:
		if res.Error != "" {
			s.logger.Warn("thread diff", "thread", t.ID, "machine", machine, "err", res.Error)
		}
		if !res.Found || res.Error != "" || res.Changes == nil {
			return nil
		}
		res.Changes.Source, res.Changes.AsOfMs = "live", time.Now().UnixMilli()
		return res.Changes
	case <-time.After(diffWait):
	case <-ctx.Done():
	}
	return nil
}

// DiffReport is a machine's answer to DiffGet; only the machine that was asked may answer.
func (s *Service) DiffReport(d *computers.Machine, r *pb.DiffReport) {
	s.mu.Lock()
	w, ok := s.waiting[r.Id]
	s.mu.Unlock()
	if !ok || w.machine != d.ID {
		return
	}
	select {
	case w.ch <- r:
	default:
	}
}

// maxSaved is the largest saved list of changes read back from a checkpoint.
const maxSaved = 16 << 20

// savedDiff is what the thread's last checkpoint says it changes; nil without one.
func (s *Service) savedDiff(ctx context.Context, t store.Thread) *pb.ChangedFiles {
	c, err := s.q.LatestCheckpoint(ctx, t.ID)
	if err != nil {
		return nil
	}
	pr, pw := io.Pipe()
	go func() { _ = pw.CloseWithError(s.blobs.Get(t.ProjectID, c.ID, pw)) }()
	out, err := readSaved(pr)
	_ = pr.Close()
	if err != nil {
		return nil
	}
	out.Source, out.AsOfMs = "saved", pgval.Ms(c.CreatedAt)
	return out
}

// readSaved finds changes.json in a checkpoint archive; it stands right after meta.json.
func readSaved(r io.Reader) (*pb.ChangedFiles, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for range 2 {
		h, err := tr.Next()
		if err != nil {
			return nil, err
		}
		if h.Name != "changes.json" {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(tr, maxSaved))
		if err != nil {
			return nil, err
		}
		out := &pb.ChangedFiles{}
		return out, jsonIn.Unmarshal(b, out)
	}
	return nil, errors.New("the checkpoint has no list of changes")
}
