package onhost

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A project the broker held from before goes to its coordinator's computer once -records-on-host is on (ADR 0007):
// its chat, its thread and its file are there as they were, with the same place in each stream, the broker keeps
// none of it, and the project carries on from its computer.
func TestAProjectTheBrokerHeldGoesToItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	host := b.StartCoordinator(coordBasic)
	b.Pair(app, stack.MachineOpts{Name: "build-box", Role: "code", Scenario: workerBasic})
	pr := onHost(t, app, "Shop")
	chat := "chat:" + pr.Id

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Write hello into a file please"}})
	th := app.Wait(chat, 30*time.Second, "thread started", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil }).GetThreadStarted().Thread
	ts := "thread:" + th.Id
	kit.ChatSays(t, app, pr.Id, "Done: ")
	body, path := upload(t, b, br, pr.Id)
	stack.Eventually(t, 30*time.Second, "the coordinator is done", func() bool {
		return b.Strings(`SELECT count(*)::text FROM wakes WHERE state IN ('queued', 'running')`)[0] == "0"
	})
	if held := b.Strings(`SELECT count(*)::text FROM public.projects WHERE id = $1`, pr.Id); held[0] != "1" {
		t.Fatalf("the project in the broker before the switch: %s", held[0])
	}
	before := br.Open()
	chatWas, threadWas := read(before, chat), read(before, ts)
	if len(chatWas) < 3 || len(threadWas) < 3 {
		t.Fatalf("too little to carry: chat %v, thread %v", chatWas, threadWas)
	}

	b.RestartWith("-records-on-host")
	stack.Eventually(t, 90*time.Second, "the project left the broker's records", func() bool {
		return b.Strings(`SELECT count(*)::text FROM public.projects WHERE id = $1`, pr.Id)[0] == "0"
	})
	schema := b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_schema LIKE 'records\_%' AND table_name = 'projects'`)
	if len(schema) != 1 {
		t.Fatalf("one computer keeps records: %v", schema)
	}
	count := `(SELECT count(*) FROM %[1]s.projects)::text || ' ' || (SELECT count(*) FROM %[1]s.threads)::text || ' ' || (SELECT count(*) FROM %[1]s.runs)::text
		|| ' ' || (SELECT count(*) FROM %[1]s.wakes WHERE state IN ('queued', 'running'))::text || ' ' || (SELECT count(*) FROM %[1]s.project_files)::text
		|| ' ' || (SELECT count(*) FROM %[1]s.events WHERE stream <> 'projects' AND stream <> 'inbox' AND stream <> 'fleet' AND stream NOT LIKE 'machine:%%')::text`
	if ours := b.Strings(`SELECT ` + fmt.Sprintf(count, "public")); ours[0] != "0 0 0 0 0 0" {
		t.Fatalf("left in the broker (projects, threads, runs, open wakes, files, events): %s", ours[0])
	}
	if theirs := b.Strings(`SELECT (SELECT count(*) FROM ` + schema[0] + `.projects)::text || ' ' || (SELECT count(*) FROM ` + schema[0] + `.threads)::text`); theirs[0] != "1 1" {
		t.Fatalf("on the computer (projects, threads): %s", theirs[0])
	}
	if home := b.Strings(`SELECT count(*)::text FROM project_homes WHERE project_id = $1 AND project IS NOT NULL`, pr.Id); home[0] != "1" {
		t.Fatalf("the broker's note of where the project is: %s", home[0])
	}
	if n := stored(filepath.Join(b.DataDir, "blobs")); len(n) != 0 {
		t.Fatalf("the broker kept %d objects", len(n))
	}
	if n := stored(filepath.Join(host.State, "project", "blobs")); len(n) == 0 {
		t.Fatal("nothing stored on the project's computer")
	}

	// An app that opens now reads the same streams, event for event.
	after := br.Open()
	after.Subscribe("fleet", "inbox")
	if got := read(after, chat); !slices.Equal(got, chatWas) {
		t.Fatalf("the chat after the move:\n%v\nbefore:\n%v", got, chatWas)
	}
	if got := read(after, ts); !slices.Equal(got, threadWas) {
		t.Fatalf("the thread after the move:\n%v\nbefore:\n%v", got, threadWas)
	}
	var listed *pb.Project
	for _, p := range after.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == pr.Id {
			listed = p
		}
	}
	if listed == nil || listed.Name != "Shop" || listed.CoordinatorState != "ready" {
		t.Fatalf("the project in the list: %v", listed)
	}
	if list := after.Do(&pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: pr.Id}}).GetThreads().GetThreads(); len(list) != 1 || list[0].Id != th.Id {
		t.Fatalf("the project's threads: %v", list)
	}
	if got := download(t, b, br, pr.Id, path); !bytes.Equal(got, body) {
		t.Fatalf("the file after the move: %s", differs(got, body))
	}

	// The project carries on from its computer: a new message starts a second thread there.
	second := kit.StartThread(t, after, pr.Id, "Write hello file")
	if second.Id == th.Id {
		t.Fatal("the second thread is the first")
	}
	after.Wait("thread:"+second.Id, 60*time.Second, "second thread finished", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if ours := b.Strings(`SELECT ((SELECT count(*) FROM public.threads) + (SELECT count(*) FROM public.runs))::text`); ours[0] != "0" {
		t.Fatalf("threads and runs in the broker after the second thread: %s", ours[0])
	}
}

// upload puts a file larger than one piece of the tunnel into a project and returns what it holds and its path.
func upload(t *testing.T, b *stack.Broker, br *stack.Browser, project string) (body []byte, path string) {
	t.Helper()
	body = make([]byte, 1300<<10)
	_, _ = rand.Read(body)
	req, _ := http.NewRequest(http.MethodPost, b.URL+"/v1/files/"+project+"/upload?name="+url.QueryEscape("data.bin"), bytes.NewReader(body))
	req.Header.Set("Origin", b.URL)
	res, err := br.HTTP.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var up map[string]any
	_ = json.NewDecoder(res.Body).Decode(&up)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("upload: %d %v", res.StatusCode, up)
	}
	return body, up["path"].(string)
}

// download reads a project's file.
func download(t *testing.T, b *stack.Broker, br *stack.Browser, project, path string) []byte {
	t.Helper()
	get, _ := http.NewRequest(http.MethodGet, b.URL+"/v1/files/"+project+"/raw?path="+url.QueryEscape(path), nil)
	res, err := br.HTTP.Do(get)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("download: %d", res.StatusCode)
	}
	return got
}

// read is what an app that opens now reads of a stream: its events with their place in it.
func read(a *stack.App, stream string) []string {
	a.Subscribe(stream)
	var out []string
	for _, ev := range a.Events(stream) {
		out = append(out, fmt.Sprintf("%d %s %s", ev.Seq, ev.Id, ev.Kind))
	}
	return out
}

// differs says where two files part, for a failure's message.
func differs(got, want []byte) string {
	first, n := -1, 0
	for i := 0; i < len(got) && i < len(want); i++ {
		if got[i] != want[i] {
			if first < 0 {
				first = i
			}
			n++
		}
	}
	return fmt.Sprintf("%d bytes for %d, %d differ, the first at %d", len(got), len(want), n, first)
}
