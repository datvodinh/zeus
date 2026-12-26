package holder

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/keeper/apart"
)

// TestMain lets the test binary stand in for a sidecar whose screen is the text that was typed on it.
func TestMain(m *testing.M) {
	if len(os.Args) != 3 || os.Args[1] != "sidecar" {
		os.Exit(m.Run())
	}
	typed := ""
	for in := bufio.NewScanner(os.Stdin); in.Scan(); {
		var q call
		_ = json.Unmarshal(in.Bytes(), &q)
		a := answer{ID: q.ID, Result: q.Params}
		switch q.Method {
		case "start":
			a.Result = json.RawMessage(`{"width":3,"height":2}`)
			if os.Args[2] != "" {
				a = answer{ID: q.ID, Error: os.Args[2]}
			}
		case "type":
			_ = json.Unmarshal(q.Params, &typed)
		case "typed":
			a.Result, _ = json.Marshal(typed)
		}
		b, _ := json.Marshal(&a)
		fmt.Println(string(b))
		if q.Method == "stop" {
			return
		}
	}
}

// held is a holder that is a part of this process, whose seconds are short.
func held(t *testing.T, fails string, with func(h *holder)) (b *Box, over <-chan struct{}) {
	t.Helper()
	//nolint:usetesting // a unix socket path has room for about 100 bytes, and t.TempDir is longer than that on macOS
	root, err := os.MkdirTemp("", "h")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	if b, err = create(root, "r1", []string{os.Args[0], "sidecar", fails}); err != nil {
		t.Fatal(err)
	}
	h, ends := newHolder(b, slog.New(slog.DiscardHandler)), make(chan struct{})
	h.beat, h.unknown = 5*time.Millisecond, 1<<20
	with(h)
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(func() { stop(); <-ends })
	go func() {
		defer close(ends)
		if err := h.keep(ctx, &apart.Mark{}); err != nil {
			t.Error(err)
		}
	}()
	for !b.Answers() {
		time.Sleep(time.Millisecond)
	}
	return b, ends
}

func in(t *testing.T, what string, ends <-chan struct{}) {
	t.Helper()
	select {
	case <-ends:
	case <-time.After(20 * time.Second):
		t.Fatalf("not in time: %s", what)
	}
}

// Nobody ends a desktop whose daemon does not come back, or that only a daemon that is gone knew of.
func TestAHolderEndsWhenNobodyComes(t *testing.T) {
	t.Parallel()
	t.Run("ever", func(t *testing.T) {
		t.Parallel()
		_, over := held(t, "", func(h *holder) { h.unknown = 3 })
		in(t, "its end", over)
	})
	t.Run("any more", func(t *testing.T) {
		t.Parallel()
		b, over := held(t, "", func(h *holder) { h.unknown, h.alone = 200, 260 })
		c, err := b.Desktop(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(1500 * time.Millisecond) // more of its seconds than either
		if err := c.Call(t.Context(), "type", "still here", nil); err != nil {
			t.Fatal(err)
		}
		c.Leave()
		left := time.Now()
		in(t, "its end", over)
		if waited := time.Since(left); waited < 1150*time.Millisecond {
			t.Errorf("it waited only %s", waited)
		}
	})
	t.Run("and its box is removed", func(t *testing.T) {
		t.Parallel()
		b, over := held(t, "", func(*holder) {})
		c, err := b.Desktop(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		c.Leave()
		if err := b.Remove(); err != nil {
			t.Fatal(err)
		}
		in(t, "its end", over)
	})
}

// Two daemons are there for a moment while one takes over from the other, and each hears what it asked for.
func TestTwoDaemonsAtOnce(t *testing.T) {
	t.Parallel()
	b, over := held(t, "", func(*holder) {})
	one, err := b.Desktop(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	two, err := b.Desktop(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := one.Call(t.Context(), "type", "a word", nil); err != nil {
		t.Fatal(err)
	}
	one.Leave()
	var typed string
	if err := two.Call(t.Context(), "typed", nil, &typed); err != nil || typed != "a word" || two.W != 3 || two.H != 2 {
		t.Fatalf("it is %dx%d with %q on it, %v", two.W, two.H, typed, err)
	}
	b.End()
	in(t, "its end", over)
	in(t, "the end of the line", two.Done())
}

// Why a desktop does not start is said to the daemon that asked for it, and to one that comes later.
func TestADesktopThatDoesNotStart(t *testing.T) {
	t.Parallel()
	b, over := held(t, "no container runtime", func(*holder) {})
	for range 2 {
		if c, err := b.Desktop(t.Context()); err == nil || !strings.HasSuffix(err.Error(), "no container runtime") {
			t.Fatalf("Desktop = %v, %v", c, err)
		}
	}
	b.End()
	in(t, "its end", over)
}
