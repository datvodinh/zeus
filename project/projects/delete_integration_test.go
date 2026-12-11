//go:build integration

package projects

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/blob"
	"example.com/app/project/carry"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// seedWhole gives project id a row in every table that holds a project, events on its own streams and on the
// shared ones, and a blob of each kind; t is the project's thread and r its run, which is still running.
func (w *world) seedWhole(store *blob.Store, id string, archived bool) {
	w.t.Helper()
	t, r := "t_"+id, "r_"+id
	w.exec(`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved') ON CONFLICT DO NOTHING`)
	w.exec(`INSERT INTO projects (id, name, archived) VALUES ($1, $1, $2)`, id, archived)
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ($1, $2, 'Fix', 'g', 'running')`, t, id)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ($1, $2, 'm1', 'running', 'codex', 'm')`, r, t)
	w.exec(`INSERT INTO coordinator_state (project_id) VALUES ($1)`, id)
	w.exec(`INSERT INTO wakes (id, project_id, kind, envelope) VALUES ($1, $2, 'message', 'e')`, "w_"+id, id)
	w.exec(`INSERT INTO schedules (id, project_id, body, state) VALUES ($1, $2, '{}', 'active')`, "s_"+id, id)
	w.exec(`INSERT INTO schedule_runs (id, schedule_id, for_at, state, thread_id) VALUES ($1, $2, now(), 'done', $3)`, "sr_"+id, "s_"+id, t)
	w.exec(`INSERT INTO conversations (id, project_id) VALUES ($1, $2)`, "c_"+id, id)
	w.exec(`INSERT INTO peer_messages (id, conv_id, project_id, from_thread, to_thread, trust, mode, text, state)
		VALUES ($1, $2, $3, $4, $4, 'peer', 'tell', 'hi', 'sent')`, "pm_"+id, "c_"+id, id, t)
	w.exec(`INSERT INTO memory_entries (id, project_id, kind, subject, body, actor, trust) VALUES ($1, $2, 'fact', 's', 'b', 'human', 'high')`, "me_"+id, id)
	w.exec(`INSERT INTO memory_versions (entry_id, version, body, actor, updated_at) VALUES ($1, 1, 'b', 'human', now())`, "me_"+id)
	w.exec(`INSERT INTO project_files (project_id, path, blob, sha256, size, actor) VALUES ($1, 'notes.md', $2, 'a', 1, 'human')`, id, "f_"+id)
	w.exec(`INSERT INTO project_file_versions (project_id, path, version, blob, sha256, size, actor, updated_at)
		VALUES ($1, 'notes.md', 1, $2, 'a', 1, 'human', now())`, id, "fv_"+id)
	w.exec(`INSERT INTO file_uploads (id, project_id, path) VALUES ($1, $2, 'up.bin')`, "u_"+id, id)
	w.exec(`INSERT INTO pull_requests (project_id, repo, number) VALUES ($1, 'acme/web', 1)`, id)
	w.exec(`INSERT INTO pull_request_streams (project_id, repo, number, stream) VALUES ($1, 'acme/web', 1, $2)`, id, "chat:"+id)
	w.exec(`INSERT INTO approvals (id, pattern, body, expires_at, project_id, thread_id) VALUES ($1, 'p', '{}', now(), $2, $3)`, "ap_"+id, id, t)
	w.exec(`INSERT INTO questions (id, project_id, source, body) VALUES ($1, $2, 'agent', '{}')`, "q_"+id, id)
	w.exec(`INSERT INTO checkpoints (id, thread_id, run_id) VALUES ($1, $2, $3)`, "ck_"+id, t, r)
	w.exec(`INSERT INTO capability_calls (id, machine_id, command, call, status, thread_id) VALUES ($1, 'm1', 'ls', 'c', 'done', $2)`, "cc_"+id, t)
	w.exec(`INSERT INTO state_changes (project_id, path) VALUES ($1, 'notes.md')`, id)
	for _, stream := range []string{eventlog.ChatStream(id), eventlog.ThreadStream(t), "files:" + id, eventlog.SchedulesStream(id)} {
		w.append(stream, &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Author: "human", Text: "x"}}})
	}
	w.append(eventlog.InboxStream, &pb.StreamEvent{Id: "ap:ap_" + id, Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: &pb.Approval{Id: "ap_" + id, Project: id}}}})
	w.append(eventlog.InboxStream, &pb.StreamEvent{Id: "q:q_" + id, Body: &pb.StreamEvent_Question{Question: &pb.Question{Id: "q_" + id, Project: id}}})
	w.append(Stream, &pb.StreamEvent{Id: "p:" + id, Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: &pb.Project{Id: id, Name: id}}}})
	for _, name := range []string{"f_" + id, "fv_" + id, "ck_" + id, "cover-" + t, "step-" + t + "-1"} {
		if _, err := store.Put(id, name, strings.NewReader("x"), 0); err != nil {
			w.t.Fatal(err)
		}
	}
}

func (w *world) append(stream string, ev *pb.StreamEvent) {
	w.t.Helper()
	if _, err := w.log.Append(context.Background(), stream, ev); err != nil {
		w.t.Fatal(err)
	}
}

// held is everything of project id these records and store hold: a line per row (by table), per event on a shared
// stream and per blob.
func (w *world) held(store *blob.Store, id string) []string {
	w.t.Helper()
	ctx := context.Background()
	var out []string
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	err = carry.Export(ctx, tx, id, func(table string, rows []byte) error {
		out = append(out, table+" "+string(rows))
		return nil
	})
	if err != nil {
		w.t.Fatal(err)
	}
	for _, q := range []string{
		`SELECT 'state_changes ' || path FROM state_changes WHERE project_id = $1`,
		`SELECT 'shared ' || stream || ' ' || id FROM events WHERE ` + sharedOfProject,
	} {
		rows, err := tx.Query(ctx, q, id)
		if err != nil {
			w.t.Fatal(err)
		}
		more, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			w.t.Fatal(err)
		}
		out = append(out, more...)
	}
	for _, name := range []string{"f_" + id, "fv_" + id, "ck_" + id, "cover-t_" + id, "step-t_" + id + "-1"} {
		if store.Has(name) {
			out = append(out, "blob "+name)
		}
	}
	slices.Sort(out)
	return out
}

func newStore(t *testing.T) *blob.Store {
	t.Helper()
	s, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func wantReason(t *testing.T, err error, code, reason string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code || we.Reason != reason {
		t.Fatalf("error = %v, want %s %s", err, code, reason)
	}
}

func TestDeleteRefusesWhatIsNotAnArchivedProjectAndDeletesNothing(t *testing.T) {
	w := newWorld(t)
	store := newStore(t)
	w.seedWhole(store, "p1", false)
	before := w.held(store, "p1")
	recs := Records{Pool: w.pool, Blobs: store}
	wantReason(t, w.s.Delete(context.Background(), you, "p1", recs), "conflict", "not_archived")
	wantCode(t, w.s.Delete(context.Background(), you, "nope", recs), "not_found")
	if after := w.held(store, "p1"); !slices.Equal(before, after) {
		t.Fatalf("a refused delete changed the project:\nbefore %v\nafter  %v", before, after)
	}
	if len(w.h.stopped) != 0 || len(w.h.emitted) != 0 || len(w.h.audits) != 0 {
		t.Fatalf("a refused delete stopped %v, emitted %d events and audited %v", w.h.stopped, len(w.h.emitted), w.h.audits)
	}
}

func TestDeleteRemovesEveryRowAndBlobOfTheProjectAndNoOther(t *testing.T) {
	w := newWorld(t)
	store := newStore(t)
	w.seedWhole(store, "p1", true)
	w.seedWhole(store, "p2", true)
	other := w.held(store, "p2")
	if len(w.held(store, "p1")) < 25 {
		t.Fatalf("the seed holds too little to test: %v", w.held(store, "p1"))
	}
	if err := w.s.Delete(context.Background(), you, "p1", Records{Pool: w.pool, Blobs: store}); err != nil {
		t.Fatal(err)
	}
	if left := w.held(store, "p1"); len(left) != 0 {
		t.Fatalf("the deleted project left %v", left)
	}
	if after := w.held(store, "p2"); !slices.Equal(other, after) {
		t.Fatalf("deleting p1 changed p2:\nbefore %v\nafter  %v", other, after)
	}
	if !slices.Equal(w.h.stopped, []string{"m1:r_p1"}) {
		t.Fatalf("stopped %v, want the running run of p1", w.h.stopped)
	}
	last := w.h.emitted[len(w.h.emitted)-1]
	if last.Stream != Stream || last.Id != "p:p1" || last.GetProjectRemoved().GetId() != "p1" {
		t.Fatalf("the last event is %v, want project.removed of p1 on %s", last, Stream)
	}
	if !slices.Contains(w.h.audits, "project.deleted") {
		t.Fatalf("audits %v, want project.deleted", w.h.audits)
	}
}
