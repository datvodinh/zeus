package chat

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func call(tool, args string) *pb.CoordToolCall {
	return &pb.CoordToolCall{Wake: "wk_1", Project: "p1", Tool: tool, ArgsJson: args}
}

func TestCoordToolRefusesArgumentsThatAreNotJSON(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for _, args := range []string{"{", `{"text":`, `{"text":"a"`, "not json", `{"a":1}{`, "\x00\xff", strings.Repeat("[", 100000)} {
		out, err := s.coordTool(context.Background(), nil, call("post_message", args))
		if codeOf(err) != "bad_request" || out != "" {
			t.Errorf("args %.20q: got %q, %v; want bad_request", args, out, err)
		}
	}
}

func TestCoordToolTakesArgumentsOfTheWrongShapeAsMissing(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	for _, args := range []string{"", "{}", "null", `{"text":7}`, `{"text":["a"]}`, `{"text":{"a":1}}`, `{"text":null}`, `{"text":"  "}`} {
		out, err := s.coordTool(context.Background(), nil, call("post_message", args))
		if codeOf(err) != "bad_request" || !strings.Contains(err.Error(), "text is empty") || out != "" {
			t.Errorf("args %q: got %q, %v; want the empty text refusal", args, out, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("an empty post reached the chat: %+v", h.emits)
	}
}

func TestCoordToolRefusesAnUnknownTool(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for _, tool := range []string{"", "nonsense", "POST_MESSAGE", "sessions_send", "files_"} {
		out, err := s.coordTool(context.Background(), nil, call(tool, "{}"))
		if codeOf(err) != "not_found" || out != "" {
			t.Errorf("tool %q: got %q, %v; want not_found", tool, out, err)
		}
	}
}

func TestCoordToolPostsNoMessageWithAnArtifactTheProjectDoesNotHave(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	out, err := s.coordTool(context.Background(), nil, call("post_message", `{"text":"The plan is up","artifacts":["q4-plan"]}`))
	if codeOf(err) != "not_found" || !strings.Contains(err.Error(), "q4-plan") || out != "" {
		t.Fatalf("got %q, %v; want not_found naming the artifact", out, err)
	}
	if len(h.emits) != 0 {
		t.Fatalf("a message reached the chat: %+v", h.emits)
	}
}

func TestCoordToolPassesOnAHostError(t *testing.T) {
	t.Parallel()
	boom := errors.New("control side is away")
	s := unitCoordinator(&fakeHost{listErr: boom, projectsErr: boom})
	for _, tool := range []string{"usage", "fleet", "list_projects"} {
		if out, err := s.coordTool(context.Background(), nil, call(tool, "")); !errors.Is(err, boom) || out != "" {
			t.Errorf("%s: got %q, %v; want %v", tool, out, err, boom)
		}
	}
}

func TestCoordToolConnectionsNeverCarryValues(t *testing.T) {
	t.Parallel()
	h := &fakeHost{connections: []*pb.CredentialInfo{
		{Name: "stripe", Description: "payments", Keys: []*pb.CredentialKey{{Key: "STRIPE_KEY", Hint: "sk_…9f"}}, Hosts: []string{"api.stripe.com"}, Machines: []string{"box"}},
		{Name: "flags", Keys: []*pb.CredentialKey{{Key: "FLAG_A"}, {Key: "FLAG_B"}}},
		{Name: "bare"},
	}}
	out, err := unitCoordinator(h).coordTool(context.Background(), nil, call("connections", ""))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "sk_") {
		t.Fatalf("a key's hint reached the coordinator: %s", out)
	}
	var got struct {
		Connections []map[string]any
		How         string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Connections) != 3 {
		t.Fatalf("got %s (%v), want three connections", out, err)
	}
	if got.How == "" {
		t.Error("no line on how to use a connection")
	}
	stripe, flags, bare := got.Connections[0], got.Connections[1], got.Connections[2]
	if v, _ := stripe["variables"].([]any); len(v) != 1 || v[0] != "STRIPE_KEY" {
		t.Errorf("stripe variables: %v", stripe["variables"])
	}
	if v, _ := stripe["used_at"].([]any); len(v) != 1 || v[0] != "api.stripe.com" {
		t.Errorf("stripe used_at: %v", stripe["used_at"])
	}
	if v, _ := stripe["only_on"].([]any); len(v) != 1 || v[0] != "box" {
		t.Errorf("stripe only_on: %v", stripe["only_on"])
	}
	if _, ok := flags["used_at"]; ok {
		t.Error("a connection with no hosts lists hosts it is used at")
	}
	if _, ok := flags["only_on"]; ok {
		t.Error("a connection for every computer lists computers")
	}
	if v, ok := bare["variables"].([]any); !ok || len(v) != 0 {
		t.Errorf("a connection with no keys: variables = %#v, want an empty list", bare["variables"])
	}
}

func TestCoordToolRefusesAThreadThatDoesNotExist(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	for _, tool := range []string{"read_thread", "resume_thread", "message_thread"} {
		out, err := s.coordTool(context.Background(), nil, call(tool, `{"thread":"nowhere","text":"hi","since":"x"}`))
		if codeOf(err) != "not_found" || out != "" {
			t.Errorf("%s: got %q, %v; want not_found", tool, out, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("a call on an unknown thread wrote events: %+v", h.emits)
	}
}

func TestCoordToolRequestDecisionRefusesQuestionsItCannotRead(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	five := `{"questions":[` + strings.Repeat(`{"question":"q","options":["a","b"]},`, 4) + `{"question":"q","options":["a","b"]}]}`
	for name, args := range map[string]string{
		"nothing":        `{}`,
		"not a list":     `{"questions":"which?"}`,
		"empty list":     `{"questions":[]}`,
		"five questions": five,
		"no text":        `{"questions":[{"options":["a","b"]}]}`,
		"one option":     `{"question":"which?","options":["a"]}`,
	} {
		out, err := s.coordTool(context.Background(), nil, call("request_decision", args))
		if codeOf(err) != "bad_request" || out != "" {
			t.Errorf("%s: got %q, %v; want bad_request", name, out, err)
		}
	}
}

func TestCoordToolReactNeedsAMessage(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	out, err := s.coordTool(context.Background(), nil, call("react", `{"message":"m1","emoji":"nope"}`))
	if codeOf(err) != "bad_request" || out != "" {
		t.Fatalf("got %q, %v; want bad_request for the emoji", out, err)
	}
}
