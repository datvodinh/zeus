package agents

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness/harnesstest"
)

// push is what a keeper does with what git sends.
func push(ctx context.Context, dir string) error {
	c := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", gatePath(dir))
	}}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "http://gate/github.com/o/r.git/git-receive-pack", strings.NewReader("pack"))
	req.SetBasicAuth("x", "a permit")
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return errors.New(res.Status)
	}
	return nil
}

// A keeper reaches the broker's push gate through the daemon that is there.
func TestThePushGate(t *testing.T) {
	t.Parallel()
	v := newServer(t)
	y := newStory(t, v, quick, 1)
	pushed := make(chan string, 1)
	v.all.Store("http", func(r *http.Request) {
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			pushed <- r.URL.Path + " " + string(b)
		}
	})
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	for range 2 { // each daemon has it at the same path
		if err := push(t.Context(), y.at.dir); err != nil {
			t.Fatal(err)
		}
		if got := <-pushed; got != "/v1/push/o/r/git-receive-pack pack" {
			t.Errorf("the broker gets %q", got)
		}
		y.at.stop(false)
		// A daemon that is killed leaves it there.
		if err := os.WriteFile(gatePath(y.at.dir), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		y.at.boot()
	}
	y.end()
}

// A push that is on its way ends before its daemon does.
func TestAPushIsNotCutWhenTheDaemonEnds(t *testing.T) {
	t.Parallel()
	v := newServer(t)
	y := newStory(t, v, quick, 1)
	arrived, answer := make(chan struct{}), make(chan struct{})
	v.all.Store("http", func(r *http.Request) {
		if r.Method == http.MethodPost {
			close(arrived)
			<-answer
		}
	})
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	pushed := make(chan error, 1)
	go func() { pushed <- push(t.Context(), y.at.dir) }()
	<-arrived
	over := make(chan struct{})
	go func() { y.at.stop(false); close(over) }()
	select {
	case <-over:
		t.Error("the daemon ended before the push")
	case <-time.After(200 * time.Millisecond):
	}
	close(answer)
	if err := <-pushed; err != nil {
		t.Error("the push failed: ", err)
	}
	<-over
	y.at.boot()
	y.end()
}

func TestTheAddressOfTheGateFitsASocket(t *testing.T) {
	t.Parallel()
	if path := gatePath("/" + strings.Repeat("a long way/", 20)); len(path) > 100 {
		t.Errorf("no socket can be at %s", path)
	}
}
