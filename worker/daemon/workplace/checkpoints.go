package workplace

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"os"
	"strings"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/utils/again"
)

func (p *Place) scanner() checkpoint.Scanner {
	p.mu.Lock()
	defer p.mu.Unlock()
	return checkpoint.Scanner{Known: p.known}
}

func (p *Place) repoSrc() (string, string) {
	repo := p.a.Thread.GetNeeds().GetRepo()
	if repo == "" {
		return "", ""
	}
	return repo, p.src
}

// restore brings the thread's work from the computer it was on into dir. It returns why it could not, if it could not,
// and then dir is a new folder that starts as source says; an error is that there is none either.
func (p *Place) restore(ctx context.Context, dir, start string) (string, error) {
	repo, src := p.repoSrc()
	f, err := p.fetch(ctx)
	if err == nil {
		defer drop(f)
		if _, err = checkpoint.Restore(f, dir, src, p.a.Thread.Id, p.a.Checkpoint.Id); err == nil {
			return "", nil
		}
		err = fmt.Errorf("the saved work could not be unpacked: %w", err)
	}
	if ctx.Err() != nil {
		return "", ctx.Err() // whoever needs the folder next fetches it
	}
	p.d.log.Warn("restore", "run", p.id, "repo", repo, "err", err)
	if src != "" {
		return err.Error(), checkpoint.Fresh(dir, src, p.a.Thread.Id, start, p.a.GetBaseBranch())
	}
	return err.Error(), os.MkdirAll(dir, 0o700)
}

// fetch brings the archive of the saved work here. One that breaks off on its way is fetched again.
func (p *Place) fetch(ctx context.Context) (*os.File, error) {
	f, err := os.CreateTemp("", "ck-*.tgz")
	if err != nil {
		return nil, err
	}
	err = p.again(ctx, func() error {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		if err := f.Truncate(0); err != nil {
			return err
		}
		res, err := p.savedWork(ctx, http.MethodGet, nil, nil)
		if err != nil {
			return err
		}
		defer func() { _ = res.Body.Close() }()
		if _, err := io.Copy(f, res.Body); err != nil {
			return wire.Errf("unavailable", "%v", err)
		}
		return nil
	})
	if err == nil {
		_, err = f.Seek(0, io.SeekStart)
	}
	if err != nil {
		drop(f)
		why := err.Error()
		if e, is := errors.AsType[*wire.Error](err); is {
			why = e.Message
		}
		return nil, fmt.Errorf("the saved work could not be fetched (%s)", why)
	}
	return f, nil
}

// tries is how often an archive is sent or fetched that does not get through. The last one is two minutes after the first.
const tries = 10

// again has an archive get through. Before each new try the project side has to answer over the link: a server on the way
// can say for hours that it is not there, and an archive is large.
func (p *Place) again(ctx context.Context, do func() error) error {
	pace, pause := again.Pace(p.d.cfg.Beat), time.Duration(0)
	for n := 1; ; n++ {
		err := do()
		if n == tries || !again.Away(err) {
			return err
		}
		if err := pace.Insist(ctx, 0, func() error { return p.stream.There(ctx) }); err != nil {
			return err
		}
		pause = pace.Later(pause, nil)
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func drop(f *os.File) {
	_ = f.Close()
	_ = os.Remove(f.Name())
}

// savedWork is a request about the thread's checkpoint. An answer that is no yes, or none, is an error as the link has
// them.
func (p *Place) savedWork(ctx context.Context, method string, archive *os.File, meta *checkpoint.Meta) (*http.Response, error) {
	c, base, err := p.d.httpClient()
	if err != nil {
		return nil, err
	}
	reached := false
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { reached = true }})
	req, err := http.NewRequestWithContext(ctx, method, base+"/v1/checkpoints/"+p.id, http.NoBody)
	if err != nil {
		return nil, err
	}
	if archive != nil {
		info, err := archive.Stat()
		if err != nil {
			return nil, err
		}
		mj, _ := json.Marshal(meta)
		req.Body, req.ContentLength = io.NopCloser(archive), info.Size()
		req.Header.Set("Content-Type", "application/gzip")
		req.Header.Set("X-Checkpoint-Meta", base64.StdEncoding.EncodeToString(mj))
	}
	res, err := c.Do(req)
	switch {
	case err != nil && reached:
		return nil, wire.Errf("unavailable", "%v", err)
	case err != nil:
		return nil, &wire.Error{Code: "unavailable", Message: err.Error(), Reason: "away"}
	case res.StatusCode == http.StatusOK:
		return res, nil
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	no := wire.Errf("refused", "%s", strings.TrimSpace(string(b)))
	switch {
	case res.StatusCode > http.StatusInternalServerError:
		no.Code, no.Reason = "unavailable", "away"
	case res.StatusCode == http.StatusInternalServerError:
		no.Code = "internal"
	}
	return nil, no
}

// Saved is the work of a folder in an archive.
type Saved struct {
	p    *Place
	path string
	size int64
	meta checkpoint.Meta
}

// Save puts the work folder in an archive, as it is after a line of the agent's journal, or after 0 without one, midway in
// a turn or not. One at a time.
func (p *Place) Save(line uint64, midway bool) (*Saved, error) {
	repo, _ := p.repoSrc()
	if midway && repo != "" && !checkpoint.OnBranch(p.cwd) {
		return nil, errors.New("it is on no branch, as in the middle of a rebase, so some commits would be missing")
	}
	return p.archive(func(f *os.File) (checkpoint.Meta, error) {
		m, err := checkpoint.Save(p.cwd, p.a.Thread.Id, repo, line, p.scanner(), f)
		m.Midway = midway
		return m, err
	})
}

func (p *Place) archive(write func(f *os.File) (checkpoint.Meta, error)) (*Saved, error) {
	f, err := os.CreateTemp("", "ck-*.tgz")
	if err != nil {
		return nil, err
	}
	s := &Saved{p: p, path: f.Name()}
	if s.meta, err = write(f); err == nil {
		s.size, err = f.Seek(0, io.SeekEnd)
	}
	if err = errors.Join(err, f.Close()); err != nil {
		s.Drop()
		return nil, err
	}
	return s, nil
}

// Send uploads it, so many bytes. Midway in a turn nobody needs it when the folder is as it was sent last.
func (s *Saved) Send(ctx context.Context) (sent int64, err error) {
	if s.meta.Midway && s.p.sent.Load() == s.meta.Same {
		return 0, nil
	}
	if err := s.p.again(ctx, func() error { return s.once(ctx) }); err != nil {
		return 0, err
	}
	s.p.sent.Store(s.meta.Same)
	return s.size, nil
}

func (s *Saved) once(ctx context.Context) error {
	f, err := os.Open(s.path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	res, err := s.p.savedWork(ctx, http.MethodPut, f, &s.meta)
	if err == nil {
		_ = res.Body.Close()
	}
	return err
}

// Drop deletes the archive.
func (s *Saved) Drop() { _ = os.Remove(s.path) }

// SaveCheckpoint saves the work folder at the end of a turn, for an agent without a journal. A turn that ends meanwhile
// is saved after it.
func (p *Place) SaveCheckpoint(ctx context.Context) {
	if p.cwd == "" || p.script() {
		return
	}
	p.ckMu.Lock()
	defer p.ckMu.Unlock()
	s, err := p.Save(0, false)
	if err == nil {
		defer s.Drop()
		err = s.once(ctx)
	}
	if err != nil {
		p.d.log.Warn("checkpoint", "run", p.id, "err", err)
	}
}

// PushBranch is for a checkpoint too big to carry, approved in the Inbox: the work goes to origin as a branch, through
// the doors, and the checkpoint only points at it. line is as in Save.
func (p *Place) PushBranch(ctx context.Context, b *pb.RunPushBranch, d *doors.Doors, line uint64) error {
	p.ckMu.Lock()
	defer p.ckMu.Unlock()
	m, err := checkpoint.PushWIP(p.cwd, p.a.Thread.Id, b.Branch, pushEnv(d.Env(), d.Proxy()), p.scanner())
	if err != nil {
		return err
	}
	m.Repo, _ = p.repoSrc()
	m.Line = line
	s, err := p.archive(func(f *os.File) (checkpoint.Meta, error) { return m, checkpoint.Pushed(m, f) })
	if err != nil {
		return err
	}
	defer s.Drop()
	_, err = s.Send(ctx)
	return err
}

// pushEnv is the agent's git environment for a push the daemon makes itself: through the agent's proxy, which takes it
// to the broker's gate.
func pushEnv(agent, proxy map[string]string) []string {
	env := []string{"http_proxy=" + proxy["http_proxy"]}
	for k, v := range agent {
		if strings.HasPrefix(k, "GIT_") {
			env = append(env, k+"="+v)
		}
	}
	return env
}
