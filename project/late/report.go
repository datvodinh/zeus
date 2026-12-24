package late

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/state"
	"example.com/app/shared/common/stategit"
	pb "example.com/app/shared/gen/protocolv1"
)

// gitBlob marks a text file, whose bytes the state writer commits to the project's repository (project/files).
const gitBlob = "git:"

// ReportName is the report's own file, first among the files of a report; the changed files follow under FilesDir.
const (
	ReportName = "late-records.md"
	FilesDir   = "files/"
)

// Report is the late records in words, and the project files they changed.
type Report struct {
	Text []byte
	// Files are the changed files whose bytes go beside the report, by path, with their blob on the computer that
	// wrote them.
	Files []File
}

// File is one changed project file: its bytes are in Blob, or in Body when they waited for the writer's commit.
type File struct {
	Path string
	Blob string
	Body []byte
	Size int64
}

var jsonIn = protojson.UnmarshalOptions{DiscardUnknown: true}

// Build writes the report of late, the rows of all (every row the computer set aside) newer than the copy t, for
// the computer named from: the window, the chat, each thread's events, memory, schedules, held and outbound messages,
// the files, and a count of every other table's late rows.
func Build(t Took, from string, all, late Rows) Report {
	var b strings.Builder
	fmt.Fprintf(&b, "# Work from %s after the takeover\n\n", from)
	fmt.Fprintf(&b, "%s kept working on this project after its last copy to the standby. The standby took the project over "+
		"from that copy at %s, so none of what follows is in the project. Merge what matters; the rest can go.\n\n", from, at(t.TakenMs))
	events := eventsOf(late)
	last := t.CopiedMs
	for _, e := range events {
		last = max(last, e.Ts.UnixMilli())
	}
	b.WriteString("## Window\n\n")
	fmt.Fprintf(&b, "From %s (the last copy) to %s (the last record %s wrote).\n", at(t.CopiedMs), at(last), from)
	chat, threads, others := splitEvents(events)
	if len(chat) > 0 {
		b.WriteString("\n## Chat\n\n")
		for _, e := range chat {
			fmt.Fprintf(&b, "- %s %s\n", clock(e.Ts), e.line)
		}
	}
	titles := titlesOf(all)
	for _, id := range sortedKeys(threads) {
		fmt.Fprintf(&b, "\n## Thread: %s (%s)\n\n", titles[id], id)
		for _, e := range threads[id] {
			fmt.Fprintf(&b, "- %s %s\n", clock(e.Ts), e.line)
		}
	}
	section(&b, "Memory", late["memory_entries"], func(m map[string]any) string {
		return fmt.Sprintf("%s %q (%s, by %s): %s", str(m["kind"]), str(m["subject"]), str(m["status"]), str(m["actor"]), str(m["body"]))
	})
	section(&b, "Schedules", late["schedules"], func(m map[string]any) string {
		body, _ := json.Marshal(m["body"])
		return fmt.Sprintf("%s (%s): %s", str(m["id"]), str(m["state"]), body)
	})
	section(&b, "Messages held for a run", late["held_inputs"], func(m map[string]any) string {
		return fmt.Sprintf("for run %s: %s", str(m["run_id"]), str(m["text"]))
	})
	section(&b, "Messages waiting for an agent", saidOnly(late["agent_mail"]), func(m map[string]any) string {
		item, _ := m["item"].(map[string]any)
		return fmt.Sprintf("in thread %s: %s", str(m["agent"]), str(item["text"]))
	})
	section(&b, "Messages to other projects not sent yet", late["project_outbox"], func(m map[string]any) string {
		return fmt.Sprintf("to %s: %s", str(m["to_project"]), str(m["text"]))
	})
	var files []File
	waiting := waitingBodies(all["state_changes"])
	section(&b, "Files", late["project_files"], func(m map[string]any) string {
		p := str(m["path"])
		if gone, ok := strings.CutPrefix(p, ".trash/"); ok {
			return "deleted: " + gone
		}
		n, _ := m["size"].(json.Number)
		size, _ := n.Int64()
		beside := fmt.Sprintf("%s, %d bytes: beside this report at %s%s", p, size, FilesDir, p)
		blob := str(m["blob"])
		sha, text := strings.CutPrefix(blob, gitBlob)
		if !text {
			files = append(files, File{Path: p, Blob: blob, Size: size})
			return beside
		}
		if body, ok := waiting[stategit.Folder+"/files/"+p]; ok && state.BlobSHA(body) == sha {
			files = append(files, File{Path: p, Body: body, Size: size})
			return beside
		}
		// The project's writer did not make that commit: it holds it in the Inbox for a person to keep.
		return fmt.Sprintf("%s, %d bytes: committed to the branch at %s/files/%s before the takeover; the project has it "+
			"once you keep it in the Inbox", p, size, stategit.Folder, p)
	})
	var counts []string
	for _, table := range sortedKeys(late) {
		if n := len(late[table]); n > 0 && !shown[table] {
			counts = append(counts, fmt.Sprintf("- %s: %d", table, n))
		}
	}
	if others > 0 {
		counts = append(counts, fmt.Sprintf("- events not shown above (tool calls, steps, states): %d", others))
	}
	if len(counts) > 0 {
		b.WriteString("\n## Other records\n\nRows written or changed after the copy, by table.\n\n")
		b.WriteString(strings.Join(counts, "\n") + "\n")
	}
	slices.SortFunc(files, func(x, y File) int { return strings.Compare(x.Path, y.Path) })
	return Report{Text: []byte(b.String()), Files: files}
}

// saidOnly are the rows of an agent's mail that somebody wrote, and not what the app itself has it do. What waits for a
// coordinator is in the chat.
func saidOnly(rows []json.RawMessage) []json.RawMessage {
	return slices.DeleteFunc(slices.Clone(rows), func(row json.RawMessage) bool {
		var m struct {
			Agent string
			Item  struct{ From, Text string }
		}
		return json.Unmarshal(row, &m) != nil || strings.HasPrefix(m.Agent, "co_") || m.Item.From == "" || m.Item.Text == ""
	})
}

// waitingBodies are the files the state writer had not committed yet, by path: a write's bytes, never a removal's.
func waitingBodies(rows []json.RawMessage) map[string][]byte {
	out := map[string][]byte{}
	for _, row := range rows {
		m, err := decodeRow(row)
		if err != nil || m["deleted"] == true {
			continue
		}
		hexBody, ok := strings.CutPrefix(str(m["body"]), `\x`)
		if !ok {
			continue
		}
		if body, err := hex.DecodeString(hexBody); err == nil {
			out[str(m["path"])] = body
		}
	}
	return out
}

// shown are the tables the report writes out; the others are counted. Events and their heads are in the chat and the
// threads.
var shown = map[string]bool{
	"memory_entries": true, "schedules": true, "held_inputs": true, "agent_mail": true, "project_outbox": true, "project_files": true,
	"events": true, "stream_heads": true,
}

func section(b *strings.Builder, title string, rows []json.RawMessage, line func(map[string]any) string) {
	if len(rows) == 0 {
		return
	}
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		m, err := decodeRow(row)
		if err != nil {
			continue
		}
		lines = append(lines, "- "+line(m))
	}
	slices.Sort(lines)
	fmt.Fprintf(b, "\n## %s\n\n%s\n", title, strings.Join(lines, "\n"))
}

type said struct {
	event
	line string
}

func eventsOf(rows Rows) []event {
	var out []event
	for _, row := range rows["events"] {
		var e event
		if json.Unmarshal(row, &e) == nil {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(x, y event) int {
		if c := x.Ts.Compare(y.Ts); c != 0 {
			return c
		}
		return strings.Compare(x.Stream+x.Seq.String(), y.Stream+y.Seq.String())
	})
	return out
}

// splitEvents puts each event the report shows in words under the chat or its thread; others counts the rest.
func splitEvents(events []event) (chat []said, threads map[string][]said, others int) {
	threads = map[string][]said{}
	for _, e := range events {
		ev := &pb.StreamEvent{}
		if jsonIn.Unmarshal(e.Body, ev) != nil {
			others++
			continue
		}
		line := words(ev)
		switch {
		case line == "":
			others++
		case strings.HasPrefix(e.Stream, "chat:"):
			chat = append(chat, said{e, line})
		case strings.HasPrefix(e.Stream, "thread:"):
			id := strings.TrimPrefix(e.Stream, "thread:")
			threads[id] = append(threads[id], said{e, line})
		default:
			others++
		}
	}
	return chat, threads, others
}

// words is an event as one line of the report, empty for one it does not show.
func words(ev *pb.StreamEvent) string {
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		who := b.ChatMessage.AuthorName
		if who == "" {
			who = b.ChatMessage.Author
		}
		return who + ": " + b.ChatMessage.Text
	case *pb.StreamEvent_UserMessage:
		return "message from " + b.UserMessage.AuthorName + ": " + b.UserMessage.Text
	case *pb.StreamEvent_ThreadStarted:
		return "started: " + b.ThreadStarted.GetThread().GetTitle()
	case *pb.StreamEvent_AgentMessage:
		if b.AgentMessage.Append {
			return ""
		}
		return "posted: " + b.AgentMessage.Text
	case *pb.StreamEvent_ThreadFinished:
		return b.ThreadFinished.GetThread().GetState() + ": " + b.ThreadFinished.Summary
	case *pb.StreamEvent_OutputAdded:
		o := b.OutputAdded.GetOutput()
		return strings.TrimSpace("output, " + o.Kind + ": " + o.Name + " " + o.Url)
	case *pb.StreamEvent_PeerMessage:
		return "message from " + b.PeerMessage.FromTitle + ": " + b.PeerMessage.Text
	}
	return ""
}

func titlesOf(all Rows) map[string]string {
	out := map[string]string{}
	for _, row := range all["threads"] {
		var t struct{ ID, Title string }
		if json.Unmarshal(row, &t) == nil {
			out[t.ID] = t.Title
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func str(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

func at(ms int64) string {
	if ms == 0 {
		return "an unknown time"
	}
	return time.UnixMilli(ms).UTC().Format("2006-01-02 15:04:05 UTC")
}

func clock(t time.Time) string { return t.UTC().Format("15:04:05") }
