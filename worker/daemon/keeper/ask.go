package keeper

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"time"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/harness"
)

// wait is something that a program asked for: it goes on when there is an answer, however many daemons later.
type wait struct {
	p      *program
	q      *Question // nil for a call, whose record says it all
	answer chan agent.Answer
}

// wait asks, and returns with the answer or when the one that asks is gone.
func (p *program) wait(ctx context.Context, r *agent.Record, q *Question) (agent.Answer, error) {
	k, w := p.k, &wait{p: p, q: q, answer: make(chan agent.Answer, 1)}
	id := r.Ask
	if r.Call != nil {
		id = r.Call.ID
	}
	k.mu.Lock()
	if p.gone {
		k.mu.Unlock()
		return agent.Answer{}, errOver
	}
	k.waits[id] = w
	k.recs.add(r)
	k.mu.Unlock()
	select {
	case a := <-w.answer:
		return a, nil
	case <-ctx.Done():
	}
	if p.ctx.Err() != nil {
		// Until its process is gone it hears nothing: it would go on with a no that nobody said.
		<-p.dead.Done()
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.over(id)
	return agent.Answer{}, errors.New("nobody answered")
}

// over ends a wait, unless it is over already.
func (k *keeper) over(id string) {
	if w := k.waits[id]; w != nil {
		delete(k.waits, id)
		k.recs.add(&agent.Record{Program: w.p.id, Asked: id})
	}
}

// next is an id for something it asks.
func (p *program) next(kind string) string {
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	p.asked++
	return fmt.Sprintf("%s.%s%d", p.id, kind, p.asked)
}

func (p *program) ask(ctx context.Context, q *Question) (agent.Answer, error) {
	q.ID, q.Program = p.next("q"), p.id
	return p.wait(ctx, &agent.Record{Program: p.id, Ask: q.ID}, q)
}

// Allow has the daemon say whether a step may happen, or a host may be reached.
func (p *program) Allow(ctx context.Context, ap *pb.Approval) (bool, string) {
	a, err := p.ask(ctx, &Question{Step: ap})
	if err != nil {
		return false, err.Error()
	}
	return !a.Failed, a.Text
}

// Credential has the daemon get what git needs at one place. It is in no record.
func (p *program) Credential(ctx context.Context, g *pb.GitCredentialGet) (*pb.GitCredential, error) {
	a, err := p.ask(ctx, &Question{Credential: g})
	switch {
	case err != nil:
		return nil, err
	case a.Failed:
		return nil, errors.New(a.Text)
	}
	c := &pb.GitCredential{}
	return c, unpack([]byte(a.Text), c)
}

// Tool is a call of one of our tools. The agent has it carried out.
func (p *program) Tool(ctx context.Context, name string, args json.RawMessage) toolsock.Response {
	p.step(ctx, name)
	id := p.next("c")
	a, err := p.wait(ctx, &agent.Record{Program: p.id, Call: &agent.Call{ID: id, Tool: name, Args: p.doors.Veil(args, id)}}, nil)
	switch {
	case err != nil:
		return toolsock.Response{Error: err.Error()}
	case a.Failed:
		return toolsock.Response{Error: cmp.Or(a.Text, "it failed")}
	}
	return toolsock.Response{Text: a.Text, Image: a.Image}
}

// call is Tool for a harness that runs in here.
func (p *program) call(ctx context.Context, name string, args json.RawMessage) (harness.ToolResult, error) {
	res := p.Tool(ctx, name, args)
	if res.Error != "" {
		return harness.ToolResult{}, errors.New(res.Error)
	}
	out := harness.ToolResult{Text: res.Text, Image: res.Image}
	_, _ = fmt.Sscanf(res.Text, "screen %dx%d", &out.Width, &out.Height)
	return out, nil
}

// pushes passes on what git sends to the push gate. The daemon may be away for a moment.
func pushes(sock string) http.Handler {
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		for {
			c, err := (&net.Dialer{}).DialContext(ctx, "unix", sock)
			if err == nil {
				return c, nil
			}
			select {
			case <-ctx.Done():
				return nil, err
			case <-time.After(200 * time.Millisecond):
			}
		}
	}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.Out.URL.Scheme, r.Out.URL.Host, r.Out.Host = "http", r.In.Host, r.In.Host
		},
		Transport:     &http.Transport{DialContext: dial, DisableKeepAlives: true},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			http.Error(w, "the push gate cannot be reached: "+err.Error(), http.StatusBadGateway)
		},
	}
}
