package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters/acp/quirks"
)

// rec is what one fake agent run left behind: the lines it received, its environment, and what Setup was given.
type rec struct {
	log, env string

	mu       sync.Mutex
	setups   int
	home     string
	keyDir   string
	noTools  bool
	keys     map[string]string
	setupErr error
}

func (r *rec) setup() (home, keyDir string, noTools bool, keys map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.home, r.keyDir, r.noTools, r.keys
}

// newFake is an adapter whose agent is this test binary (fakeagent_test.go) and a spec that starts it.
func newFake(t *testing.T, name string, opts ...string) (Adapter, harness.Spec, *rec) {
	t.Helper()
	dir := t.TempDir()
	r := &rec{log: filepath.Join(dir, "wire.log"), env: filepath.Join(dir, "env.txt")}
	a := New(quirks.Agent{
		Name: name, Binary: os.Args[0], Args: []string{"acp", "--stdio"},
		KeyVars: map[string]string{"FAKE_API_KEY": "fakeprov"},
		Setup: func(home, keyDir string, noTools bool, keys map[string]string) (map[string]string, error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.setups++
			r.home, r.keyDir, r.noTools, r.keys = home, keyDir, noTools, keys
			return map[string]string{"FROM_SETUP": "yes"}, r.setupErr
		},
		Auth: func(keys map[string]string) string {
			if keys["fakeprov"] != "" {
				return "fake-key"
			}
			return ""
		},
	})
	work := filepath.Join(dir, "work")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatal(err)
	}
	s := harness.Spec{Cwd: work, HomeDir: filepath.Join(dir, "home"), Env: map[string]string{
		fakeVar: "agent", optsVar: strings.Join(opts, ","), logVar: r.log, envVar: r.env,
	}}
	return a, s, r
}

// start runs a session and ends it with the test.
func start(t *testing.T, a Adapter, s harness.Spec) harness.Process {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	p, err := a.Start(ctx, s)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		p.Kill()
		for range p.Items() {
		}
	})
	return p
}

// sent is the requests and notifications of one method the agent received, in order.
func (r *rec) sent(t *testing.T, method string) []fakeMsg {
	t.Helper()
	f, err := os.Open(r.log)
	if err != nil {
		t.Fatalf("the agent received nothing: %v", err)
	}
	defer func() { _ = f.Close() }()
	var out []fakeMsg
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var m fakeMsg
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Errorf("the adapter wrote a line that is not JSON: %q", sc.Text())
			continue
		}
		if !strings.Contains(sc.Text(), `"jsonrpc":"2.0"`) {
			t.Errorf("a line without jsonrpc 2.0: %s", sc.Text())
		}
		if m.Method == method {
			out = append(out, m)
		}
	}
	return out
}

// promptText is the text of the n-th session/prompt the agent received.
func (r *rec) promptText(t *testing.T, n int) string {
	t.Helper()
	ps := r.sent(t, "session/prompt")
	if len(ps) <= n {
		t.Fatalf("the agent received %d prompts, want more than %d", len(ps), n)
	}
	var p struct {
		Prompt []struct {
			Type, Text string
		} `json:"prompt"`
	}
	if err := json.Unmarshal(ps[n].Params, &p); err != nil || len(p.Prompt) != 1 || p.Prompt[0].Type != "text" {
		t.Fatalf("prompt params %s: %v", ps[n].Params, err)
	}
	return p.Prompt[0].Text
}

// agentEnv is the arguments and the environment the agent process saw.
func (r *rec) agentEnv(t *testing.T) (args string, env map[string]string) {
	t.Helper()
	b, err := os.ReadFile(r.env)
	if err != nil {
		t.Fatalf("the agent never started: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	env = map[string]string{}
	for _, kv := range lines[1:] {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	return lines[0], env
}

// turns reads items until n turns have ended and the session is idle again, or the session ends.
func turns(t *testing.T, p harness.Process, n int) []harness.Item {
	t.Helper()
	var out []harness.Item
	deadline := time.After(60 * time.Second)
	ended := 0
	for {
		select {
		case it, open := <-p.Items():
			if !open {
				return out
			}
			out = append(out, it)
			if it.Event.GetTurnEnd() != nil {
				ended++
			}
			if ended == n && it.Event.GetSessionState().GetState() == "idle" {
				return out
			}
		case <-deadline:
			t.Fatalf("the session did not finish %d turns; got %d items", n, len(out))
		}
	}
}

func eventsOf(items []harness.Item) []*pb.StreamEvent {
	var out []*pb.StreamEvent
	for _, it := range items {
		if it.Event != nil {
			out = append(out, it.Event)
		}
	}
	return out
}

func reasons(items []harness.Item) string {
	var out []string
	for _, it := range items {
		if te := it.Event.GetTurnEnd(); te != nil {
			out = append(out, te.GetReason())
		}
	}
	return strings.Join(out, ",")
}

// said is every message text of the items, joined in order.
func said(t *testing.T, items []harness.Item) string {
	t.Helper()
	ids, text := spoken(t, eventsOf(items))
	var out []string
	for _, id := range ids {
		if strings.HasPrefix(id, "m:") {
			out = append(out, text[id])
		}
	}
	return strings.Join(out, "|")
}

// awaitSent waits until the agent has received n messages of a method: a cancel sent before the prompt it cancels
// reaches the agent is dropped by it.
func (r *rec) awaitSent(t *testing.T, method string, n int) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(r.log); err == nil && strings.Count(string(b), `"method":"`+method+`"`) >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("the agent did not receive %d %s", n, method)
}
