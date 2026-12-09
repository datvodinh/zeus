//go:build integration

package projects

import (
	"context"
	"errors"
	"slices"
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

func (w *world) create(name, repo string) *pb.Project {
	w.t.Helper()
	p, err := w.s.Create(context.Background(), you, &pb.ProjectCreate{Name: name, Repository: repo})
	if err != nil {
		w.t.Fatalf("create %s: %v", name, err)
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

func TestCreateWritesTheProjectAndTellsTheApps(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p, err := w.s.Create(ctx, you, &pb.ProjectCreate{
		Name: "  Web ", Repository: "Acme/Web.git", MakeRepository: true, Instructions: "be brief", Machines: []string{"mac"},
		Env: "staging", Icon: "globe", Color: "teal", CoordinatorMachine: "m1",
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := w.q.GetProject(ctx, p.Id)
	if err != nil {
		t.Fatalf("no row was written: %v", err)
	}
	if row.Name != "Web" || row.Repository != "acme/web" || !slices.Equal(row.Repos, []string{"acme/web"}) || row.Env != "staging" ||
		row.SessionVisibility != "env" || row.Instructions != "be brief" || row.CoordinatorMachine != "m1" || !slices.Equal(row.Machines, []string{"mac"}) {
		t.Errorf("row = %+v", row)
	}
	if !slices.Contains(projectAvatars, row.Avatar) {
		t.Errorf("the project was given avatar %q", row.Avatar)
	}
	if p.CoordinatorState != "away" || p.Repository != "acme/web" || p.IntegrationBranch == "" {
		t.Errorf("returned row = %v", p)
	}
	if !slices.Equal(w.h.repos, []string{"acme/web (make)"}) {
		t.Errorf("repository checks: %v", w.h.repos)
	}
	if !slices.Equal(w.h.written, []string{p.Id + ":be brief"}) {
		t.Errorf("instructions written: %v", w.h.written)
	}
	if !slices.Equal(w.h.moved, []string{p.Id + ":>m1"}) {
		t.Errorf("host moves: %v", w.h.moved)
	}
	if !slices.Equal(w.h.audits, []string{"project.create"}) {
		t.Errorf("audits: %v", w.h.audits)
	}
	if rows := w.h.rows(); len(rows) != 1 || rows[0].Id != p.Id || rows[0].Name != "Web" {
		t.Errorf("rows sent to the apps: %v", rows)
	}
}

func TestCreateRefusesARepositoryAnotherProjectHas(t *testing.T) {
	w := newWorld(t)
	first := w.create("Web", "acme/web")
	_, err := w.s.Create(context.Background(), you, &pb.ProjectCreate{Name: "Again", Repository: "ACME/web"})
	wantCode(t, err, "repository_taken")
	rows, _ := w.q.ListProjects(context.Background())
	if len(rows) != 1 || rows[0].ID != first.Id {
		t.Fatalf("projects after the refusal: %d", len(rows))
	}
}

func TestCreateStopsWhenTheRepositoryCannotBeReached(t *testing.T) {
	w := newWorld(t)
	unreachable := errors.New("the app does not reach it")
	w.h.repoErr = unreachable
	if _, err := w.s.Create(context.Background(), you, &pb.ProjectCreate{Name: "Web", Repository: "acme/web"}); !errors.Is(err, unreachable) {
		t.Fatalf("Create error = %v", err)
	}
	if rows, _ := w.q.ListProjects(context.Background()); len(rows) != 0 {
		t.Fatalf("%d projects were written", len(rows))
	}
}

func TestNewProjectsGetDifferentLooks(t *testing.T) {
	w := newWorld(t)
	looks := map[string]bool{}
	for i := range 12 {
		p := w.create("P", "acme/r"+string(rune('a'+i)))
		looks[avatarLook(p.Avatar)] = true
	}
	if len(looks) != 12 {
		t.Fatalf("twelve projects wear %d looks, want twelve different ones", len(looks))
	}
	p := w.create("Thirteenth", "acme/thirteenth")
	if !slices.Contains(projectAvatars, p.Avatar) {
		t.Fatalf("the thirteenth project was given %q", p.Avatar)
	}
	rows, _ := w.q.ProjectAvatars(context.Background())
	seen := map[string]bool{}
	for _, r := range rows {
		if seen[r.Avatar] {
			t.Fatalf("two projects wear %s while others are free", r.Avatar)
		}
		seen[r.Avatar] = true
	}
}

func TestAssignAvatarsFillsOnlyProjectsWithout(t *testing.T) {
	w := newWorld(t)
	w.exec(`INSERT INTO projects (id, name, avatar) VALUES ('p_old1', 'a', ''), ('p_old2', 'b', ''), ('p_has', 'c', 'cap-2')`)
	w.s.AssignAvatars(context.Background())
	got := map[string]string{}
	rows, _ := w.q.ListProjects(context.Background())
	for _, r := range rows {
		got[r.ID] = r.Avatar
	}
	if got["p_has"] != "cap-2" {
		t.Errorf("a project that had an avatar now has %q", got["p_has"])
	}
	if got["p_old1"] == "" || got["p_old2"] == "" || avatarLook(got["p_old1"]) == avatarLook(got["p_old2"]) || avatarLook(got["p_old1"]) == "cap" {
		t.Errorf("avatars = %v, want two new different looks", got)
	}
}

func TestUpdateChangesSettingsAndKeepsTheRepository(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create("Web", "acme/web")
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
		Id: p.Id, Name: "Site", Env: "prod", SessionVisibility: "tree", Instructions: "ask first", Repos: []string{"ignored/one"},
		Machines: []string{"mac"}, Avatar: "cap-3", Color: "rose", CoordinatorMachine: "m1", CoordinatorStandby: "m2",
	})
	if err != nil {
		t.Fatal(err)
	}
	row, _ := w.q.GetProject(ctx, p.Id)
	if row.Name != "Site" || row.Env != "prod" || row.SessionVisibility != "tree" || row.Instructions != "ask first" || row.Avatar != "cap-3" ||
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
	if _, err := w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: "Site", Env: "prod", Instructions: "ask first", CoordinatorMachine: "m2"}); err != nil {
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
	w.create("Web", "acme/web")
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
	p := w.create("Web", "acme/web")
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

func TestRowCountsUnreadAndShowsTheLastMessage(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create("Web", "acme/web")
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

func TestLastMessagePreview(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create("Web", "acme/web")
	if got := w.s.lastMessage(ctx, p.Id); got != nil {
		t.Fatalf("an empty chat has last message %v", got)
	}
	w.say(p.Id, "human", "hello")
	if got := w.s.lastMessage(ctx, p.Id); got.From != "user" || got.Text != "hello" {
		t.Errorf("last message = %v", got)
	}
	ev := w.say(p.Id, "coordinator", "**On it**: see [the plan](https://example.com/plan)")
	got := w.s.lastMessage(ctx, p.Id)
	if got.From != "coordinator" || got.Text != "On it: see the plan" || got.AtMs != ev.TsMs {
		t.Errorf("last message = %v", got)
	}
	if _, err := w.log.Append(ctx, eventlog.ChatStream(p.Id), &pb.StreamEvent{Kind: "question.asked", Body: &pb.StreamEvent_Question{Question: &pb.Question{
		Id: "q1", From: "thread", Thread: "t1", ThreadTitle: "Fix login", Text: "fallback", Items: []*pb.QuestionItem{{Prompt: "Which branch?"}},
	}}}); err != nil {
		t.Fatal(err)
	}
	got = w.s.lastMessage(ctx, p.Id)
	if got == nil || got.From != "thread" || got.ThreadTitle != "Fix login" || got.Text != "Which branch?" {
		t.Errorf("after a question, last message = %v", got)
	}
}

func TestListPutsPinnedFirstThenTheLatestAndHidesArchived(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a, b, c, d := w.create("A", "acme/a"), w.create("B", "acme/b"), w.create("C", "acme/c"), w.create("D", "acme/d")
	w.exec(`UPDATE projects SET created_at = now() - interval '4 hours' WHERE id = $1`, a.Id)
	w.exec(`UPDATE projects SET created_at = now() - interval '3 hours' WHERE id = $1`, b.Id)
	w.exec(`UPDATE projects SET created_at = now() - interval '2 hours', pinned = true WHERE id = $1`, c.Id)
	w.exec(`UPDATE projects SET archived = true WHERE id = $1`, d.Id)
	w.say(a.Id, "human", "newest message")

	list, err := w.s.List(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, p := range list.Projects {
		order = append(order, p.Name)
	}
	if !slices.Equal(order, []string{"C", "A", "B"}) {
		t.Errorf("order = %v, want the pinned one, then the one with the newest message", order)
	}
	archived, err := w.s.List(ctx, true)
	if err != nil || len(archived.Projects) != 1 || archived.Projects[0].Id != d.Id {
		t.Errorf("archived list = %v, %v", archived, err)
	}
}

func TestChangedSendsARowAtMostOnceASecond(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create("Web", "acme/web")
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
