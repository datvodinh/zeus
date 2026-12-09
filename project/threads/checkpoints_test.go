package threads

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

func testCheckpoints(maxBytes int64, certs fakeCerts, online *computers.Online, host *fakeHost) *Checkpoints {
	return NewCheckpoints(CheckpointConfig{MaxBytes: maxBytes}, nil, nil, nil, certs, online, quietLogger(), host)
}

func TestCheckpointRoutesRefuseAComputerWithoutItsCertificate(t *testing.T) {
	t.Parallel()
	routes := map[string]func(*Checkpoints, http.ResponseWriter, *http.Request){
		"Put": (*Checkpoints).Put,
		"Get": (*Checkpoints).Get,
	}
	refusals := []fakeCerts{
		{code: http.StatusUnauthorized, why: "no client certificate"},
		{code: http.StatusForbidden, why: "this computer was removed"},
	}
	for name, route := range routes {
		for _, certs := range refusals {
			t.Run(name+"/"+http.StatusText(certs.code), func(t *testing.T) {
				t.Parallel()
				host := &fakeHost{}
				rec := httptest.NewRecorder()
				route(testCheckpoints(1<<20, certs, computers.NewOnline(), host), rec, httptest.NewRequest(http.MethodPut, "/runs/r_1/checkpoint", strings.NewReader("work")))
				if rec.Code != certs.code {
					t.Fatalf("status = %d, want %d", rec.Code, certs.code)
				}
				if body := strings.TrimSpace(rec.Body.String()); body != certs.why {
					t.Fatalf("body = %q, want %q", body, certs.why)
				}
				if len(host.audits) != 0 {
					t.Fatalf("a refused call was audited: %v", host.audits)
				}
			})
		}
	}
}

func quietLines(host *fakeHost) []string {
	var out []string
	for _, e := range host.emits {
		if q := e.ev.GetQuietLine(); q != nil {
			out = append(out, e.stream+"|"+e.ev.Id+"|"+q.Text)
		}
	}
	return out
}

func TestTooBigFolderWorkSaysAMoveStartsFromTheSummary(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		maxBytes int64
		limit    string
	}{
		{"megabytes", 200 << 20, "200 MB"},
		{"exactly one megabyte", 1 << 20, "1 MB"},
		{"under a megabyte reads in kilobytes", 512 << 10, "512 KB"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			link := &fakeLink{}
			online := computers.NewOnline()
			online.Add(computers.NewMachine("m_1", "mini", link))
			s := testCheckpoints(c.maxBytes, fakeCerts{}, online, host)
			s.tooBig(context.Background(), store.Thread{ID: "th_1"}, store.Run{ID: "r_1", MachineID: pgval.PText("m_1")}, "files")
			want := "thread:th_1|cktoobig:th_1|The work is over " + c.limit + ", too big to carry to another computer; a move would start from the summary"
			if got := quietLines(host); len(got) != 1 || got[0] != want {
				t.Fatalf("lines = %q, want %q", got, want)
			}
			if len(link.events()) != 0 {
				t.Fatal("plain folders have no branch to push, yet the computer was told to push")
			}
			if len(host.audits) != 0 {
				t.Fatalf("audited %v", host.audits)
			}
		})
	}
}

func TestTooBigGitWorkIsPushedAsAWorkBranchOnce(t *testing.T) {
	t.Parallel()
	host := &fakeHost{}
	link := &fakeLink{}
	online := computers.NewOnline()
	online.Add(computers.NewMachine("m_1", "mini", link))
	s := testCheckpoints(5<<20, fakeCerts{}, online, host)
	th, run := store.Thread{ID: "th_1"}, store.Run{ID: "r_1", MachineID: pgval.PText("m_1")}
	s.tooBig(context.Background(), th, run, "git")
	s.tooBig(context.Background(), th, run, "git")

	want := "thread:th_1|cktoobig:th_1|The work is over 5 MB, so it is pushed as the work branch thread/th_1 for a move to fetch"
	if got := quietLines(host); len(got) != 1 || got[0] != want {
		t.Fatalf("lines = %q, want one %q", got, want)
	}
	evs := link.events()
	if len(evs) != 1 {
		t.Fatalf("the computer was told %d times, want once", len(evs))
	}
	if p := evs[0].GetRunPushBranch(); p.GetRun() != "r_1" || p.GetBranch() != "thread/th_1" {
		t.Fatalf("pushed %v", evs[0])
	}
	if len(host.audits) != 1 || host.audits[0].action != "checkpoint.push_branch" || host.audits[0].actor != "thread:th_1" {
		t.Fatalf("audits = %v", host.audits)
	}
}

func TestTooBigGitWorkOnAComputerThatIsAwayStillSaysSo(t *testing.T) {
	t.Parallel()
	host := &fakeHost{}
	s := testCheckpoints(5<<20, fakeCerts{}, computers.NewOnline(), host)
	s.tooBig(context.Background(), store.Thread{ID: "th_1"}, store.Run{ID: "r_1", MachineID: pgval.PText("m_gone")}, "git")
	if got := quietLines(host); len(got) != 1 {
		t.Fatalf("lines = %q, want one", got)
	}
}

func TestPushDecidedDeniedDoesNothing(t *testing.T) {
	t.Parallel()
	host := &fakeHost{}
	link := &fakeLink{}
	online := computers.NewOnline()
	online.Add(computers.NewMachine("m_1", "mini", link))
	s := testCheckpoints(1<<20, fakeCerts{}, online, host)
	s.PushDecided(context.Background(), &pb.Approval{Thread: "th_1", Facts: []string{"branch thread/th_1"}}, false)
	if host.emitCount() != 0 || len(link.events()) != 0 {
		t.Fatalf("a denied push emitted %d events and pushed %d", host.emitCount(), len(link.events()))
	}
}
