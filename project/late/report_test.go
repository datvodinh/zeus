package late

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"example.com/app/project/state"
)

// single-writer: a text file written after the copy is not the project's until it is merged. Its bytes go beside the
// report when they still waited for the writer's commit; one committed before the takeover is named, as the Inbox
// holds it; a binary goes beside the report from its blob.
func TestLateFilesGoBesideTheReportOrAreNamedOnTheBranch(t *testing.T) {
	t.Parallel()
	body := []byte("written late")
	sha := state.BlobSHA(body)
	all := Rows{"state_changes": {
		json.RawMessage(`{"path":".zeus/files/notes/late.md","body":"\\x` + hex.EncodeToString(body) + `","deleted":false}`),
		json.RawMessage(`{"path":".zeus/files/gone.md","body":"\\x","deleted":true}`),
	}}
	late := Rows{"project_files": {
		json.RawMessage(`{"path":"notes/late.md","blob":"git:` + sha + `","size":12}`),
		json.RawMessage(`{"path":"notes/pushed.md","blob":"git:2f1c","size":5}`),
		json.RawMessage(`{"path":"cover.png","blob":"b-7a","size":40}`),
	}}
	all["project_files"] = late["project_files"]
	r := Build(Took{}, "linux-01", all, late)
	if len(r.Files) != 2 || r.Files[0].Path != "cover.png" || r.Files[0].Blob != "b-7a" ||
		r.Files[1].Path != "notes/late.md" || string(r.Files[1].Body) != "written late" || r.Files[1].Blob != "" {
		t.Fatalf("files beside the report: %+v", r.Files)
	}
	text := string(r.Text)
	for _, want := range []string{
		"notes/late.md, 12 bytes: beside this report at files/notes/late.md",
		"notes/pushed.md, 5 bytes: committed to the branch at .zeus/files/notes/pushed.md before the takeover",
		"cover.png, 40 bytes: beside this report at files/cover.png",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "state_changes") {
		t.Errorf("the writer's waiting changes are counted as records:\n%s", text)
	}
}

// What was said to an agent and reached none is named with its thread; what the app itself has it do is not a message.
func TestLateMessagesForAnAgentAreInTheReport(t *testing.T) {
	t.Parallel()
	rows := Rows{"agent_mail": {
		json.RawMessage(`{"agent":"th_1","n":1,"id":"goal","item":{"id":"goal","text":"Build the shop"}}`),
		json.RawMessage(`{"agent":"th_1","n":2,"id":"i2","item":{"id":"i2","from":"human","text":"Make the door red"}}`),
		json.RawMessage(`{"agent":"th_1","n":3,"id":"i3","item":{"id":"i3","from":"human","do":"stop"}}`),
	}}
	text := string(Build(Took{}, "linux-01", rows, rows).Text)
	if !strings.Contains(text, "## Messages waiting for an agent\n\n- in thread th_1: Make the door red\n") {
		t.Errorf("the message is not in the report:\n%s", text)
	}
	if strings.Contains(text, "Build the shop") || strings.Contains(text, "agent_mail") {
		t.Errorf("the app's own words are in the report, or the messages are counted once more:\n%s", text)
	}
}
