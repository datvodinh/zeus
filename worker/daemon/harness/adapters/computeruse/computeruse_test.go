package computeruse

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"example.com/app/worker/daemon/harness"
)

func TestAdapterIsBuiltIn(t *testing.T) {
	t.Parallel()
	if (Adapter{}).Name() != "computer-use" || (Adapter{}).Binary() != "" {
		t.Fatalf("got %q, %q", Adapter{}.Name(), Adapter{}.Binary())
	}
}

func TestStartRefusesWithoutAKeyOrAComputer(t *testing.T) {
	t.Parallel()
	call := func(context.Context, string, json.RawMessage) (harness.ToolResult, error) {
		return harness.ToolResult{}, nil
	}
	cases := []struct {
		name string
		spec harness.Spec
		want string
	}{
		{"no key", harness.Spec{Call: call}, "needs an Anthropic API key"},
		{"empty key", harness.Spec{Call: call, Env: map[string]string{"ANTHROPIC_API_KEY": ""}}, "needs an Anthropic API key"},
		{"no computer", harness.Spec{Env: map[string]string{"ANTHROPIC_API_KEY": "k"}}, "no computer to drive"},
	}
	for _, c := range cases {
		c.spec.HomeDir = t.TempDir()
		p, err := Adapter{}.Start(context.Background(), c.spec)
		if err == nil || !strings.Contains(err.Error(), c.want) || p != nil {
			t.Errorf("%s: got %v, %v", c.name, p, err)
		}
	}
}

func TestRequiredReadsEitherListShape(t *testing.T) {
	t.Parallel()
	cases := []struct {
		schema map[string]any
		want   []string
	}{
		{nil, nil},
		{map[string]any{}, nil},
		{map[string]any{"required": []string{"a", "b"}}, []string{"a", "b"}},
		{map[string]any{"required": []any{"a", 7, "b", nil}}, []string{"a", "b"}},
		{map[string]any{"required": "a"}, nil},
	}
	for _, c := range cases {
		if got := required(c.schema); !slices.Equal(got, c.want) {
			t.Errorf("required(%v) = %v, want %v", c.schema, got, c.want)
		}
	}
}

func TestTitleOfSaysWhatTheActionDoes(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, in, want string }{
		{"type", `{"text":"hello"}`, "type hello"},
		{"key", `{"text":"ctrl+c"}`, "key ctrl+c"},
		{"key", `{}`, "key"},
		{"left_click", `{"coordinate":[10,20]}`, "left click at 10, 20"},
		{"double_click", `{"coordinate":[1.5,2]}`, "double click at 1.5, 2"},
		{"right_click", `{"coordinate":[1]}`, "right click"},
		{"right_click", `{"coordinate":"x"}`, "right click"},
		{"screenshot", `{}`, "screenshot"},
		{"post_progress", `not json`, "post progress"},
		{"scroll", ``, "scroll"},
	}
	for _, c := range cases {
		if got := titleOf(c.name, json.RawMessage(c.in)); got != c.want {
			t.Errorf("titleOf(%q, %s) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestPriceFollowsTheModelFamily(t *testing.T) {
	t.Parallel()
	u := &anthropic.BetaUsage{InputTokens: 1_000_000, OutputTokens: 1_000_000}
	cases := map[string]float64{
		"claude-opus-5-5":          24,
		"claude-opus-5-5-20260801": 24,
		"claude-fable-5-2":         48,
		"claude-mythos-5-2":        48,
		"claude-opus-4-8":          30,
		"claude-fable-4":           30,
		"claude-mythos-6":          30,
		"claude-sonnet-5":          12,
		"claude-haiku-5":           0.6,
		"something-else":           24,
		"":                         24,
	}
	for model, want := range cases {
		if got := price(model, u); math.Abs(got-want) > 1e-9 {
			t.Errorf("price(%q) = %v, want %v", model, got, want)
		}
	}
	cached := &anthropic.BetaUsage{InputTokens: 1000, CacheCreationInputTokens: 2000, CacheReadInputTokens: 10_000, OutputTokens: 500}
	want := (1000*4.0 + 2000*4.0*1.25 + 10_000*4.0*0.05 + 500*20.0) / 1e6
	if got := price("claude-opus-5-5", cached); math.Abs(got-want) > 1e-12 {
		t.Errorf("price with cache = %v, want %v", got, want)
	}
	if got := price("claude-opus-5-5", &anthropic.BetaUsage{}); got != 0 {
		t.Errorf("price of nothing = %v", got)
	}
}

func TestShortCutsALongError(t *testing.T) {
	t.Parallel()
	if got := short(errors.New("brief")); got != "brief" {
		t.Errorf("got %q", got)
	}
	if got := short(errors.New(strings.Repeat("e", 5000))); len(got) != 300 {
		t.Errorf("got %d bytes", len(got))
	}
}

// screen records the daemon calls a proc makes and answers them.
type screen struct {
	mu    sync.Mutex
	calls []string
	fail  map[string]error
	reply harness.ToolResult
}

func (s *screen) call(_ context.Context, name string, in json.RawMessage) (harness.ToolResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, name+" "+string(in))
	if err := s.fail[name]; err != nil {
		return harness.ToolResult{}, err
	}
	return s.reply, nil
}

func (s *screen) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.calls)
}

func TestComputerTurnsEachMemberIntoTheDaemonsScreenAction(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, member, in string
		want             []string
	}{
		{"screenshot", "screenshot", `{}`, []string{"computer_screenshot null"}},
		{"left click", "left_click", `{"coordinate":[10,20]}`, []string{`computer_click {"button":"left","x":10,"y":20}`}},
		{"right click", "right_click", `{"coordinate":[1,2]}`, []string{`computer_click {"button":"right","x":1,"y":2}`}},
		{"double click", "double_click", `{"coordinate":[3,4]}`, []string{`computer_click {"button":"double","x":3,"y":4}`}},
		{"type", "type", `{"text":"hi \"there\""}`, []string{`computer_type {"text":"hi \"there\""}`}},
		{"key once", "key", `{"text":"Return"}`, []string{`computer_key {"keys":"Return"}`}},
		{"key repeated", "key", `{"text":"Down","repeat":3}`, slices.Repeat([]string{`computer_key {"keys":"Down"}`}, 3)},
		{"key repeat below one is once", "key", `{"text":"Down","repeat":-4}`, []string{`computer_key {"keys":"Down"}`}},
		{"key repeat is capped", "key", `{"text":"x","repeat":100000}`, slices.Repeat([]string{`computer_key {"keys":"x"}`}, 100)},
		{"scroll down", "scroll", `{"coordinate":[5,6],"scroll_direction":"down","scroll_amount":4}`, []string{`computer_scroll {"dy":4,"x":5,"y":6}`}},
		{"scroll up", "scroll", `{"coordinate":[5,6],"scroll_direction":"up","scroll_amount":4}`, []string{`computer_scroll {"dy":-4,"x":5,"y":6}`}},
		{"scroll without an amount moves one", "scroll", `{"coordinate":[5,6],"scroll_direction":"up"}`, []string{`computer_scroll {"dy":-1,"x":5,"y":6}`}},
		{"scroll without a place uses the middle", "scroll", `{"scroll_direction":"down"}`, []string{`computer_scroll {"dy":1,"x":0,"y":0}`}},
		{"malformed input is an empty action", "type", `{"text":`, []string{`computer_type {"text":""}`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := &screen{}
			p := &proc{spec: harness.Spec{Call: s.call}}
			if _, err := p.computer(context.Background(), c.member, json.RawMessage(c.in)); err != nil {
				t.Fatal(err)
			}
			if got := s.seen(); !slices.Equal(got, c.want) {
				t.Errorf("calls = %q\nwant    %q", got, c.want)
			}
		})
	}
}

func TestComputerRefusesWhatItCannotCarryOut(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, member, in, want string }{
		{"click without a coordinate", "left_click", `{}`, "give a coordinate to click"},
		{"click with one number", "double_click", `{"coordinate":[4]}`, "give a coordinate to click"},
		{"sideways scroll", "scroll", `{"coordinate":[1,1],"scroll_direction":"left"}`, "scrolls up and down only"},
		{"scroll without a direction", "scroll", `{"coordinate":[1,1]}`, "scrolls up and down only"},
		{"a member that is switched off", "mouse_move", `{"coordinate":[1,1]}`, "mouse_move is not available on this computer"},
		{"zoom", "zoom", `{}`, "zoom is not available on this computer"},
		{"an unknown member", "teleport", `{}`, "teleport is not available on this computer"},
		{"an empty member", "", `{}`, " is not available on this computer"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := &screen{}
			p := &proc{spec: harness.Spec{Call: s.call}}
			_, err := p.computer(context.Background(), c.member, json.RawMessage(c.in))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
			if got := s.seen(); len(got) != 0 {
				t.Errorf("the screen was still touched: %q", got)
			}
		})
	}
}

func TestComputerPassesOnTheScreensErrorAndStopsRepeatingAKey(t *testing.T) {
	t.Parallel()
	boom := errors.New("the screen is locked")
	s := &screen{fail: map[string]error{"computer_key": boom, "computer_click": boom}}
	p := &proc{spec: harness.Spec{Call: s.call}}
	if _, err := p.computer(context.Background(), "key", json.RawMessage(`{"text":"a","repeat":5}`)); !errors.Is(err, boom) {
		t.Fatalf("key err = %v", err)
	}
	if got := s.seen(); len(got) != 1 {
		t.Errorf("the key was pressed %d times after it failed", len(got))
	}
	if _, err := p.computer(context.Background(), "left_click", json.RawMessage(`{"coordinate":[1,2]}`)); !errors.Is(err, boom) {
		t.Fatalf("click err = %v", err)
	}
}

func TestScrollWithoutAPlaceUsesTheMiddleOfTheLastScreenSeen(t *testing.T) {
	t.Parallel()
	s := &screen{reply: harness.ToolResult{Image: []byte("jpeg"), Width: 1280, Height: 800}}
	p := &proc{spec: harness.Spec{Call: s.call}}
	r, err := p.computer(context.Background(), "screenshot", nil)
	if err != nil || string(r.Image) != "jpeg" {
		t.Fatalf("screenshot = %v, %v", r, err)
	}
	if _, err := p.computer(context.Background(), "scroll", json.RawMessage(`{"scroll_direction":"down","scroll_amount":2}`)); err != nil {
		t.Fatal(err)
	}
	if got := s.seen(); len(got) != 2 || got[1] != `computer_scroll {"dy":2,"x":640,"y":400}` {
		t.Fatalf("calls = %q", got)
	}
}

func TestWaitReturnsAtOnceWhenTheTurnIsStopped(t *testing.T) {
	t.Parallel()
	p := &proc{spec: harness.Spec{Call: (&screen{}).call}}
	r, err := p.computer(context.Background(), "wait", json.RawMessage(`{"duration":0}`))
	if err != nil || r.Text != "OK" {
		t.Fatalf("a zero wait = %v, %v", r, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.computer(ctx, "wait", json.RawMessage(`{"duration":100000}`)); !errors.Is(err, context.Canceled) {
		t.Fatalf("a stopped wait = %v", err)
	}
}
