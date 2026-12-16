package projects

import (
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// single-writer: the writer never commits over a version it has not seen. Instructions edited on the branch by hand,
// then saved in Settings before the writer looks again: the broker refuses its commit as stale, and the edit is held
// for you instead of written over. Put back, your newer save goes over it.
func TestWriterNeverOverwrites(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1h"}})
	_, app := b.Owner()
	app.Subscribe("inbox")
	pr := app.Do(create(&pb.ProjectCreate{Name: "Web", Repository: "acme/web", Instructions: "Be brief."})).GetProject().GetProject()
	onHost(t, b.GitHub, "Be brief.")

	b.GitHub.PutFile("acme/web", "zeus/integration", instructionsFile, "Write tests first.\n", "Edit the instructions by hand")
	if err := setInstructions(app, pr, "Be kind."); err != nil {
		t.Fatal(err)
	}
	card := kit.HeldChange(t, app, instructionsFile)
	if got, _ := b.GitHub.File("acme/web", "zeus/integration", instructionsFile); got != "Write tests first.\n" {
		t.Fatalf("the edit made by hand was written over: %q", got)
	}
	if got := projectRow(app, pr.Id).GetInstructions(); got != "Be kind." {
		t.Fatalf("the project's instructions: %q", got)
	}
	kit.Keep(t, app, card, false)
	onHost(t, b.GitHub, "Be kind.")
}
