package acp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

func TestStartOpensASessionAndStreamsItsFirstTurn(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt, s.SystemPrompt = "say", "Be brief."
	p := start(t, a, s)
	items := turns(t, p, 1)
	if items[0].Session != "s1" {
		t.Errorf("the first item is %v, want the session id s1", items[0])
	}
	evs := eventsOf(items)
	var order []string
	for _, ev := range evs {
		if len(order) == 0 || order[len(order)-1] != ev.GetId() {
			order = append(order, ev.GetId())
		}
	}
	if got, want := strings.Join(order, ","), "state,r:1:0,m:1:0,plan,t:c1,m:1:2,turn:1,state"; got != want {
		t.Errorf("events came as %s, want %s", got, want)
	}
	_, text := spoken(t, evs)
	if text["r:1:0"] != "thinking" || text["m:1:0"] != "Hello world" || text["m:1:2"] != "Done" {
		t.Errorf("spoken = %v", text)
	}
	if reasons(items) != "completed" {
		t.Errorf("turn ended %q", reasons(items))
	}
	if got, want := r.promptText(t, 0), "Instructions for this session:\nBe brief.\n\nsay"; got != want {
		t.Errorf("first prompt = %q, want %q", got, want)
	}
	var init struct {
		Version int `json:"protocolVersion"`
		Caps    struct {
			FS struct {
				Read  bool `json:"readTextFile"`
				Write bool `json:"writeTextFile"`
			} `json:"fs"`
			Terminal bool `json:"terminal"`
		} `json:"clientCapabilities"`
	}
	if err := json.Unmarshal(r.sent(t, "initialize")[0].Params, &init); err != nil {
		t.Fatal(err)
	}
	if init.Version != 1 || init.Caps.FS.Read || init.Caps.FS.Write || init.Caps.Terminal {
		t.Errorf("initialize offered %+v: files and terminals must stay on the agent's side", init)
	}
	var sess struct {
		Cwd     string `json:"cwd"`
		Servers []any  `json:"mcpServers"`
	}
	if err := json.Unmarshal(r.sent(t, "session/new")[0].Params, &sess); err != nil {
		t.Fatal(err)
	}
	if sess.Cwd != s.Cwd || sess.Servers == nil || len(sess.Servers) != 0 {
		t.Errorf("session/new params = %s", r.sent(t, "session/new")[0].Params)
	}
	if len(r.sent(t, "session/load"))+len(r.sent(t, "authenticate"))+len(r.sent(t, "session/set_config_option")) != 0 {
		t.Error("a plain start loaded a session, signed in or set a model")
	}
}

func TestStartRunsTheAgentWithItsArgumentsSetupAndWorkFolder(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt = "hi"
	s.Env["PLAIN_VAR"] = "kept"
	p := start(t, a, s)
	turns(t, p, 1)
	args, env := r.agentEnv(t)
	if args != "acp --stdio" {
		t.Errorf("arguments = %q", args)
	}
	if env["FROM_SETUP"] != "yes" || env["PLAIN_VAR"] != "kept" {
		t.Errorf("FROM_SETUP=%q PLAIN_VAR=%q", env["FROM_SETUP"], env["PLAIN_VAR"])
	}
	home, keyDir, noTools, keys := r.setup()
	if home != s.HomeDir || noTools || len(keys) != 0 {
		t.Errorf("Setup got home %q noTools %v keys %v", home, noTools, keys)
	}
	if filepath.Dir(keyDir) != s.HomeDir {
		t.Errorf("the key folder %q is not under the run's home %q", keyDir, s.HomeDir)
	}
	if st, err := os.Stat(s.HomeDir); err != nil || !st.IsDir() {
		t.Errorf("the home folder was not made: %v", err)
	}
}

func TestStartTakesProviderKeysOutOfTheEnvironmentAndSignsInWithThem(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "persons-own-openai")
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "persons-own-token")
	t.Setenv("ACP_TEST_PLAIN", "inherited")
	a, s, r := newFake(t, "fake")
	s.Prompt = "hi"
	s.Env["FAKE_API_KEY"] = "leased-secret"
	p := start(t, a, s)
	turns(t, p, 1)
	_, env := r.agentEnv(t)
	for _, k := range []string{"OPENAI_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN", "FAKE_API_KEY"} {
		if v, has := env[k]; has {
			t.Errorf("%s=%q reached the agent's environment", k, v)
		}
	}
	if env["ACP_TEST_PLAIN"] != "inherited" {
		t.Error("an ordinary variable did not reach the agent")
	}
	if _, _, _, keys := r.setup(); keys["fakeprov"] != "leased-secret" || len(keys) != 1 {
		t.Errorf("Setup got keys %v, want the leased key under its provider", keys)
	}
	auth := r.sent(t, "authenticate")
	if len(auth) != 1 || string(auth[0].Params) != `{"methodId":"fake-key"}` {
		t.Errorf("authenticate = %v", auth)
	}
}

func TestStartFailsWhenTheKeyIsRefused(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake", "authfail")
	s.Env["FAKE_API_KEY"] = "bad"
	_, err := a.Start(context.Background(), s)
	if err == nil || !strings.Contains(err.Error(), "the key was refused") {
		t.Fatalf("Start error = %v", err)
	}
	if n := len(r.sent(t, "session/new")); n != 0 {
		t.Errorf("a session was opened after the sign-in failed")
	}
}

func TestStartErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		opts string
		want string
	}{
		{"the agent dies before it answers", "initcrash", "fatal: config is broken"},
		{"the agent refuses the protocol", "initerror", "unsupported protocol version"},
		{"the agent cannot open a session", "newfail", "not signed in"},
	}
	for _, c := range cases {
		a, s, _ := newFake(t, "fake", c.opts)
		s.Prompt = "hi"
		p, err := a.Start(context.Background(), s)
		if err == nil {
			p.Kill()
			t.Errorf("%s: Start returned no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not say %q", c.name, err, c.want)
		}
	}
}

func TestStartFailsWhenTheBinaryIsMissing(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Binary = filepath.Join(t.TempDir(), "no-such-agent")
	_, err := a.Start(context.Background(), s)
	if err == nil || !strings.Contains(err.Error(), "start "+s.Binary) {
		t.Fatalf("Start error = %v", err)
	}
	if _, keyDir, _, _ := r.setup(); keyDir == "" {
		t.Error("Setup did not run")
	} else if _, err := os.Stat(keyDir); !os.IsNotExist(err) {
		t.Errorf("the key folder outlived the failed start: %v", err)
	}
}

func TestStartFailsWhenSetupFailsAndLeavesNoKeyFolder(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	r.setupErr = errors.New("cannot write the settings")
	_, err := a.Start(context.Background(), s)
	if err == nil || err.Error() != "cannot write the settings" {
		t.Fatalf("Start error = %v", err)
	}
	if _, keyDir, _, _ := r.setup(); keyDir == "" {
		t.Error("Setup did not run")
	} else if _, err := os.Stat(keyDir); !os.IsNotExist(err) {
		t.Errorf("the key folder outlived the failed setup: %v", err)
	}
	if _, err := os.Stat(r.env); !os.IsNotExist(err) {
		t.Error("the agent was started all the same")
	}
}

func TestStartFailsWhenTheHomeCannotBeMade(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake")
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.HomeDir = filepath.Join(blocker, "home")
	if _, err := a.Start(context.Background(), s); err == nil {
		t.Fatal("Start made a home under a file")
	}
}

func TestTheKeyFolderIsRemovedWhenTheAgentExits(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt = "hi"
	p := start(t, a, s)
	turns(t, p, 1)
	_, keyDir, _, _ := r.setup()
	if _, err := os.Stat(keyDir); err != nil {
		t.Fatalf("the key folder is gone while the agent runs: %v", err)
	}
	p.Kill()
	_ = p.Wait()
	if _, err := os.Stat(keyDir); !os.IsNotExist(err) {
		t.Errorf("the key folder outlived the agent: %v", err)
	}
}

func TestResumeLoadsTheSessionAndDropsItsReplayedHistory(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt, s.SystemPrompt, s.Resume = "hi", "Be brief.", "old-session"
	p := start(t, a, s)
	items := turns(t, p, 1)
	if items[0].Session != "old-session" {
		t.Errorf("session = %q, want the resumed one", items[0].Session)
	}
	if got := said(t, items); got != "echo: hi" {
		t.Errorf("said %q: the replayed history must not show again", got)
	}
	load := r.sent(t, "session/load")
	var lp struct {
		ID  string `json:"sessionId"`
		Cwd string `json:"cwd"`
	}
	if len(load) != 1 || json.Unmarshal(load[0].Params, &lp) != nil || lp.ID != "old-session" || lp.Cwd != s.Cwd {
		t.Errorf("session/load = %v", load)
	}
	if len(r.sent(t, "session/new")) != 0 {
		t.Error("a new session was opened although the old one loaded")
	}
	if got := r.promptText(t, 0); got != "hi" {
		t.Errorf("prompt = %q: a resumed session already has its instructions", got)
	}
}

func TestResumeFallsBackToANewSession(t *testing.T) {
	t.Parallel()
	for name, opt := range map[string]string{"the load fails": "loadfail", "the agent cannot load": "noload"} {
		a, s, r := newFake(t, "fake", opt)
		s.Prompt, s.SystemPrompt, s.Resume = "hi", "Be brief.", "old-session"
		p := start(t, a, s)
		items := turns(t, p, 1)
		if items[0].Session != "s1" {
			t.Errorf("%s: session = %q, want the new one", name, items[0].Session)
		}
		if got := said(t, items); got != "echo: hi" {
			t.Errorf("%s: said %q", name, got)
		}
		if !strings.HasPrefix(r.promptText(t, 0), "Instructions for this session:\nBe brief.") {
			t.Errorf("%s: the new session did not get its instructions", name)
		}
		if n := len(r.sent(t, "session/load")); (opt == "noload") != (n == 0) {
			t.Errorf("%s: session/load was sent %d times", name, n)
		}
	}
}

func TestStartGivesOurMCPServerInTheFormTheAgentTakes(t *testing.T) {
	t.Parallel()
	mcp := &harness.MCPServer{Name: "agent", URL: "http://127.0.0.1:1/mcp", Headers: map[string]string{"Authorization": "Bearer x"}, Command: "/shim", Args: []string{"a"}}
	for opt, want := range map[string]string{
		"http": `[{"headers":[{"name":"Authorization","value":"Bearer x"}],"name":"agent","type":"http","url":"http://127.0.0.1:1/mcp"}]`,
		"":     `[{"args":["a"],"command":"/shim","env":[],"name":"agent"}]`,
	} {
		a, s, r := newFake(t, "fake", opt)
		s.Prompt, s.MCP = "hi", mcp
		turns(t, start(t, a, s), 1)
		var sess struct {
			Servers json.RawMessage `json:"mcpServers"`
		}
		if err := json.Unmarshal(r.sent(t, "session/new")[0].Params, &sess); err != nil || string(sess.Servers) != want {
			t.Errorf("opts %q: mcpServers = %s, want %s", opt, sess.Servers, want)
		}
	}
}

func TestStartSetsTheModelBeforeTheFirstPrompt(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt, s.Model = "hi", "openai/gpt-x"
	turns(t, start(t, a, s), 1)
	set := r.sent(t, "session/set_config_option")
	if len(set) != 1 || string(set[0].Params) != `{"configId":"model","sessionId":"s1","value":"openai/gpt-x"}` {
		t.Errorf("set_config_option = %v", set)
	}
	if len(r.sent(t, "session/set_model")) != 0 {
		t.Error("the older set_model was sent although the config option worked")
	}
}

func TestSetModelFallsBackToTheOlderCall(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake", "noconfig")
	s.Prompt, s.Model = "hi", "m1"
	p := start(t, a, s)
	turns(t, p, 1)
	if err := p.SetModel(context.Background(), "m2"); err != nil {
		t.Fatalf("SetModel: %v", err)
	}
	set := r.sent(t, "session/set_model")
	if len(set) != 2 || string(set[0].Params) != `{"modelId":"m1","sessionId":"s1"}` || string(set[1].Params) != `{"modelId":"m2","sessionId":"s1"}` {
		t.Errorf("set_model = %v", set)
	}
}

func TestStartFailsWhenTheAgentTakesNoModel(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake", "noconfig", "nosetmodel")
	s.Prompt, s.Model = "hi", "m1"
	_, err := a.Start(context.Background(), s)
	if err == nil || !strings.Contains(err.Error(), "set model m1") {
		t.Fatalf("Start error = %v", err)
	}
	if len(r.sent(t, "session/prompt")) != 0 {
		t.Error("a prompt went out on the wrong model")
	}
}

func TestStartGivesUpWhenItsContextEndsBeforeTheAgentAnswers(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake")
	// A login fake never answers initialize: it stands in for an agent that hangs at start.
	s.Env[fakeVar], s.Env[loginVar] = "login", "silent"
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	began := time.Now()
	p, err := a.Start(ctx, s)
	if err == nil {
		p.Kill()
		t.Fatal("Start returned no error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Start error = %v, want the deadline", err)
	}
	if time.Since(began) > 30*time.Second {
		t.Errorf("Start took %v to give up", time.Since(began))
	}
}
