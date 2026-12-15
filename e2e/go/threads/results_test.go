package threads

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A thread's result is a pull request or a link (D16 of git-source-of-truth): report_output with a file is
// refused and tells the agent to open a pull request, and nothing of the file reaches the thread or the project's
// files; the pull request and the link go through.
func TestResultsAreNotFiles(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Results")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "build-box", Role: "code", Scenario: `{"rules":[
	 {"match":["start:"],"steps":[
	   {"tool":"Write","input":{"file_path":"report.md","content":"# Report"}},
	   {"mcp":"report_output","args":{"kind":"file","name":"report.md","url":"report.md"}},
	   {"mcp":"report_output","args":{"kind":"file","name":"q3","url":"project:reports/q3.md"}},
	   {"mcp":"report_output","args":{"kind":"pr","name":"#7 Report","url":"https://example.com/acme/web/pull/7"}},
	   {"mcp":"report_output","args":{"name":"Dashboard","url":"https://example.com/dash"}},
	   {"text":"Opened the pull request."}]}
	]}`})
	th := kit.StartThread(t, app, pr.Id, "start: write the report")
	kit.WaitFinished(t, app, th.Id, 1)

	var refused, passed int
	for _, call := range kit.Calls(m.Calls(), "mcp") {
		if call["tool"] != "report_output" {
			continue
		}
		res, _ := call["result"].(string)
		switch {
		case call["is_error"] == true && strings.Contains(res, "open_pull_request"):
			refused++
		case call["is_error"] != true:
			passed++
		default:
			t.Errorf("report_output failed without saying what to do: %v", call)
		}
	}
	if refused != 2 || passed != 2 {
		t.Fatalf("%d refused, %d went through: %s", refused, passed, m.Calls())
	}
	kinds := map[string]string{}
	stack.Eventually(t, 10*time.Second, "both outputs on the thread", func() bool {
		for _, ev := range app.Events("thread:" + th.Id) {
			if o := ev.GetOutputAdded().GetOutput(); o != nil {
				kinds[o.Name] = o.Kind
			}
		}
		return len(kinds) == 2
	})
	if kinds["#7 Report"] != "pr" || kinds["Dashboard"] != "link" {
		t.Fatalf("outputs %v", kinds)
	}
	for _, f := range app.Do(&pb.Request_FilesList{FilesList: &pb.FilesList{Project: pr.Id, Recursive: true}}).GetFiles().GetFiles() {
		if strings.HasPrefix(f.Path, "outputs/") || strings.HasPrefix(f.Path, "reports/") {
			t.Fatalf("a refused file reached the project's files: %s", f.Path)
		}
	}
}
