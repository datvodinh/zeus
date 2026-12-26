package agents

import (
	"context"
	"errors"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/utils/again"
)

const (
	// probeEvery is how often the project side is asked what it has when there is nothing to send.
	probeEvery = time.Minute
	// most is how much of a journal goes in one request, in bytes.
	most = 4 << 20
	// moment is how long something waits at most so that it comes after what was said before.
	moment = 2 * time.Second
)

// post brings the project side what it has to know of an agent, one request after another: the lines of its journal in
// order, and what belongs before or after them.
type post struct {
	l     *life
	news  chan struct{}
	files uint64 // the end of the last turn whose files were sent
	away  bool   // the project side was not reached the last time

	mu     sync.Mutex
	over   bool // nobody takes anything any more
	asks   bool // whether the project side still has what it had, and what waits there
	starts *pb.RunAccept
	used   []used
	lines  []agent.Line
	ends   *pb.RunFinish
	has    uint64        // how far the project side has these very lines
	more   chan struct{} // closed when it has more
}

// used is what an agent had used by the end of a line.
type used struct {
	after uint64
	*pb.UsageReport
}

func (p *post) set(f func()) {
	p.mu.Lock()
	f()
	p.mu.Unlock()
	select {
	case p.news <- struct{}{}:
	default:
	}
}

func (p *post) accept(a *pb.RunAccept) { p.set(func() { p.starts = a }) }

// use takes what was used. The last counts, but every limit is told, and so is what was used before it: a person hears of
// a limit when it begins.
func (p *post) use(u used) {
	p.set(func() {
		if n := len(p.used); n > 0 && u.Usage.Status != "limited" && u.Usage.Status == p.used[n-1].Usage.Status {
			p.used = p.used[:n-1]
		}
		p.used = append(p.used, u)
	})
}

func (p *post) finish(f *pb.RunFinish) { p.set(func() { p.ends = f }) }

func (p *post) probe() { p.set(func() { p.asks = true }) }

func (p *post) quit() { p.set(func() { p.over = true }) }

// ship takes lines in the place of all that it has after one.
func (p *post) ship(after uint64, lines []agent.Line) {
	p.set(func() {
		if len(p.lines) == 0 || after+1 < p.lines[0].N || after > p.lines[len(p.lines)-1].N {
			p.lines = nil
		} else {
			p.lines = p.lines[:after+1-p.lines[0].N]
		}
		p.lines = append(p.lines[:len(p.lines):len(p.lines)], lines...)
	})
}

// settle waits a moment until the project side has a line, so that what it is asked next comes after that.
func (p *post) settle(ctx context.Context, line uint64) {
	ctx, stop := context.WithTimeout(ctx, moment)
	defer stop()
	for {
		p.mu.Lock()
		if p.more == nil {
			p.more = make(chan struct{})
		}
		has, more := p.has >= line, p.more
		p.mu.Unlock()
		if has {
			return
		}
		select {
		case <-more:
		case <-ctx.Done():
			return
		}
	}
}

// run is the life of it.
func (p *post) run() {
	pause := time.Duration(0)
	t := time.NewTicker(probeEvery)
	defer t.Stop()
	for {
		did, err := p.next()
		p.away = again.Absent(err)
		switch {
		case p.l.ctx.Err() != nil:
			return
		case err != nil:
			if pause = p.l.s.pace().Later(pause, err); pause > time.Second && !p.away {
				p.l.log.Warn("the project does not take an agent's journal", "err", err)
			}
		case did:
			pause = 0
			continue
		}
		wake := p.news
		var retry <-chan time.Time
		if err != nil {
			wake, retry = nil, time.After(pause)
		}
		select {
		case <-wake:
		case <-retry:
		case <-t.C:
			p.probe()
		case <-p.l.ctx.Done():
			return
		}
	}
}

func (p *post) call(req *pb.Request) (*pb.Response, error) { return p.l.s.link.Call(p.l.ctx, req) }

// next sends what comes first, if there is anything. An error is that it has to be sent again.
func (p *post) next() (did bool, err error) {
	p.mu.Lock()
	over, asks, starts, lines, ends := p.over, p.asks, p.starts, p.lines, p.ends
	var use *pb.UsageReport
	if len(p.used) > 0 {
		// The apps show a limit after what was said before it, and the end of a turn is read together with it.
		if u := p.used[0]; u.after <= p.has {
			use = u.UsageReport
		} else {
			lines = upTo(lines, u.after)
		}
	}
	p.mu.Unlock()
	switch {
	case over:
		return false, nil
	case starts != nil:
		_, err = p.call(&pb.Request{Params: &pb.Request_RunAccept{RunAccept: starts}})
		if e, is := errors.AsType[*wire.Error](err); is && e.Code == "conflict" {
			// It ended the stay before it heard that. The lines are still for it.
			p.l.cancel("the project ended it")
		}
		if err = p.took(err); err == nil {
			p.set(func() { p.starts = nil })
			err = p.l.disk.Accepted()
		}
	case use != nil:
		_, err = p.call(&pb.Request{Params: &pb.Request_UsageReport{UsageReport: use}})
		if err = p.took(err); err == nil {
			p.set(func() {
				if p.used[0].UsageReport == use {
					p.used = p.used[1:]
				}
			})
		}
	case len(lines) > 0 || asks:
		if p.away {
			lines = nil // they can be megabytes, so first it is asked with nothing
		}
		err = p.send(lines)
	case ends != nil:
		_, err = p.call(&pb.Request{Params: &pb.Request_RunFinish{RunFinish: ends}})
		if err = p.took(err); err == nil {
			p.set(func() { p.ends = nil })
			p.l.do(func() error { p.l.finished = true; return nil })
		}
	default:
		return false, nil
	}
	return true, err
}

// upTo are the first of these lines, up to one.
func upTo(lines []agent.Line, n uint64) []agent.Line {
	k := len(lines)
	for k > 0 && lines[k-1].N > n {
		k--
	}
	return lines[:k]
}

// took is what is left of an error of something that is said once: it matters only while the project side is away.
func (p *post) took(err error) error {
	switch {
	case err == nil:
		return nil
	case again.Away(err), p.l.ctx.Err() != nil:
		return err
	}
	p.l.log.Info("the project does not want to hear it", "err", err)
	return nil
}

// send sends the first of these lines, as many as go in one request.
func (p *post) send(lines []agent.Line) error {
	req := &pb.RunLines{Run: p.l.id}
	turn := uint64(0)
	size := 0
	for k := range lines {
		w, err := lines[k].Wire()
		if err != nil {
			return err
		}
		if size += proto.Size(w); k > 0 && (size > most || p.closes(&lines[k])) {
			break
		}
		if k == 0 {
			req.After = w.N - 1
			if p.closes(&lines[0]) {
				turn = w.N
			}
		}
		req.Lines = append(req.Lines, w)
	}
	if turn > p.files {
		// What the turn changed is at the project before its end is, so whoever is woken by that sees it.
		if p.l.lease(p.l.ctx) == nil {
			p.l.place.SyncUp(p.l.ctx)
		}
		p.files = turn
	}
	res, err := p.call(&pb.Request{Params: &pb.Request_RunLines{RunLines: req}})
	switch e, is := errors.AsType[*wire.Error](err); {
	case err == nil:
	case lost(err):
		p.l.log.Info("another run has the agent", "err", err)
		p.quit()
		p.l.replaced()
		return nil
	case is && !again.Away(err):
		p.l.do(func() error { return refusal(e.Message) })
		p.quit()
		return nil
	default:
		return err
	}
	has := res.GetRunLinesAck().GetUpto()
	sure := req.After + uint64(len(req.Lines))
	p.set(func() {
		// What it has beyond those that were sent can be another journal, from before this disk was put back. It compares
		// them when they come.
		sure = min(has, max(sure, p.has))
		p.asks, p.has = false, sure
		for len(p.lines) > 0 && p.lines[0].N <= sure {
			p.lines = p.lines[1:]
		}
		if p.more != nil {
			close(p.more)
			p.more = nil
		}
	})
	waits := items(res.GetRunLinesAck().GetItems())
	p.l.do(func() error {
		for _, i := range waits {
			if !p.l.core.State().Known[i.ID] {
				p.l.spoken()
			}
		}
		if err := p.l.core.Take(waits...); err != nil {
			return err
		}
		had, err := p.l.disk.Stored()
		if err != nil {
			return err
		}
		p.l.fell = p.l.fell || sure < had
		if has > p.l.core.State().N {
			sure = has // more than there is here, so the core gives up
		}
		return p.l.core.Stored(sure)
	})
	if len(lines) > 0 && has < lines[0].N {
		return errors.New("the project lacks lines before these")
	}
	return nil
}

// closes says that a line is the end of a turn that a program had here.
func (p *post) closes(l *agent.Line) bool {
	return l.Kind == agent.KindEnd && l.Program != "" && l.Stay == p.l.id
}
