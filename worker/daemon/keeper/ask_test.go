package keeper

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/harness"
)

// another replaces the daemon by one that has heard nothing yet, and waits until it knows what is open.
func (r *rig) another() {
	r.t.Helper()
	r.l.Close()
	r.daemon = connect(r.t, r.b, 0)
	for r.now == nil {
		r.next()
	}
}

func (r *rig) reply(id string, a agent.Answer) {
	r.l.Order(agent.Order{ID: "reply:" + id, Do: agent.Reply, Program: r.p, Call: id, Answer: a}, nil)
}

func TestACallWaitsForTheNextDaemon(t *testing.T) {
	t.Parallel()
	r := start(t, fake{})
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"), step{Do: "sleep", Ms: 30},
		step{Do: "call", Text: "do", Args: json.RawMessage(`{"n":1}`)},
		step{Do: "step", Text: "make test"},
		step{Do: "git", Args: json.RawMessage(`{"host":"github.com","path":"a/b"}`)})
	r.says("one")

	// It asks while nobody is there. Three daemons come and go before one answers.
	r.l.Close()
	soon(t, "the call", func() (asked bool) {
		err := r.b.Rest(0, func(rec *agent.Record) error { asked = asked || rec.Call != nil; return nil })
		return asked && err == nil
	})
	for range 3 {
		r.another()
		c := r.call()
		if c.Tool != "do" || c.Args != `{"n":1}` || !slices.Equal(r.now.Waits, []string{c.ID}) {
			t.Fatalf("%+v waits, and it says %q", c, r.now.Waits)
		}
	}
	r.reply(r.call().ID, agent.Answer{Text: "carried out"})
	r.says("call: carried out")

	// What a step asks is in no record. Each daemon hears it until there is an answer.
	question := func() *Question {
		t.Helper()
		ask := r.until("a question", func(rec *agent.Record) bool {
			return rec.Ask != "" && !slices.ContainsFunc(r.records, func(e agent.Record) bool { return e.Asked == rec.Ask })
		}).Ask
		for r.questions[ask] == nil {
			r.next()
		}
		return r.questions[ask]
	}
	if q := question(); q.Step.GetDetail() != "make test" || q.Program != r.p {
		t.Fatalf("it asks %+v", q)
	}
	r.send(r.p, "turn:2", say("two"))
	r.did("turn:2")
	r.another()
	q := question()
	r.reply(q.ID, agent.Answer{Failed: true, Text: "not today"})
	r.until("the answer", func(rec *agent.Record) bool {
		return strings.HasPrefix(rec.Event.GetAgentMessage().GetText(), "step: deny not today")
	})

	g := question()
	if g.Credential.GetHost() != "github.com" || g.Credential.GetPath() != "a/b" {
		t.Fatalf("it asks %+v", g)
	}
	r.reply(g.ID, agent.Answer{Text: string(pack(&pb.GitCredential{Username: "x", Password: "pw"}))})
	r.says("two")
	r.ended(1)
	if said := r.said()[3]; !strings.HasPrefix(said, "git: ") || strings.HasPrefix(said, "git: 0") {
		t.Fatalf("it said %q", r.said())
	}
	r.another()
	if len(r.questions) > 0 || len(r.now.Waits) > 0 {
		t.Fatalf("still open: %q %v", r.now.Waits, r.questions)
	}
}

// Nobody waits for an answer in a turn that is over, or in a program that is gone.
func TestAQuestionEndsWithItsTurn(t *testing.T) {
	t.Parallel()
	r := start(t, &stubborn{lives: 100 * time.Millisecond})
	r.start(r.p, nil)
	r.send(r.p, "turn:1", step{Do: "call", Text: "do"}, say("never"))
	c := r.call()
	cut := r.order(agent.Interrupt, "cut:1")
	cut.Heard = r.records[len(r.records)-1].N
	r.l.Order(cut, nil)
	r.until("the end of the call", func(rec *agent.Record) bool { return rec.Asked == c.ID })
	r.ended(1)
	r.reply(c.ID, agent.Answer{Text: "too late"})
	r.send(r.p, "turn:2", step{Do: "step", Text: "make test"}, say("never"))
	ask := r.until("a question", func(rec *agent.Record) bool { return rec.Ask != "" }).Ask
	r.send(r.p, "turn:3", say("never"))
	r.did("turn:3")
	r.kill()
	r.gone(r.p)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if ok, why := r.program().Allow(ctx, &pb.Approval{Detail: "make test"}); ok || why != errOver.Error() {
		t.Errorf("a step after the end: %v %q", ok, why)
	}
	if res := r.program().Tool(ctx, "do", nil); res.Error != errOver.Error() {
		t.Errorf("a call after the end: %+v", res)
	}
	late := r.order(agent.Send, "turn:4")
	r.k.take(&late, nil)
	r.another()
	if s := r.String(); strings.Contains(s, "never") || strings.Contains(s, "too late") || !r.records[len(r.records)-1].Ended || len(r.now.Waits)+len(r.now.Unread) > 0 {
		t.Fatalf("%s\nstill waits: %q (%s), not read: %q", s, r.now.Waits, ask, r.now.Unread)
	}
}

func TestWhatAnAnswerSays(t *testing.T) {
	t.Parallel()
	r := start(t, fake{})
	r.start(r.p, nil)
	r.did("start:" + r.p)
	calls := 0
	for _, c := range []struct {
		was  agent.Answer
		want toolsock.Response
	}{
		{agent.Answer{Text: "fine", Image: []byte("png")}, toolsock.Response{Text: "fine", Image: []byte("png")}},
		{agent.Answer{Text: "not there", Failed: true}, toolsock.Response{Error: "not there"}},
		{agent.Answer{Failed: true}, toolsock.Response{Error: "it failed"}},
	} {
		got := make(chan toolsock.Response, 1)
		go func() { got <- r.program().Tool(t.Context(), "do", nil) }()
		calls++
		r.reply(r.until("a call", func(rec *agent.Record) bool {
			return rec.Call != nil && rec.Call.ID == fmt.Sprintf("%s.c%d", r.p, calls)
		}).Call.ID, c.was)
		if res := <-got; !reflect.DeepEqual(res, c.want) {
			t.Errorf("%+v is %+v for the program", c.was, res)
		}
	}
	got := make(chan error, 1)
	go func() {
		_, err := r.program().Credential(t.Context(), &pb.GitCredentialGet{Host: "github.com"})
		got <- err
	}()
	r.reply(r.until("a question", func(rec *agent.Record) bool { return rec.Ask != "" }).Ask, agent.Answer{Text: "not yours", Failed: true})
	if err := <-got; err == nil || err.Error() != "not yours" {
		t.Errorf("a credential that it does not get: %v", err)
	}
}

// The computer-use agent runs in the keeper itself. It has our tools as they are, and its calls wait as all others do.
func TestAHarnessThatHasOurTools(t *testing.T) {
	t.Parallel()
	specs := make(chan harness.Spec, 1)
	r := start(t, adapters{begins: func(_ context.Context, s harness.Spec) error { specs <- s; return nil }})
	tools := []harness.ToolDef{{Name: "look", Description: "Look at the screen", Schema: map[string]any{"type": "object"}}}
	r.start(r.p, &Opening{Offers: tools})
	s := <-specs
	if !reflect.DeepEqual(s.Tools, tools) || s.Call == nil {
		t.Fatalf("it has %+v", s.Tools)
	}
	for k, c := range []struct {
		was  agent.Answer
		want harness.ToolResult
		err  string
	}{
		{agent.Answer{Text: "screen 1280x800 after screenshot", Image: []byte("jpg")}, harness.ToolResult{Text: "screen 1280x800 after screenshot", Image: []byte("jpg"), Width: 1280, Height: 800}, "<nil>"},
		{agent.Answer{Text: `{"posted":true}`}, harness.ToolResult{Text: `{"posted":true}`}, "<nil>"},
		{agent.Answer{Text: "Denied: not now", Failed: true}, harness.ToolResult{}, "Denied: not now"},
	} {
		type result struct {
			harness.ToolResult
			err string
		}
		got := make(chan result, 1)
		go func() {
			res, err := s.Call(t.Context(), "look", json.RawMessage(`{"at":1}`))
			got <- result{res, fmt.Sprint(err)}
		}()
		id := fmt.Sprintf("%s.c%d", r.p, k+1)
		r.reply(r.until("a call", func(rec *agent.Record) bool {
			return rec.Call != nil && rec.Call.ID == id && rec.Call.Tool == "look" && rec.Call.Args == `{"at":1}`
		}).Call.ID, c.was)
		if res := <-got; !reflect.DeepEqual(res, result{c.want, c.err}) {
			t.Errorf("%+v is %+v for the harness", c.was, res)
		}
	}
}

// Some harnesses ask by themselves. When the turn is over that they asked in, the answer is no.
func TestAHarnessAsksInItsTurn(t *testing.T) {
	t.Parallel()
	specs := make(chan harness.Spec, 1)
	r := start(t, adapters{begins: func(_ context.Context, s harness.Spec) error { specs <- s; return nil }})
	r.start(r.p, nil)
	ask := (<-specs).Ask
	r.send(r.p, "turn:1", say("one"), step{Do: "sleep", Ms: 60_000})
	one := r.says("one").N
	got := make(chan bool, 1)
	asks := func(nth int) string {
		t.Helper()
		go func() {
			ok, _ := ask(context.Background(), &pb.Approval{Action: "bash", Detail: "make test"})
			got <- ok
		}()
		return r.until("a question", func(rec *agent.Record) bool {
			if rec.Ask != "" {
				nth--
			}
			return nth == 0 && rec.Ask != ""
		}).Ask
	}
	r.reply(asks(1), agent.Answer{})
	if !<-got {
		t.Error("yes is a no")
	}
	r.reply(asks(2), agent.Answer{Failed: true})
	if <-got {
		t.Error("no is a yes")
	}
	asks(3)
	cut := r.order(agent.Interrupt, "cut:1")
	cut.Heard = one
	r.l.Order(cut, nil)
	select {
	case ok := <-got:
		if ok {
			t.Error("no answer is a yes")
		}
	case <-time.After(10 * time.Second):
		t.Error("it still waits when the turn is over")
	}
}

// A push goes through the daemon that is there: git waits for one, and none is asked again when another has come.
func TestAPushWaitsForTheNextDaemon(t *testing.T) {
	t.Parallel()
	sock := filepath.Join(shortDir(t), "push")
	keeper := httptest.NewServer(pushes(sock))
	t.Cleanup(keeper.Close)
	type result struct {
		body string
		err  error
	}
	push := func() chan result {
		got := make(chan result, 1)
		go func() {
			res, err := http.Post(keeper.URL+"/a/b.git/git-receive-pack", "application/x-git", strings.NewReader("the pack"))
			if err != nil {
				got <- result{err: err}
				return
			}
			defer func() { _ = res.Body.Close() }()
			b, err := io.ReadAll(res.Body)
			got <- result{string(b), err}
		}()
		return got
	}
	daemon := func(name string) {
		t.Helper()
		_ = os.Remove(sock)
		l, err := net.Listen("unix", sock)
		if err != nil {
			t.Fatal(err)
		}
		d := &httptest.Server{Listener: l, Config: &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			_, _ = io.WriteString(w, name+": "+r.URL.Path+" had "+string(b))
		})}}
		d.Start()
		t.Cleanup(d.Close)
	}
	arrives := func(got chan result, at string) {
		t.Helper()
		select {
		case r := <-got:
			if want := at + ": /a/b.git/git-receive-pack had the pack"; r.err != nil || r.body != want {
				t.Fatalf("%q, %v, and not %q", r.body, r.err, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the push did not get through")
		}
	}
	early := push()
	time.Sleep(300 * time.Millisecond)
	daemon("the first")
	arrives(early, "the first")
	daemon("the next")
	arrives(push(), "the next")
}
