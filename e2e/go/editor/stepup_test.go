package editor

import (
	"errors"
	"strings"
	"testing"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// An editor is a terminal on the computer, so opening one needs a passkey from a moment ago: without it the broker
// refuses with reason passkey and writes editor.refused; after step-up the same request opens it.
func TestOpeningTheEditorNeedsStepUp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Args: []string{"-editor", stack.Bin(t, "openvscode-server")}})
	id := machine(t, app, "dev-box").Id
	b.SQL(`UPDATE web_sessions SET stepup_at = now() - interval '5 minutes'`)

	_, err := app.Try(&pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: id}})
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "forbidden" || re.Reason != "passkey" || re.Message != "Confirm with your passkey to open an editor on dev-box" {
		t.Fatalf("opening without step-up: %v", err)
	}
	if rows := b.Strings(`SELECT detail->>'name' || ' ' || (detail->>'reason') FROM audit WHERE action = 'editor.refused'`); strings.Join(rows, ",") != "dev-box passkey" {
		t.Fatalf("audit has editor.refused for %v", rows)
	}
	if rows := b.Strings(`SELECT id::text FROM audit WHERE action = 'editor.open'`); len(rows) != 0 {
		t.Fatalf("a refused editor was written as opened: %v", rows)
	}

	app.StepUp()
	if s := open(t, app, id); s.GetId() == "" || s.GetUrl() == "" {
		t.Fatalf("after step-up the editor is %v", s)
	}
}
