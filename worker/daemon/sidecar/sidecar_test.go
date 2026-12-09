package sidecar

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// fakeArg makes the test binary a sidecar instead of the tests: fakeArg, then how it behaves.
const fakeArg = "sidecar-fake"

func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == fakeArg {
		fakeSidecar(os.Args[2])
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeSidecar(mode string) {
	say := func(s string) { _, _ = os.Stdout.WriteString(s + "\n") }
	answer := func(id int64, result any) {
		b, _ := json.Marshal(map[string]any{"id": id, "result": result})
		say(string(b))
	}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		var m struct {
			ID     int64           `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		switch m.Method {
		case "start":
			switch mode {
			case "startfail":
				say(`{"id":1,"error":"no display"}`)
			case "startdies":
				os.Exit(1)
			case "startbad":
				say(`{"id":1,"result":"not a size"}`)
			default:
				say("a banner the sandbox printed")
				say(`{"id":999,"result":{"width":1,"height":1}}`)
				answer(m.ID, map[string]any{"width": 1280, "height": 800, "telemetry": os.Getenv("CUA_TELEMETRY")})
			}
		case "env":
			answer(m.ID, os.Getenv("CUA_TELEMETRY"))
		case "echo":
			answer(m.ID, m.Params)
		case "fail":
			say(`{"id":` + jsonInt(m.ID) + `,"error":"the screen is locked"}`)
		case "truncated":
			say(`{"id":` + jsonInt(m.ID) + `,"result":{"width":`)
			answer(m.ID, "after the cut line")
		case "huge":
			say(`{"id":` + jsonInt(m.ID) + `,"result":"` + strings.Repeat("z", 65<<20) + `"}`)
		case "die":
			os.Exit(0)
		case "hang":
		case "screenshot":
			var p map[string]int
			_ = json.Unmarshal(m.Params, &p)
			jpeg := "anBlZy1ieXRlcw=="
			if mode == "badjpeg" {
				jpeg = "not base64!"
			}
			answer(m.ID, map[string]any{"jpeg": jpeg, "width": p["max_width"], "height": p["quality"]})
		case "stop":
			answer(m.ID, nil)
			os.Exit(0)
		}
	}
}

func jsonInt(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func deadline(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func started(t *testing.T, mode string) *Client {
	t.Helper()
	c, err := Start(deadline(t), []string{os.Args[0], fakeArg, mode})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(c.Close)
	return c
}

func TestStartRunsTheSandboxAndTakesItsScreenSize(t *testing.T) {
	t.Parallel()
	c := started(t, "ok")
	if c.W != 1280 || c.H != 800 {
		t.Fatalf("screen = %dx%d, want 1280x800: lines that answer no call must be skipped", c.W, c.H)
	}
	var telemetry string
	if err := c.Call(deadline(t), "env", nil, &telemetry); err != nil || telemetry != "0" {
		t.Fatalf("the sandbox ran with CUA_TELEMETRY=%q (%v), want 0", telemetry, err)
	}
}

func TestStartRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		command []string
		want    string
	}{
		{"no command", nil, "no sidecar command configured"},
		{"a command that does not exist", []string{os.Args[0] + "-missing"}, ""},
		{"a sandbox that reports an error", []string{os.Args[0], fakeArg, "startfail"}, "sandbox did not start: no display"},
		{"a sandbox that exits", []string{os.Args[0], fakeArg, "startdies"}, "sandbox did not start: sandbox exited"},
		{"a sandbox that answers with no size", []string{os.Args[0], fakeArg, "startbad"}, "sandbox did not start"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			cl, err := Start(deadline(t), c.command)
			if err == nil {
				cl.Close()
				t.Fatal("Start returned a client")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Start = %q, want it to say %q", err, c.want)
			}
		})
	}
}

func TestCallSendsParamsAndDecodesTheResult(t *testing.T) {
	t.Parallel()
	c := started(t, "ok")
	var out struct {
		X    int    `json:"x"`
		Text string `json:"text"`
	}
	if err := c.Call(deadline(t), "echo", map[string]any{"x": 7, "text": "line\nbreak"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.X != 7 || out.Text != "line\nbreak" {
		t.Fatalf("echo = %+v", out)
	}
	if err := c.Call(deadline(t), "echo", map[string]any{"x": 1}, nil); err != nil {
		t.Fatalf("a call that wants no result: %v", err)
	}
	var wrong int
	if err := c.Call(deadline(t), "echo", map[string]any{"x": 1}, &wrong); err == nil {
		t.Fatal("a result of the wrong shape was decoded without an error")
	}
}

func TestCallReturnsTheSandboxesError(t *testing.T) {
	t.Parallel()
	c := started(t, "ok")
	if err := c.Call(deadline(t), "fail", nil, nil); err == nil || err.Error() != "the screen is locked" {
		t.Fatalf("Call = %v", err)
	}
}

func TestCallsRunSideBySideAndEachGetsItsOwnAnswer(t *testing.T) {
	t.Parallel()
	c := started(t, "ok")
	errs := make(chan string, 20)
	for i := range 20 {
		go func() {
			var out struct{ N int }
			err := c.Call(deadline(t), "echo", map[string]int{"n": i}, &out)
			switch {
			case err != nil:
				errs <- err.Error()
			case out.N != i:
				errs <- "the answer of another call"
			default:
				errs <- ""
			}
		}()
	}
	for range 20 {
		if e := <-errs; e != "" {
			t.Fatal(e)
		}
	}
}

func TestACutLineIsSkippedAndTheNextAnswerIsRead(t *testing.T) {
	t.Parallel()
	c := started(t, "ok")
	var out string
	if err := c.Call(deadline(t), "truncated", nil, &out); err != nil || out != "after the cut line" {
		t.Fatalf("Call = %q, %v", out, err)
	}
}

func TestALineOverTheLimitEndsTheSandboxWithoutAPanic(t *testing.T) {
	if testing.Short() {
		t.Skip("writes 65 MiB through a pipe")
	}
	t.Parallel()
	c, err := Start(deadline(t), []string{os.Args[0], fakeArg, "ok"})
	if err != nil {
		t.Fatal(err)
	}
	// Not Close: the sandbox is stuck writing the rest of its line, so it never reads the stop.
	t.Cleanup(func() {
		_ = c.cmd.Process.Kill()
		_ = c.cmd.Wait()
	})
	var out string
	if err := c.Call(deadline(t), "huge", nil, &out); err == nil || err.Error() != "sandbox exited" {
		t.Fatalf("Call = %v (%d bytes), want the sandbox to count as exited", err, len(out))
	}
}

func TestCallFailsWhenTheSandboxExitsOrTheContextEnds(t *testing.T) {
	t.Parallel()
	c := started(t, "ok")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := c.Call(ctx, "hang", nil, nil); err != context.DeadlineExceeded { //nolint:errorlint // Call returns the context's error as it is
		t.Fatalf("a call the sandbox never answers = %v", err)
	}
	if err := c.Call(deadline(t), "die", nil, nil); err == nil || err.Error() != "sandbox exited" {
		t.Fatalf("a call the sandbox died on = %v", err)
	}
	if err := c.Call(deadline(t), "echo", nil, nil); err == nil {
		t.Fatal("a call to a dead sandbox succeeded")
	}
}

func TestScreenshotDecodesTheJPEGAndPassesItsLimits(t *testing.T) {
	t.Parallel()
	c := started(t, "ok")
	b, w, h, err := c.Screenshot(deadline(t), 60, 1024)
	if err != nil || string(b) != "jpeg-bytes" {
		t.Fatalf("Screenshot = %q, %v", b, err)
	}
	if w != 1024 || h != 60 {
		t.Fatalf("the sandbox was asked for max_width %d and quality %d, want 1024 and 60", w, h)
	}
	bad := started(t, "badjpeg")
	if _, _, _, err := bad.Screenshot(deadline(t), 60, 1024); err == nil {
		t.Fatal("a screenshot that is not base64 was returned without an error")
	}
	if err := c.Call(deadline(t), "die", nil, nil); err == nil {
		t.Fatal("the sandbox did not exit")
	}
	if _, _, _, err := c.Screenshot(deadline(t), 60, 1024); err == nil {
		t.Fatal("a screenshot of a dead sandbox succeeded")
	}
}

func TestCloseStopsTheSandboxAndCanFollowItsExit(t *testing.T) {
	t.Parallel()
	c, err := Start(deadline(t), []string{os.Args[0], fakeArg, "ok"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		c.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("Close did not return")
	}
	if c.cmd.ProcessState == nil || !c.cmd.ProcessState.Exited() {
		t.Fatal("the sandbox process is still running after Close")
	}
	if err := c.Call(deadline(t), "echo", nil, nil); err == nil {
		t.Fatal("a call after Close succeeded")
	}
}
