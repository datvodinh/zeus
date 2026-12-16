package threads

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestStartedByIsTheScheduleWheneverARunOfOneStartedIt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		a    StartArgs
		want string
	}{
		{"the coordinator", StartArgs{By: "coordinator"}, "coordinator"},
		{"you", StartArgs{By: "you"}, "you"},
		{"another thread", StartArgs{Parent: "th_1"}, ""},
		{"a schedule", StartArgs{ScheduleRun: "sr_1"}, "schedule"},
		{"a schedule, whatever else is said", StartArgs{ScheduleRun: "sr_1", By: "coordinator"}, "schedule"},
	}
	for _, c := range cases {
		if got := startedBy(c.a); got != c.want {
			t.Errorf("%s: startedBy = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPersonSaidQuotesEveryLineAndNamesTheAttachments(t *testing.T) {
	t.Parallel()
	if got := PersonSaid(nil); got != "" {
		t.Fatalf("no message gave %q, want nothing", got)
	}
	got := PersonSaid([]*pb.StartedFrom{
		{Text: "  Fix the export button.\nIt does nothing on Safari.  ", Files: []*pb.FileRef{{Path: "uploads/a.png"}, {Path: "uploads/b.png"}}},
		{Text: "Also add a test"},
	})
	want := "\n\nThe person's own words in the project chat, which this brief is for:" +
		"\n> Fix the export button.\n> It does nothing on Safari." +
		"\nAttached, in the project's files: uploads/a.png, uploads/b.png" +
		"\n> Also add a test"
	if got != want {
		t.Fatalf("PersonSaid =\n%q\nwant\n%q", got, want)
	}
}
