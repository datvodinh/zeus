package host

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"example.com/app/project/late"
	"example.com/app/project/state"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// lateRows are rows as carry.Export writes them, as a frame of a kept file.
func lateRows(t *testing.T, table string, rows ...map[string]any) *pb.HostFrame {
	t.Helper()
	body, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	return &pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: table, Body: body}
}

func chatEvent(t *testing.T, stream string, seq int, at time.Time, ev *pb.StreamEvent) map[string]any {
	t.Helper()
	body, err := protojson.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"stream": stream, "seq": seq, "id": "e" + stream, "kind": "x", "ts": at.Format(time.RFC3339Nano), "body": json.RawMessage(body)}
}

func said(who, text string) *pb.StreamEvent {
	return &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{AuthorName: who, Text: text}}}
}

// putKept writes frames into the copies store as name, as a copy or an aside is kept.
func putKept(t *testing.T, s *Service, project, name string, frames ...*pb.HostFrame) {
	t.Helper()
	s.copies.mu.Lock()
	defer s.copies.mu.Unlock()
	store, err := s.copyStore()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Put(project, name, bytes.NewReader(packed(t, frames...)), 0); err != nil {
		t.Fatal(err)
	}
}

// reportOf has s give the report of project's late records against took: its files by path.
func reportOf(t *testing.T, s *Service, project string, took late.Took) (tunnel.LateSummary, map[string]string) {
	t.Helper()
	tb, _ := json.Marshal(took)
	ob, _ := json.Marshal(tunnel.LateOut{Project: project, FromName: "linux-01", Took: tb})
	body, err := s.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindLateOutBegin, Body: ob})
	if err != nil {
		t.Fatalf("late.out.begin: %v", err)
	}
	var sum tunnel.LateSummary
	if err := json.Unmarshal(body, &sum); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for !sum.Empty {
		body, err := s.serve(t.Context(), frame(tunnel.KindLateOutNext, project))
		if err != nil {
			t.Fatalf("late.out.next: %v", err)
		}
		if len(body) == 0 {
			break
		}
		f := &pb.HostFrame{}
		if err := proto.Unmarshal(body, f); err != nil {
			t.Fatal(err)
		}
		files[f.Stream] += string(f.Body)
	}
	return sum, files
}

func TestTheReportHoldsOnlyLateRecords(t *testing.T) {
	t.Parallel()
	s, _ := runningService(t)
	t0 := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	early := []*pb.HostFrame{
		lateRows(t, "projects", map[string]any{"id": "p1", "name": "Kept"}),
		lateRows(t, "threads", map[string]any{"id": "t1", "project_id": "p1", "title": "Fix the build", "state": "working"}),
		lateRows(t, "memory_entries", map[string]any{"id": "m1", "subject": "old fact", "body": "known before", "kind": "fact", "status": "active", "actor": "human"}),
		lateRows(t, "project_files", map[string]any{"project_id": "p1", "path": "old.md", "blob": "pf-old", "size": 3}),
		lateRows(t, "events", chatEvent(t, "chat:p1", 1, t0, said("Ada", "Early hello"))),
		lateRows(t, "stream_heads", map[string]any{"stream": "chat:p1", "seq": 1}),
	}
	aside := slices.Concat(early[:4],
		[]*pb.HostFrame{
			lateRows(t, "memory_entries", map[string]any{"id": "m2", "subject": "harbor word", "body": "marzipan", "kind": "fact", "status": "active", "actor": "coordinator"}),
			lateRows(t, "project_files", map[string]any{"project_id": "p1", "path": "notes/late.md", "blob": "pf-late", "size": 10},
				map[string]any{"project_id": "p1", "path": "notes/text.md", "blob": "git:" + state.BlobSHA([]byte("text body")), "size": 9}),
			lateRows(t, "state_changes", map[string]any{"project_id": "p1", "path": ".zeus/files/notes/text.md", "body": `\x` + hex.EncodeToString([]byte("text body"))}),
			lateRows(t, "events",
				chatEvent(t, "chat:p1", 1, t0, said("Ada", "Early hello")),
				chatEvent(t, "chat:p1", 3, t0.Add(3*time.Minute), said("Coordinator", "Second late line")),
				chatEvent(t, "chat:p1", 2, t0.Add(2*time.Minute), said("Ada", "First late line")),
				chatEvent(t, "thread:t1", 1, t0.Add(4*time.Minute), &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "the build is green"}}}),
			),
			lateRows(t, "stream_heads", map[string]any{"stream": "chat:p1", "seq": 3}, map[string]any{"stream": "thread:t1", "seq": 1}),
		})
	putKept(t, s, "p1", "p1.aside", aside...)
	if _, err := s.blobs.Put("p1", "pf-late", strings.NewReader("late bytes"), 0); err != nil {
		t.Fatal(err)
	}
	k := late.NewTaking()
	for _, f := range early {
		if err := k.Add(f.Stream, f.Body); err != nil {
			t.Fatal(err)
		}
	}

	sum, files := reportOf(t, s, "p1", k.Took(t0.Add(10*time.Minute)))

	text := files[late.ReportName]
	// A text file waiting for the writer's commit goes beside the report with the rest: its bytes are not the project's.
	if sum.Empty || sum.Files != 2 || files[late.FilesDir+"notes/late.md"] != "late bytes" || files[late.FilesDir+"notes/text.md"] != "text body" {
		t.Fatalf("summary %+v, files %v", sum, files)
	}
	for _, gone := range []string{"Early hello", "old fact", "old.md"} {
		if strings.Contains(text, gone) {
			t.Errorf("the report has %q, which the copy had:\n%s", gone, text)
		}
	}
	order := []string{
		"# Work from linux-01 after the takeover", "10:02:00 Ada: First late line", "10:03:00 Coordinator: Second late line",
		"## Thread: Fix the build (t1)", "10:04:00 posted: the build is green", `fact "harbor word"`, "marzipan", "notes/late.md, 10 bytes",
	}
	at := 0
	for _, w := range order {
		i := strings.Index(text[at:], w)
		if i < 0 {
			t.Fatalf("the report lacks %q after what came before it:\n%s", w, text)
		}
		at += i
	}
	if _, err := s.serve(t.Context(), frame(tunnel.KindLateOutEnd, "p1")); err != nil {
		t.Fatal(err)
	}
	if body, _ := s.serve(t.Context(), frame(tunnel.KindLateList, "")); string(body) != "[]" {
		t.Fatalf("the aside file is still listed once reported: %s", body)
	}
}

func TestNothingLateIsNoReport(t *testing.T) {
	t.Parallel()
	s, _ := runningService(t)
	rows := []*pb.HostFrame{
		lateRows(t, "projects", map[string]any{"id": "p1", "name": "Kept"}),
		lateRows(t, "events", chatEvent(t, "chat:p1", 1, time.Now(), said("Ada", "hello"))),
		lateRows(t, "stream_heads", map[string]any{"stream": "chat:p1", "seq": 1}),
	}
	putKept(t, s, "p1", "p1.aside", rows...)
	k := late.NewTaking()
	for _, f := range rows {
		if err := k.Add(f.Stream, f.Body); err != nil {
			t.Fatal(err)
		}
	}
	if body, _ := s.serve(t.Context(), frame(tunnel.KindLateList, "")); string(body) != `["p1"]` {
		t.Fatalf("late.list = %s", body)
	}

	sum, files := reportOf(t, s, "p1", k.Took(time.Now()))

	if !sum.Empty || len(files) != 0 {
		t.Fatalf("a report of nothing: %+v %v", sum, files)
	}
	if _, err := s.serve(t.Context(), frame(tunnel.KindLateOutNext, "p1")); code(err) != "failed_precondition" {
		t.Fatalf("pieces of no report: %v", err)
	}
}
