package late

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAFileInTheRepositoryIsNamedAndNotCopied(t *testing.T) {
	t.Parallel()
	late := Rows{"project_files": {
		json.RawMessage(`{"path":"notes/late.md","blob":"git:2f1c","size":12}`),
		json.RawMessage(`{"path":"cover.png","blob":"b-7a","size":40}`),
	}}
	r := Build(Took{}, "linux-01", late, late)
	if len(r.Files) != 1 || r.Files[0].Path != "cover.png" {
		t.Fatalf("files beside the report: %+v", r.Files)
	}
	text := string(r.Text)
	for _, want := range []string{"notes/late.md, 12 bytes: in the repository at", "cover.png, 40 bytes: beside this report at files/cover.png"} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
}
