//go:build integration

package projects

import (
	"context"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/who"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

type world struct {
	t    *testing.T
	s    *Service
	h    *fakeHost
	pool *pgxpool.Pool
	q    *store.Queries
	log  *eventlog.Log
}

func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	h := &fakeHost{online: map[string]bool{}, hostErr: map[string]error{}}
	w := &world{t: t, h: h, pool: pool, q: store.New(pool), log: eventlog.New(pool)}
	w.s = New(w.q, w.log, h)
	return w
}

var you = who.Identity{UserID: "u1"}

func (w *world) create() *pb.Project {
	w.t.Helper()
	p, err := w.s.Create(context.Background(), you, &pb.ProjectCreate{Name: "Web", Repository: "acme/web"})
	if err != nil {
		w.t.Fatalf("create Web: %v", err)
	}
	return p
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

func (w *world) say(project, author, text string) *pb.StreamEvent {
	w.t.Helper()
	ev, err := w.log.Append(context.Background(), eventlog.ChatStream(project), &pb.StreamEvent{
		Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Author: author, Text: text}},
	})
	if err != nil {
		w.t.Fatal(err)
	}
	return ev
}

func TestCreateRefusesARepositoryAnotherProjectHas(t *testing.T) {
	w := newWorld(t)
	first := w.create()
	_, err := w.s.Create(context.Background(), you, &pb.ProjectCreate{Name: "Again", Repository: "ACME/web"})
	wantCode(t, err, "repository_taken")
	rows, _ := w.q.ListProjects(context.Background())
	if len(rows) != 1 || rows[0].ID != first.Id {
		t.Fatalf("projects after the refusal: %d", len(rows))
	}
}

func TestANewProjectGetsAHatNoOtherWears(t *testing.T) {
	w := newWorld(t)
	for i, h := range autoHats {
		if h != "wizard" {
			w.exec(`INSERT INTO projects (id, name, avatar) VALUES ($1, 'x', $2)`, "p_"+h, h+"."+lookColors[i%len(lookColors)])
		}
	}
	w.exec(`INSERT INTO projects (id, name, avatar) VALUES ('p_old', 'before', 'cap-2')`)
	if got := strings.Split(w.create().Avatar, "."); len(got) != 3 || got[0] != "wizard" {
		t.Errorf("look = %v, want the wizard's hat, the one nobody wears", got)
	}
	rows, _ := w.s.List(context.Background(), false)
	for _, p := range rows.Projects {
		if p.Id == "p_old" && p.Avatar != "cap.honey" {
			t.Errorf("a look from before reads as %q", p.Avatar)
		}
	}
}

func TestUpdateChangesSettingsAndKeepsTheRepository(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	w.h.audits, w.h.written, w.h.repos = nil, nil, nil

	_, err := w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: "Web", Repository: "acme/other"})
	wantCode(t, err, "repository_fixed")
	_, err = w.s.Update(ctx, you, &pb.ProjectUpdate{Id: "nope", Name: "x"})
	wantCode(t, err, "not_found")
	_, err = w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: " "})
	wantCode(t, err, "bad_request")
	_, err = w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: "Web", Instructions: "key sk-ant-api03-abcdEFGH"})
	wantCode(t, err, "secret_in_state")
	if row, _ := w.q.GetProject(ctx, p.Id); row.Name != "Web" || row.Instructions != "" || len(w.h.audits) != 0 {
		t.Fatalf("a refused update changed the project: %+v, audits %v", row, w.h.audits)
	}

	got, err := w.s.Update(ctx, you, &pb.ProjectUpdate{
		Id: p.Id, Name: "Site", SessionVisibility: "tree", Instructions: "ask first", Repos: []string{"ignored/one"},
		Machines: []string{"mac"}, Avatar: "cap-3", Color: "rose", CoordinatorMachine: "m1", CoordinatorStandby: "m2",
	})
	if err != nil {
		t.Fatal(err)
	}
	row, _ := w.q.GetProject(ctx, p.Id)
	if row.Name != "Site" || row.SessionVisibility != "tree" || row.Instructions != "ask first" || row.Avatar != "cap.honey" ||
		row.Color != "rose" || row.CoordinatorMachine != "m1" || row.CoordinatorStandby != "m2" || !slices.Equal(row.Repos, []string{"acme/web"}) {
		t.Errorf("row = %+v", row)
	}
	if got.CoordinatorStandby != "m2" || got.CoordinatorMachine != "m1" || got.Name != "Site" {
		t.Errorf("returned row = %v", got)
	}
	if !slices.Equal(w.h.written, []string{p.Id + ":ask first"}) {
		t.Errorf("instructions written: %v", w.h.written)
	}
	if !slices.Equal(w.h.audits, []string{"project.coordinator_machine", "project.coordinator_standby", "project.update"}) {
		t.Errorf("audits: %v", w.h.audits)
	}
	if !slices.Equal(w.h.moved, []string{p.Id + ":>m1"}) {
		t.Errorf("host moves: %v", w.h.moved)
	}

	// Moving the coordinator onto its standby leaves the project with none.
	if _, err := w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: "Site", Instructions: "ask first", CoordinatorMachine: "m2"}); err != nil {
		t.Fatal(err)
	}
	if row, _ := w.q.GetProject(ctx, p.Id); row.CoordinatorMachine != "m2" || row.CoordinatorStandby != "" {
		t.Errorf("after the move: machine %q, standby %q", row.CoordinatorMachine, row.CoordinatorStandby)
	}
	if len(w.h.written) != 1 {
		t.Errorf("unchanged instructions were written again: %v", w.h.written)
	}
}

func TestUpdateGivesAProjectWithNoRepositoryOne(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.exec(`INSERT INTO projects (id, name) VALUES ('p_old', 'Old')`)
	w.create()
	_, err := w.s.Update(ctx, you, &pb.ProjectUpdate{Id: "p_old", Name: "Old", Repository: "acme/web"})
	wantCode(t, err, "repository_taken")
	if _, err := w.s.Update(ctx, you, &pb.ProjectUpdate{Id: "p_old", Name: "Old", Repository: "Acme/Old"}); err != nil {
		t.Fatal(err)
	}
	if row, _ := w.q.GetProject(ctx, "p_old"); row.Repository != "acme/old" || !slices.Equal(row.Repos, []string{"acme/old"}) {
		t.Fatalf("row = %+v", row)
	}
}

func TestSetFlagsChangesOnlyTheFlagsSent(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	yes, no := true, false
	if _, err := w.s.SetFlags(ctx, you, &pb.ProjectFlags{Id: p.Id, Pinned: &yes, Muted: &yes}); err != nil {
		t.Fatal(err)
	}
	got, err := w.s.SetFlags(ctx, you, &pb.ProjectFlags{Id: p.Id, Muted: &no, Archived: &yes})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Pinned || got.Muted || !got.Archived {
		t.Errorf("flags = pinned %v, muted %v, archived %v", got.Pinned, got.Muted, got.Archived)
	}
	if row, _ := w.q.GetProject(ctx, p.Id); !row.Pinned || row.Muted || !row.Archived {
		t.Errorf("row = %+v", row)
	}
	_, err = w.s.SetFlags(ctx, you, &pb.ProjectFlags{Id: "nope", Pinned: &yes})
	wantCode(t, err, "not_found")
}

func TestACardClosedInAProjectsChatStaysClosed(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	yes := true
	for range 2 {
		got, err := w.s.SetFlags(ctx, you, &pb.ProjectFlags{Id: p.Id, Close: "repository"})
		if err != nil || !slices.Equal(got.Closed, []string{"repository"}) || got.Pinned {
			t.Fatalf("closed = %v, pinned %v, %v", got.GetClosed(), got.GetPinned(), err)
		}
	}
	if _, err := w.s.SetFlags(ctx, you, &pb.ProjectFlags{Id: p.Id, Pinned: &yes}); err != nil {
		t.Fatal(err)
	}
	list, err := w.s.List(ctx, false)
	if err != nil || !slices.Equal(list.Projects[0].Closed, []string{"repository"}) {
		t.Fatalf("the list says %v, %v", list.GetProjects(), err)
	}
	_, err = w.s.SetFlags(ctx, you, &pb.ProjectFlags{Id: p.Id, Close: "everything"})
	wantCode(t, err, "bad_request")
}

func TestRowCountsUnreadAndShowsTheLastMessage(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	w.say(p.Id, "human", "hello")
	second := w.say(p.Id, "coordinator", "**On it**: see [the plan](https://example.com/plan)")
	w.say(p.Id, "thread", "done")
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('t1', $1, 'a', 'g', 'needs_you'), ('t2', $1, 'b', 'g', 'done')`, p.Id)

	row, _ := w.q.GetProject(ctx, p.Id)
	got := w.s.Row(ctx, row)
	if got.Unread != 2 || got.NeedsYou != 1 || got.OpenThreads != 1 {
		t.Errorf("unread %d, needs you %d, open threads %d; want 2 (your own message is never unread), 1, 1", got.Unread, got.NeedsYou, got.OpenThreads)
	}
	if lm := got.LastMessage; lm == nil || lm.Text != "done" || lm.From != "thread" {
		t.Errorf("last message = %v", got.LastMessage)
	}

	if err := w.s.Read(ctx, &pb.ProjectRead{Project: p.Id, Seq: second.Seq}); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Read(ctx, &pb.ProjectRead{Project: p.Id, Seq: 1}); err != nil {
		t.Fatal(err)
	}
	row, _ = w.q.GetProject(ctx, p.Id)
	if got := w.s.Row(ctx, row); got.Unread != 1 {
		t.Errorf("unread after reading up to the second message = %d, want 1 (reading never moves back)", got.Unread)
	}
	wantCode(t, w.s.Read(ctx, &pb.ProjectRead{Project: "nope", Seq: 1}), "not_found")
}

func TestChangedSendsARowAtMostOnceASecond(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	base := len(w.h.rows())
	for range 5 {
		w.s.Changed(ctx, p.Id, false)
	}
	if got := len(w.h.rows()) - base; got != 0 {
		t.Fatalf("%d rows went out within the second of the last one", got)
	}
	w.exec(`UPDATE projects SET name = 'Later' WHERE id = $1`, p.Id)
	deadline := time.Now().Add(10 * time.Second)
	for len(w.h.rows()) == base {
		if time.Now().After(deadline) {
			t.Fatal("the held-back row never went out")
		}
		time.Sleep(20 * time.Millisecond)
	}
	rows := w.h.rows()
	if len(rows) != base+1 || rows[base].Name != "Later" {
		t.Fatalf("rows after the wait: %d more, last %v; want one with the latest state", len(rows)-base, rows[len(rows)-1])
	}
	w.s.Changed(ctx, p.Id, true)
	if got := len(w.h.rows()); got != base+2 {
		t.Errorf("a row asked for now did not go out at once")
	}
	w.s.Changed(ctx, "nope", true)
	if got := len(w.h.rows()); got != base+2 {
		t.Errorf("a row went out for a project that is not there")
	}
}

func TestARowReadFirstIsSentFirst(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	var sends atomic.Int32
	held, letGo := make(chan struct{}), make(chan struct{})
	w.h.sending = func() {
		if sends.Add(1) == 1 {
			close(held)
			<-letGo
		}
	}
	var wg sync.WaitGroup
	wg.Go(func() { w.s.Changed(ctx, p.Id, true) })
	<-held
	w.exec(`UPDATE projects SET name = 'Later' WHERE id = $1`, p.Id)
	second := make(chan struct{})
	wg.Go(func() {
		w.s.Changed(ctx, p.Id, true)
		close(second)
	})
	// The second change waits for the first to be sent: were it sent now, the older row would leave last.
	select {
	case <-second:
	case <-time.After(200 * time.Millisecond):
	}
	close(letGo)
	wg.Wait()
	rows := w.h.rows()
	if last := rows[len(rows)-1]; last.Name != "Later" {
		t.Fatalf("the last row sent is %q, the one read before the change", last.Name)
	}
}
