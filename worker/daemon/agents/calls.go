package agents

import (
	"cmp"
	"context"

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/shared/common/toolsock"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/keeper"
	"example.com/app/worker/daemon/workplace"
)

// Call has one of our tools carried out (agent.World). One that nobody waits for any more has no answer.
func (l *life) Call(c agent.Call) {
	l.works.Go(func() {
		res, err := l.tool(&c)
		if err != nil {
			l.log.Info("a call has no answer", "call", c.ID, "tool", c.Tool, "err", err)
			return
		}
		// The journal holds the answer, and it is not only on this computer.
		said := l.place.Hidden(cmp.Or(res.Error, res.Text))
		l.spoken()
		l.do(func() error {
			return l.core.Answered(c.ID, agent.Answer{Text: said, Failed: res.Error != "", Image: res.Image})
		})
	})
}

func (l *life) tool(c *agent.Call) (toolsock.Response, error) {
	// Until it is known what its connections give, nobody can say what of them is in what it is about to show.
	if err := l.lease(l.ctx); err != nil {
		return toolsock.Response{}, err
	}
	args := l.place.Given().Unveil(c.Args, c.ID)
	return l.place.Carry(l.ctx, workplace.Call{ID: c.ID, Line: c.Line, Old: c.Old}, c.Tool, args)
}

// question answers what a program asks before it goes on. The keeper asks again over the next line when no answer came.
func (l *life) question(q *keeper.Question) {
	ctx, stop := context.WithCancel(l.ctx)
	l.asks[q.ID] = stop
	line, said := l.box.line, l.core.State().N
	l.works.Go(func() {
		defer stop()
		var a agent.Answer
		if q.Step != nil {
			// A person sees what the agent said before it asked.
			l.post.settle(ctx, said)
			ok, why := l.place.AllowAs(ctx, q.ID, q.Step)
			a = agent.Answer{Text: why, Failed: !ok}
		} else if c, err := l.place.Credential(ctx, q.Credential); err != nil {
			a = agent.Answer{Text: err.Error(), Failed: true}
		} else {
			b, _ := protojson.Marshal(c)
			a = agent.Answer{Text: string(b)}
		}
		if ctx.Err() == nil {
			line.Order(agent.Order{ID: "reply:" + q.ID, Do: agent.Reply, Program: q.Program, Call: q.ID, Answer: a}, nil)
		}
	})
}
