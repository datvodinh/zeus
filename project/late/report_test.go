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

// A waiting write the file's row has moved past is not the file's bytes: the row's version is named instead.
func TestAWaitingWriteOfOtherBytesIsNotTheFile(t *testing.T) {
	t.Parallel()
	all := Rows{"state_changes": {
		json.RawMessage(`{"path":".zeus/files/notes/late.md","body":"\\x` + hex.EncodeToString([]byte("older")) + `","deleted":false}`),
	}}
	late := Rows{"project_files": {json.RawMessage(`{"path":"notes/late.md","blob":"git:` + state.BlobSHA([]byte("newer")) + `","size":5}`)}}
	r := Build(Took{}, "linux-01", all, late)
	if len(r.Files) != 0 || !strings.Contains(string(r.Text), "notes/late.md, 5 bytes: committed to the branch") {
		t.Fatalf("files %+v, report:\n%s", r.Files, r.Text)
	}
}
