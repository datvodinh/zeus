package rpc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// peer is the other side of a Conn: what the Conn wrote arrives on lines, and say feeds a line to its Read.
type peer struct {
	t       *testing.T
	c       *Conn
	lines   chan map[string]json.RawMessage
	in      *io.PipeWriter
	inR     *io.PipeReader
	done    chan struct{}
	started bool
}

func newPeer(t *testing.T, v2 bool) *peer {
	t.Helper()
	outR, outW := io.Pipe()
	inR, inW := io.Pipe()
	p := &peer{t: t, c: New(outW, v2), lines: make(chan map[string]json.RawMessage, 64), in: inW, inR: inR, done: make(chan struct{})}
	go func() {
		sc := bufio.NewScanner(outR)
		for sc.Scan() {
			var m map[string]json.RawMessage
			if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
				t.Errorf("the conn wrote a line that is not JSON: %q", sc.Text())
				continue
			}
			p.lines <- m
		}
	}()
	t.Cleanup(func() {
		_ = inW.Close()
		if p.started {
			<-p.done
		}
		_ = outW.Close()
	})
	return p
}

// start runs the Conn's Read until the test closes its input.
func (p *peer) start() {
	p.started = true
	go func() {
		p.c.Read(p.inR)
		close(p.done)
	}()
}

func (p *peer) say(line string) {
	p.t.Helper()
	if _, err := io.WriteString(p.in, line+"\n"); err != nil {
		p.t.Fatalf("write to the conn: %v", err)
	}
}

func (p *peer) next() map[string]json.RawMessage {
	p.t.Helper()
	select {
	case m := <-p.lines:
		return m
	case <-time.After(10 * time.Second):
		p.t.Fatal("the conn wrote nothing")
		return nil
	}
}

func ctx10(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestCallWritesARequestAndDecodesItsResult(t *testing.T) {
	t.Parallel()
	p := newPeer(t, false)
	p.start()
	var out struct {
		N int `json:"n"`
	}
	errc := make(chan error, 1)
	go func() { errc <- p.c.Call(ctx10(t), "thread/start", map[string]string{"cwd": "/w"}, &out) }()
	m := p.next()
	if string(m["method"]) != `"thread/start"` || string(m["params"]) != `{"cwd":"/w"}` || string(m["id"]) != "1" {
		t.Fatalf("request on the wire: %v", m)
	}
	if _, has := m["jsonrpc"]; has {
		t.Errorf("a v1 conn wrote a jsonrpc member: %v", m)
	}
	p.say(`{"id":1,"result":{"n":42}}`)
	if err := <-errc; err != nil {
		t.Fatalf("Call: %v", err)
	}
	if out.N != 42 {
		t.Errorf("result n = %d, want 42", out.N)
	}
}

func TestVersionTwoConnMarksEveryMessage(t *testing.T) {
	t.Parallel()
	p := newPeer(t, true)
	if err := p.c.Notify("session/cancel", map[string]string{"sessionId": "s"}); err != nil {
		t.Fatal(err)
	}
	p.c.Respond(json.RawMessage(`7`), map[string]bool{"ok": true})
	p.c.Refuse(json.RawMessage(`"x"`), "no")
	for i := range 3 {
		if m := p.next(); string(m["jsonrpc"]) != `"2.0"` {
			t.Errorf("message %d has no jsonrpc 2.0 member: %v", i, m)
		}
	}
}

func TestCallReturnsTheErrorTheOtherSideSent(t *testing.T) {
	t.Parallel()
	p := newPeer(t, true)
	p.start()
	errc := make(chan error, 1)
	go func() { errc <- p.c.Call(ctx10(t), "session/prompt", nil, nil) }()
	p.next()
	p.say(`{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"rate limit reached"}}`)
	err := <-errc
	if err == nil || err.Error() != "session/prompt: rate limit reached" {
		t.Fatalf("Call error = %v", err)
	}
	if errors.Is(err, ErrClosed) {
		t.Error("an error reply must not read as a closed connection")
	}
}

func TestCallMatchesRepliesByIDWhateverTheirOrder(t *testing.T) {
	t.Parallel()
	p := newPeer(t, false)
	p.start()
	type res struct {
		V string `json:"v"`
	}
	var wg sync.WaitGroup
	got := map[string]string{}
	var mu sync.Mutex
	for _, method := range []string{"a", "b", "c"} {
		wg.Go(func() {
			var r res
			if err := p.c.Call(ctx10(t), method, nil, &r); err != nil {
				t.Errorf("Call %s: %v", method, err)
			}
			mu.Lock()
			got[method] = r.V
			mu.Unlock()
		})
	}
	ids := map[string]string{}
	for range 3 {
		m := p.next()
		ids[strings.Trim(string(m["method"]), `"`)] = string(m["id"])
	}
	for _, method := range []string{"c", "a", "b"} {
		p.say(`{"id":` + ids[method] + `,"result":{"v":"for ` + method + `"}}`)
	}
	wg.Wait()
	for _, method := range []string{"a", "b", "c"} {
		if got[method] != "for "+method {
			t.Errorf("call %s got %q", method, got[method])
		}
	}
}

func TestCallStopsWaitingWhenItsContextEnds(t *testing.T) {
	t.Parallel()
	p := newPeer(t, false)
	p.start()
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- p.c.Call(ctx, "slow", nil, nil) }()
	p.next()
	cancel()
	if err := <-errc; !errors.Is(err, context.Canceled) {
		t.Fatalf("Call error = %v, want context.Canceled", err)
	}
	// The late reply has no waiter left; the next call must still work.
	p.say(`{"id":1,"result":{}}`)
	go func() { errc <- p.c.Call(ctx10(t), "next", nil, nil) }()
	if m := p.next(); string(m["id"]) != "2" {
		t.Fatalf("second request id = %s, want 2", m["id"])
	}
	p.say(`{"id":2,"result":{}}`)
	if err := <-errc; err != nil {
		t.Fatalf("Call after a cancelled one: %v", err)
	}
}

func TestPendingCallsFailWithErrClosedWhenTheOutputEnds(t *testing.T) {
	t.Parallel()
	p := newPeer(t, false)
	p.start()
	errc := make(chan error, 1)
	go func() { errc <- p.c.Call(ctx10(t), "initialize", nil, nil) }()
	p.next()
	_ = p.in.Close()
	if err := <-errc; !errors.Is(err, ErrClosed) {
		t.Fatalf("Call error = %v, want ErrClosed", err)
	}
	<-p.done
	if err := p.c.Call(ctx10(t), "later", nil, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("Call after the end = %v, want ErrClosed", err)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("pipe is gone") }

func TestACallThatCannotBeWrittenFailsWithErrClosedAndNotifyWithTheWriteError(t *testing.T) {
	t.Parallel()
	c := New(failWriter{}, true)
	if err := c.Call(ctx10(t), "m", nil, nil); !errors.Is(err, ErrClosed) || !strings.HasSuffix(err.Error(), "pipe is gone") {
		t.Errorf("Call error = %v, want ErrClosed with the write error", err)
	}
	if err := c.Notify("m", nil); err == nil || err.Error() != "pipe is gone" {
		t.Errorf("Notify error = %v", err)
	}
	c.Respond(json.RawMessage(`1`), nil)
	c.Refuse(json.RawMessage(`1`), "no")
}

func TestCallReturnsAnErrorForAResultOfTheWrongShape(t *testing.T) {
	t.Parallel()
	for _, reply := range []string{`{"id":1,"result":"text"}`, `{"id":1,"result":[1,2]}`, `{"id":1}`} {
		p := newPeer(t, false)
		p.start()
		var out struct {
			N int `json:"n"`
		}
		errc := make(chan error, 1)
		go func() { errc <- p.c.Call(ctx10(t), "m", nil, &out) }()
		p.next()
		p.say(reply)
		if err := <-errc; err == nil {
			t.Errorf("reply %s: Call returned no error", reply)
		}
	}
}

func TestNotifyLeavesOutParamsWhenThereAreNone(t *testing.T) {
	t.Parallel()
	p := newPeer(t, false)
	if err := p.c.Notify("initialized", nil); err != nil {
		t.Fatal(err)
	}
	m := p.next()
	if _, has := m["params"]; has {
		t.Errorf("params on the wire: %v", m)
	}
	if _, has := m["id"]; has {
		t.Errorf("a notification carries an id: %v", m)
	}
}

func TestRespondAndRefuseEchoTheRequestIDAsItCame(t *testing.T) {
	t.Parallel()
	p := newPeer(t, true)
	p.c.Respond(json.RawMessage(`"req-9"`), map[string]string{"outcome": "selected"})
	if m := p.next(); string(m["id"]) != `"req-9"` || string(m["result"]) != `{"outcome":"selected"}` {
		t.Errorf("response: %v", m)
	}
	p.c.Refuse(json.RawMessage(`12`), "fs/read_text_file is not supported here")
	m := p.next()
	var e struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(m["error"], &e); err != nil {
		t.Fatal(err)
	}
	if string(m["id"]) != "12" || e.Code != -32601 || e.Message != "fs/read_text_file is not supported here" {
		t.Errorf("refusal: %v", m)
	}
}
