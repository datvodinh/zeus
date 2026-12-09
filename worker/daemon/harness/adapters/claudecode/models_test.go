package claudecode

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

func modelsSpec(t *testing.T, reply string) (harness.Spec, string) {
	t.Helper()
	spec, dir := fakeSpec(t, "models")
	spec.Env[fakeReply] = reply
	return spec, dir
}

func TestModelsListsWhatTheCLIAnswersToInitialize(t *testing.T) {
	t.Parallel()
	spec, dir := modelsSpec(t, `{"type":"control_response","response":{"subtype":"success","request_id":"models","response":{
		"claude_code_version":"2.1.0","models":[
		{"value":"default","displayName":"Default (recommended)","description":"The usual one","supportedEffortLevels":["low","high"]},
		{"value":"","displayName":"No id"},
		{"value":"opus","displayName":"  "}]}}}`)
	spec.Env[fakeReply] = strings.ReplaceAll(spec.Env[fakeReply], "\n", "")
	home := t.TempDir()
	spec.HomeDir = home
	models, version, err := Adapter{}.Models(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if version != "2.1.0" {
		t.Errorf("version = %q", version)
	}
	if len(models) != 2 {
		t.Fatalf("want two models (the one without an id left out), got %v", models)
	}
	d, o := models[0], models[1]
	if d.GetId() != "default" || d.GetName() != "Default (recommended)" || d.GetDescription() != "The usual one" || !d.GetIsDefault() ||
		d.GetProvider() != "Anthropic" || !slices.Equal(d.GetEfforts(), []string{"low", "high"}) {
		t.Errorf("default = %v", d)
	}
	if o.GetId() != "opus" || o.GetName() != "opus" || o.GetIsDefault() {
		t.Errorf("opus = %v", o)
	}
	st := readStarted(t, dir)
	if st.Home != home || st.MCP != `{"mcpServers":{}}` || !slices.Contains(st.Args, "--strict-mcp-config") {
		t.Errorf("the CLI started with %+v", st)
	}
}

func TestModelsReportsTheCLIsRefusal(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, reply, want string }{
		{"with a reason", `{"type":"control_response","response":{"subtype":"error","request_id":"models","error":"not signed in"}}`, "not signed in"},
		{"without a reason", `{"type":"control_response","response":{"subtype":"error","request_id":"models"}}`, "claude code refused the initialize request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			spec, _ := modelsSpec(t, c.reply)
			models, _, err := Adapter{}.Models(context.Background(), spec)
			if err == nil || err.Error() != c.want || models != nil {
				t.Fatalf("got %v, %v; want %q", models, err, c.want)
			}
		})
	}
}

func TestModelsFailsWhenTheCLIExitsWithoutAnAnswer(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "silent-crash")
	_, _, err := Adapter{}.Models(context.Background(), spec)
	if err == nil || err.Error() != "claude code exited before listing its models" {
		t.Fatalf("err = %v", err)
	}
}

func TestModelsStopsWaitingWhenTheCallerGivesUp(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "hang")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	done := make(chan error, 1)
	go func() {
		_, _, err := Adapter{}.Models(ctx, spec)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "did not list its models") {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("Models kept waiting after its context ended")
	}
}

func TestModelsSkipsLinesThatAreNotItsAnswer(t *testing.T) {
	t.Parallel()
	spec, _ := modelsSpec(t, `garbage`+"\n"+
		`{"type":"system","subtype":"init"}`+"\n"+
		`{"type":"control_response","response":{"subtype":"success","request_id":"other","response":{"models":[{"value":"wrong"}]}}}`+"\n"+
		`{"type":"control_response","response":{"subtype":"success","request_id":"models","response":{"models":[{"value":"right"}]}}}`)
	models, _, err := Adapter{}.Models(context.Background(), spec)
	if err != nil || len(models) != 1 || models[0].GetId() != "right" {
		t.Fatalf("got %v, %v", models, err)
	}
}

func TestModelsRefusesABinaryThatIsNotThere(t *testing.T) {
	t.Parallel()
	_, _, err := Adapter{}.Models(context.Background(), harness.Spec{Binary: filepath.Join(t.TempDir(), "no-such-claude")})
	if err == nil || !strings.Contains(err.Error(), "start ") {
		t.Fatalf("err = %v", err)
	}
}

func TestCmpFallsBackOnlyForBlankText(t *testing.T) {
	t.Parallel()
	if cmp("a", "b") != "a" || cmp("", "b") != "b" || cmp(" \t\n", "b") != "b" {
		t.Fatal("cmp picked the wrong side")
	}
}
