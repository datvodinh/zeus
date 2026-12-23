package codex

import (
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/rpc"
)

type onWrite func()

func (f onWrite) Write(b []byte) (int, error) { f(); return len(b), nil }

// Bug: a message that waited for a turn's end was started while Codex ended, and what came of it was sent to items that
// were closed, which took the whole daemon down.
// Property: a message that Codex refuses is an error, and one that it cannot answer any more is nothing, whenever it ends.
func TestAMessageThatWaitedWhileCodexEnded(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		refused := rapid.Bool().Draw(t, "it refuses")
		ends := rapid.SampledFrom([]string{"before", "meanwhile", "after"}).Draw(t, "it ends")
		p := &proc{items: make(chan harness.Item, 16), done: make(chan struct{}), srv: &server{done: make(chan struct{})}}
		p.m = newMapper(p.emit)
		end := func() {
			p.srv.c.Read(strings.NewReader(""))
			close(p.srv.done)
			p.wait()
		}
		p.srv.c = rpc.New(onWrite(func() {
			if refused {
				p.srv.c.Read(strings.NewReader(`{"id":1,"error":{"code":1,"message":"no"}}` + "\n"))
			}
			if ends == "meanwhile" {
				end()
			}
		}), false)
		if ends == "before" {
			end()
		}
		started := make(chan struct{})
		go func() {
			p.next("text")
			close(started)
		}()
		if refused {
			<-started
		}
		if ends == "after" {
			end()
		}
		<-started
		var said []string
		for it := range p.Items() {
			said = append(said, it.Event.GetTurnEnd().GetReason()+it.Event.GetSessionState().GetState())
		}
		want := ""
		if refused && ends == "after" {
			want = "error idle"
		}
		if got := strings.Join(said, " "); got != want {
			t.Fatalf("it said %q, want %q", got, want)
		}
	})
}
