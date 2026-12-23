package toolsock

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func sockPath(t *testing.T) string {
	t.Helper()
	//nolint:usetesting // a unix socket path has room for about 100 bytes, and t.TempDir is longer than that on macOS
	dir, err := os.MkdirTemp("", "ts")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return filepath.Join(dir, "s.sock")
}

func listen(t *testing.T, h Handler) *Server {
	t.Helper()
	s, err := Listen(context.Background(), sockPath(t), h)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestSocketIsOpenToItsOwnerOnlyAndGoneAfterClose(t *testing.T) {
	t.Parallel()
	s := listen(t, func(context.Context, Request) Response { return Response{} })
	st, err := os.Stat(s.Path())
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no such modes: there the folder it is in is only its owner's.
	if st.Mode().Perm() != 0o600 && runtime.GOOS != "windows" {
		t.Fatalf("socket mode is %o, want 600", st.Mode().Perm())
	}
	s.Close()
	if _, err := os.Stat(s.Path()); !os.IsNotExist(err) {
		t.Fatalf("the socket is still there after Close: %v", err)
	}
	if _, err := Call(t.Context(), s.Path(), Request{Op: "tool"}, time.Second); err == nil {
		t.Fatal("a call after Close was answered")
	}
}

func TestListenFailsWhereNoSocketCanBeMade(t *testing.T) {
	t.Parallel()
	if _, err := Listen(context.Background(), filepath.Join(t.TempDir(), "no", "such", "dir", "s.sock"), nil); err == nil {
		t.Fatal("Listen made a socket in a folder that does not exist")
	}
}

func TestServerAnswersBadRequestToALineThatIsNotJSONAndKeepsTheConnection(t *testing.T) {
	t.Parallel()
	s := listen(t, func(_ context.Context, r Request) Response { return Response{Text: "op " + r.Op} })
	c, err := net.Dial("unix", s.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	r := bufio.NewReader(c)
	for _, tc := range []struct{ line, text, err string }{
		{"not json\n", "", "bad request"},
		{`{"op":"tool"` + "\n", "", "bad request"},
		{`{"op":5}` + "\n", "", "bad request"},
		{`{"op":"hook","args":` + strings.Repeat("[", 10_000) + "\n", "", "bad request"},
		{`{"op":"hook"}` + "\n", "op hook", ""},
		{`{"op":"` + strings.Repeat("x", 1<<20) + `"}` + "\n", "op " + strings.Repeat("x", 1<<20), ""},
	} {
		if _, err := c.Write([]byte(tc.line)); err != nil {
			t.Fatal(err)
		}
		line, err := r.ReadBytes('\n')
		if err != nil {
			t.Fatal(err)
		}
		var res Response
		if err := json.Unmarshal(line, &res); err != nil {
			t.Fatal(err)
		}
		if res.Text != tc.text || res.Error != tc.err {
			t.Fatalf("line of %d bytes: answer text %d bytes, error %q; want error %q", len(tc.line), len(res.Text), res.Error, tc.err)
		}
	}
}

func TestServerAnswersCallsOnSeparateConnectionsAtTheSameTime(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	s := listen(t, func(_ context.Context, r Request) Response {
		if r.Tool == "slow" {
			<-release
		}
		return Response{Text: r.Tool}
	})
	var wg sync.WaitGroup
	wg.Go(func() {
		if res, err := Call(t.Context(), s.Path(), Request{Op: "tool", Tool: "slow"}, 10*time.Second); err != nil || res.Text != "slow" {
			t.Errorf("slow call = %+v, %v", res, err)
		}
	})
	if res, err := Call(t.Context(), s.Path(), Request{Op: "tool", Tool: "fast"}, 10*time.Second); err != nil || res.Text != "fast" {
		t.Fatalf("a call waited behind another connection's: %+v, %v", res, err)
	}
	close(release)
	wg.Wait()
}

func TestAHandlersContextEndsWhenTheOneThatAsksIsGone(t *testing.T) {
	t.Parallel()
	asked, over := make(chan struct{}), make(chan struct{})
	s := listen(t, func(ctx context.Context, r Request) Response {
		if r.Tool == "slow" {
			close(asked)
			<-ctx.Done()
			close(over)
		}
		return Response{Text: r.Tool}
	})
	ctx, cancel := context.WithCancel(t.Context())
	answered := make(chan error, 1)
	go func() {
		_, err := Call(ctx, s.Path(), Request{Op: "tool", Tool: "slow"}, time.Minute)
		answered <- err
	}()
	<-asked
	cancel()
	select {
	case <-over:
	case <-time.After(10 * time.Second):
		t.Fatal("the handler goes on")
	}
	if err := <-answered; err == nil {
		t.Fatal("a call that was given up has an answer")
	}
}

func TestAConnectionThatStaysAsksAgainAndAgain(t *testing.T) {
	t.Parallel()
	s := listen(t, func(ctx context.Context, r Request) Response {
		time.Sleep(time.Millisecond)
		return Response{Text: r.Tool, Error: fmt.Sprint(ctx.Err())}
	})
	c, err := net.Dial("unix", s.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	r := bufio.NewReader(c)
	// Two at once now and then: the second is there before the first has its answer.
	for n := range 50 {
		for range 1 + n%2 {
			_, _ = fmt.Fprintf(c, `{"op":"tool","tool":"%d"}`+"\n", n)
		}
		for range 1 + n%2 {
			line, err := r.ReadBytes('\n')
			if want := fmt.Sprintf(`{"text":"%d","error":"\u003cnil\u003e"}`+"\n", n); err != nil || string(line) != want {
				t.Fatalf("answer %d is %q (%v)", n, line, err)
			}
		}
	}
}

// answerWith serves one connection by hand: it reads a line and writes reply.
func answerWith(t *testing.T, reply string) string {
	t.Helper()
	path := sockPath(t)
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		_, _ = bufio.NewReader(c).ReadBytes('\n')
		_, _ = c.Write([]byte(reply))
	}()
	return path
}

func TestCallRefusesAnAnswerThatIsNotOneJSONLine(t *testing.T) {
	t.Parallel()
	for name, reply := range map[string]string{
		"not json":              "nope\n",
		"wrong type":            `{"text":5}` + "\n",
		"closed with no line":   "",
		"closed before the end": `{"text":"half`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res, err := Call(t.Context(), answerWith(t, reply), Request{Op: "tool"}, 5*time.Second)
			if err == nil {
				t.Fatalf("Call = %+v", res)
			}
		})
	}
}
