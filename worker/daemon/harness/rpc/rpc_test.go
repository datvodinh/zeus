package rpc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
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

func newPeer(t *testing.T) *peer {
	t.Helper()
	outR, outW := io.Pipe()
	inR, inW := io.Pipe()
	p := &peer{t: t, c: New(outW, false), lines: make(chan map[string]json.RawMessage, 64), in: inW, inR: inR, done: make(chan struct{})}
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

func TestCallStopsWaitingWhenItsContextEnds(t *testing.T) {
	t.Parallel()
	p := newPeer(t)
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
	p := newPeer(t)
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
