package models

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type fixture struct {
	svc  *Service
	db   *settings
	host *host
	link *link
}

// newFixture is a catalog with nothing stored and no computer online.
func newFixture() *fixture {
	f := &fixture{db: &settings{rows: map[string][]byte{}}, host: &host{providers: map[string]string{}}, link: &link{}}
	f.svc = New(store.New(f.db), slog.New(slog.NewTextHandler(io.Discard, nil)), f.host)
	return f
}

func (f *fixture) online() *computers.Machine {
	m := computers.NewMachine("m_1", "studio", f.link)
	f.host.mu.Lock()
	f.host.machine = m
	f.host.mu.Unlock()
	return m
}

// stored puts a list in the settings table as the catalog keeps it.
func (f *fixture) stored(t *testing.T, m *pb.Models) {
	t.Helper()
	b, err := protojson.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	f.db.put("models:"+m.Harness, b)
}

func (f *fixture) catalog(t *testing.T, harness string) *pb.Models {
	t.Helper()
	b := f.db.get("models:" + harness)
	if b == nil {
		return nil
	}
	m := &pb.Models{}
	if err := protojson.Unmarshal(b, m); err != nil {
		t.Fatalf("the stored list is not a Models message: %v", err)
	}
	return m
}

func list(ids ...string) []*pb.ModelInfo {
	out := make([]*pb.ModelInfo, 0, len(ids))
	for _, id := range ids {
		out = append(out, &pb.ModelInfo{Id: id})
	}
	return out
}

func nowMs() int64 { return time.Now().UnixMilli() }

func wantBadRequest(t *testing.T, err error) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "bad_request" {
		t.Fatalf("error %v, want a bad_request", err)
	}
}

func TestListRefusesAHarnessWithNoModelList(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.online()
	for _, h := range []string{"", "script", "computer-use", "Claude-Code", "codex "} {
		_, err := f.svc.List(context.Background(), h, true)
		wantBadRequest(t, err)
	}
	if n := len(f.link.events()); n != 0 {
		t.Fatalf("%d probes were sent for harnesses with no list", n)
	}
}

func TestListWithNothingStoredAndNoComputerSaysOffline(t *testing.T) {
	t.Parallel()
	f := newFixture()
	m, err := f.svc.List(context.Background(), "codex", false)
	if err != nil {
		t.Fatal(err)
	}
	if m.Harness != "codex" || m.Error != "offline" || m.Refreshing || len(m.Models) != 0 {
		t.Fatalf("got %v, want an empty codex list with error offline", m)
	}
}

func TestListWithNothingStoredAsksAComputerOnce(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.online()
	ctx := context.Background()
	for i := range 3 {
		m, err := f.svc.List(ctx, "claude-code", i == 2)
		if err != nil {
			t.Fatal(err)
		}
		if !m.Refreshing || m.Error != "" {
			t.Fatalf("call %d: got %v, want a list that is refreshing", i+1, m)
		}
	}
	evs := f.link.events()
	if len(evs) != 1 {
		t.Fatalf("%d probes were sent while one was running, want 1", len(evs))
	}
	if got := evs[0].GetModelsProbe().GetHarness(); got != "claude-code" {
		t.Fatalf("the probe asks for %q, want claude-code", got)
	}
	if len(f.host.audits) != 1 || f.host.audits[0] != (audited{"m_1", "models.probe"}) {
		t.Fatalf("audit %v, want one models.probe by m_1", f.host.audits)
	}
	// A probe for one harness does not hold back another's.
	if m, _ := f.svc.List(ctx, "codex", false); !m.Refreshing || len(f.link.events()) != 2 {
		t.Fatalf("codex was not probed while claude-code's probe runs: %v", m)
	}
}

func TestListShowsAFreshListWithoutAsking(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.online()
	f.stored(t, &pb.Models{Harness: "codex", Models: list("gpt-a", "gpt-b"), FetchedMs: nowMs() - 10*60*1000, MachineName: "studio"})
	m, err := f.svc.List(context.Background(), "codex", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Models) != 2 || m.Models[0].Id != "gpt-a" || m.Refreshing || m.Error != "" {
		t.Fatalf("got %v, want the stored list, not refreshing", m)
	}
	if n := len(f.link.events()); n != 0 {
		t.Fatalf("%d probes were sent for a fresh list", n)
	}
	if m, _ = f.svc.List(context.Background(), "codex", true); !m.Refreshing || len(f.link.events()) != 1 {
		t.Fatalf("asking to refresh did not probe: %v", m)
	}
}

func TestListAsksAgainWhenTheListIsOld(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.stored(t, &pb.Models{Harness: "codex", Models: list("gpt-a"), FetchedMs: nowMs() - 2*60*60*1000})
	m, err := f.svc.List(context.Background(), "codex", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Models) != 1 || m.Error != "" || m.Refreshing {
		t.Fatalf("with no computer online: got %v, want the old list as it is", m)
	}
	f.online()
	if m, _ = f.svc.List(context.Background(), "codex", false); !m.Refreshing || len(m.Models) != 1 {
		t.Fatalf("with a computer online: got %v, want the old list, refreshing", m)
	}
}

func TestListShowsAFailedProbeUntilYouAskAgain(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.online()
	f.stored(t, &pb.Models{Harness: "codex", Error: "not signed in", FetchedMs: nowMs()})
	m, _ := f.svc.List(context.Background(), "codex", false)
	if m.Error != "not signed in" || m.Refreshing || len(f.link.events()) != 0 {
		t.Fatalf("got %v with %d probes, want the failure shown and no probe", m, len(f.link.events()))
	}
	if m, _ = f.svc.List(context.Background(), "codex", true); !m.Refreshing {
		t.Fatalf("Retry did not probe: %v", m)
	}
}

func TestListTreatsAStoredListItCannotReadAsNone(t *testing.T) {
	t.Parallel()
	for name, raw := range map[string]string{
		"not JSON": `{"harness":"codex","models":[`, "another shape": `{"models":"all of them"}`, "a JSON string": `"codex"`, "empty": ``,
	} {
		f := newFixture()
		f.db.put("models:codex", []byte(raw))
		m, err := f.svc.List(context.Background(), "codex", false)
		if err != nil || m.Error != "offline" || len(m.Models) != 0 {
			t.Errorf("%s: got %v, err %v; want an empty list with error offline", name, m, err)
		}
		if f.svc.Lists(context.Background(), "codex", "gpt-a") {
			t.Errorf("%s: a list that cannot be read lists a model", name)
		}
	}
}

func TestListReadsAStoredListWithFieldsItDoesNotKnow(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.db.put("models:codex", []byte(`{"harness":"codex","models":[{"id":"gpt-a","later":true}],"fetchedMs":"`+
		time.Now().Format("20060102")+`","newField":1}`))
	if !f.svc.Lists(context.Background(), "codex", "gpt-a") {
		t.Fatal("a list written by a newer broker was not read")
	}
}

func TestProbeAsksOnlyTheNamedComputer(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.online()
	if !f.svc.Probe(context.Background(), "codex", "m_1") {
		t.Fatal("Probe reports no probe running with a computer online")
	}
	if len(f.host.askedOnly) != 1 || f.host.askedOnly[0] != "m_1" {
		t.Fatalf("the host was asked for %v, want only m_1", f.host.askedOnly)
	}
}

func TestProbeThatCannotReachTheComputerIsNotRunning(t *testing.T) {
	t.Parallel()
	f := newFixture()
	f.online()
	f.link.pushErr = errors.New("socket closed")
	if f.svc.Probe(context.Background(), "codex", "") {
		t.Fatal("Probe reports a probe running although the push failed")
	}
	if len(f.host.audits) != 0 {
		t.Fatalf("a probe that was never sent was audited: %v", f.host.audits)
	}
	m, _ := f.svc.List(context.Background(), "codex", false)
	if m.Refreshing || m.Error != "offline" {
		t.Fatalf("after a failed push: got %v, want offline and not refreshing", m)
	}
	f.link.mu.Lock()
	f.link.pushErr = nil
	f.link.mu.Unlock()
	if !f.svc.Probe(context.Background(), "codex", "") || len(f.link.events()) != 1 {
		t.Fatal("after a failed push the next probe was not sent")
	}
}
