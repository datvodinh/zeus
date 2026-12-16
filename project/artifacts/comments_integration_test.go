//go:build integration

package artifacts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func (w *world) thread(id string) store.Thread {
	w.t.Helper()
	t, err := w.q.GetThread(context.Background(), id)
	if err != nil {
		w.t.Fatal(err)
	}
	return t
}

func (w *world) comments(run, name string) []RunComment {
	w.t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/v1/artifacts/"+run+"/comments?artifact="+name, nil)
	r.SetPathValue("run", run)
	rec := httptest.NewRecorder()
	w.s.RunComments(rec, r)
	if rec.Code != http.StatusOK {
		w.t.Fatalf("comments: %d %s", rec.Code, rec.Body)
	}
	var out struct{ Comments []RunComment }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		w.t.Fatal(err)
	}
	return out.Comments
}

func (w *world) reply(run, comment, text string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/v1/artifacts/"+run+"/comments", strings.NewReader(`{"comment":"`+comment+`","text":"`+text+`"}`))
	r.SetPathValue("run", run)
	rec := httptest.NewRecorder()
	w.s.RunReply(rec, r)
	return rec
}

func deck(title string) map[string]string {
	return map[string]string{"deck.json": `{"slides":[{"id":"cover","title":"` + title + `"},{"id":"rev","title":"+18%"}]}`}
}

// T2.4: the version menu lists every version, newest first, with the thread that made it and what draws it.
func TestVersionsListNewestFirstWithTheirThread(t *testing.T) {
	w := newWorld(t)
	w.published("r1", "kind=deck&title=Q4+plan&note=first", deck("Q4"))
	w.published("r1", "kind=deck&artifact=q4-plan&base=1&note=second", deck("Q4 plan"))
	got, err := w.s.Versions(context.Background(), &pb.ArtifactVersions{Project: "p1", Name: "q4-plan"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Versions) != 2 || got.Versions[0].Version != 2 || got.Versions[0].Note != "second" || got.Versions[1].ThreadTitle != "Plan Q4" || got.Versions[1].CreatedMs == 0 {
		t.Fatalf("versions = %v", got.Versions)
	}
	if got.Versions[1].Kind != "deck" || got.Versions[1].Entry != "deck.json" {
		t.Fatalf("an older version is drawn from its own kind and entry, got %q %q", got.Versions[1].Kind, got.Versions[1].Entry)
	}
	if _, err := w.s.Versions(context.Background(), &pb.ArtifactVersions{Project: "p1", Name: "gone"}); err == nil {
		t.Fatal("listed an artifact the project does not have")
	}
}

// T2.4: a comment is kept and told to the apps; sent to the agent it is the person's message on the thread's page
// and a message to the agent with the comment's id; the thread answers it, naming the version that addressed it.
func TestCommentWakesTheThreadThatMadeItAndItsAnswerNamesTheVersion(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=deck&title=Q4+plan", deck("Q4"))
	note, err := w.s.Comment(ctx, "Dana", &pb.ArtifactCommentPost{Project: "p1", Name: "q4-plan", Version: 1, Anchor: "slide:rev", Label: "Slide 2 · +18%", Text: "Looks right"})
	if err != nil || note.ToAgent || note.Author != "human" || note.AuthorName != "Dana" {
		t.Fatalf("note = %v, %v", note, err)
	}
	if len(w.h.delivered) != 0 {
		t.Fatalf("a note woke the thread: %v", w.h.delivered)
	}
	c, err := w.s.Comment(ctx, "Dana", &pb.ArtifactCommentPost{Project: "p1", Name: "q4-plan", Version: 1, Anchor: "slide:rev", Label: "Slide 2 · +18%", Text: "Use Q3 as the baseline", ToAgent: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.h.delivered) != 1 || !strings.HasPrefix(w.h.delivered[0], "th_1 human Dana commented on your artifact \"Q4 plan\" (q4-plan), v1, on Slide 2 · +18% (comment "+c.Id+")") {
		t.Fatalf("delivered %v", w.h.delivered)
	}
	var shown, told bool
	for _, e := range w.h.emits {
		if e.stream == "thread:th_1" && e.ev.GetUserMessage().GetText() == "On Q4 plan · Slide 2 · +18%: Use Q3 as the baseline" {
			shown = true
		}
		if e.stream == "chat:p1" && e.ev.Id == "cm:"+c.Id && e.ev.GetArtifactComment().GetComment().GetToAgent() {
			told = true
		}
	}
	if !shown || !told {
		t.Fatalf("shown on the thread %v, told the apps %v: %v", shown, told, w.h.emits)
	}

	w.published("r1", "kind=deck&artifact=q4-plan&base=1&note=Q3+baseline", deck("Q4 against Q3"))
	if rec := w.reply("r2", c.Id, "Done"); rec.Code != http.StatusForbidden {
		t.Fatalf("another thread answered: %d %s", rec.Code, rec.Body)
	}
	if rec := w.reply("r1", c.Id, "Q3 is the baseline now"); rec.Code != http.StatusOK {
		t.Fatalf("reply: %d %s", rec.Code, rec.Body)
	}
	got := w.comments("r1", "q4-plan")
	if len(got) != 2 || !got[1].Answered || len(got[1].Answers) != 1 || got[1].Answers[0].Version != 2 || got[1].Answers[0].By != "Plan Q4" || got[0].Answered {
		t.Fatalf("comments = %+v", got)
	}
	answered, err := w.q.GetArtifactComment(ctx, c.Id)
	if err != nil || !answered.Answered || answered.AnsweredIn != 2 {
		t.Fatalf("the comment after its answer = %+v, %v", answered, err)
	}
	if rec := w.reply("r1", c.Id+"x", "?"); rec.Code != http.StatusNotFound {
		t.Fatalf("an unknown comment: %d", rec.Code)
	}
}

// T2.4: at most thirty comments an hour reach the agent; past that a comment is still kept for people.
func TestTheAgentTakesThirtyCommentsAnHourAnArtifact(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=deck&title=Q4+plan", deck("Q4"))
	for i := range agentHourMax {
		w.exec(`INSERT INTO artifact_comments (id, project_id, name, version, body, author, to_agent) VALUES ('cm_` + string(rune('a'+i)) + `', 'p1', 'q4-plan', 1, 'x', 'human', true)`)
	}
	post := func(toAgent bool) error {
		_, err := w.s.Comment(ctx, "Dana", &pb.ArtifactCommentPost{Project: "p1", Name: "q4-plan", Text: "one more", ToAgent: toAgent})
		return err
	}
	if err := post(true); err == nil || !strings.Contains(err.Error(), "keep this one as a comment") {
		t.Fatalf("the 31st reached the agent: %v", err)
	}
	if err := post(false); err != nil {
		t.Fatalf("a note past the cap: %v", err)
	}
	w.s.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if err := post(true); err != nil {
		t.Fatalf("an hour later: %v", err)
	}
}

func TestACommentIsCheckedBeforeItIsKept(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=deck&title=Q4+plan", deck("Q4"))
	for _, c := range []*pb.ArtifactCommentPost{
		{Project: "p1", Name: "q4-plan", Text: "  "},
		{Project: "p1", Name: "q4-plan", Text: strings.Repeat("x", commentMax+1)},
		{Project: "p1", Name: "q4-plan", Text: "x", Anchor: "page:1"},
		{Project: "p1", Name: "q4-plan", Text: "x", Anchor: "slide:"},
		{Project: "p1", Name: "gone", Text: "x"},
	} {
		if _, err := w.s.Comment(ctx, "Dana", c); err == nil {
			t.Errorf("kept %v", c)
		}
	}
}
