package sessions

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAnyStringsKeepsOnlyTheStringsOfAList(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   any
		want []string
	}{
		{"nil", nil, nil},
		{"not a list", "th_1", nil},
		{"a typed list is not what JSON gives", []string{"th_1"}, nil},
		{"strings", []any{"th_1", "th_2"}, []string{"th_1", "th_2"}},
		{"mixed", []any{"th_1", 7.0, nil, true, "th_2", map[string]any{}}, []string{"th_1", "th_2"}},
		{"empty", []any{}, nil},
	}
	for _, c := range cases {
		if got := anyStrings(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: anyStrings = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestNumIsAJSONNumberOrZero(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   any
		want float64
	}{{nil, 0}, {3.5, 3.5}, {-2.0, -2}, {"7", 0}, {7, 0}, {true, 0}}
	for _, c := range cases {
		if got := num(c.in); got != c.want {
			t.Errorf("num(%#v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestEnvOfIsTheThreadsEnvironmentOrDev(t *testing.T) {
	t.Parallel()
	cases := []struct{ needs, want string }{
		{`{"env":"prod"}`, "prod"},
		{`{"env":"staging","kind":"code"}`, "staging"},
		{`{}`, "dev"},
		{``, "dev"},
		{`not json`, "dev"},
	}
	for _, c := range cases {
		if got := EnvOf(store.Thread{Needs: []byte(c.needs)}); got != c.want {
			t.Errorf("EnvOf(%q) = %q, want %q", c.needs, got, c.want)
		}
	}
}

func TestStatusIsHowASessionReadsToOtherThreads(t *testing.T) {
	t.Parallel()
	cases := []struct {
		state  string
		inTurn bool
		want   string
	}{
		{"needs_you", false, "blocked"},
		{"needs_you", true, "blocked"},
		{"done", false, "done"},
		{"done", true, "done"},
		{"failed", false, "failed"},
		{"working", true, "working"},
		{"working", false, "idle"},
		{"review_ready", false, "idle"},
		{"review_ready", true, "idle"},
		{"paused", false, "idle"},
		{"", false, "idle"},
	}
	s := newTestService(&fakeHost{})
	for _, c := range cases {
		th := store.Thread{State: c.state, InTurn: c.inTurn}
		if got := s.status(context.Background(), th); got != c.want {
			t.Errorf("status(%s, inTurn %v) = %q, want %q", c.state, c.inTurn, got, c.want)
		}
		if got, want := s.finished(context.Background(), th), c.state == "done" || c.state == "failed"; got != want {
			t.Errorf("finished(%s) = %v, want %v", c.state, got, want)
		}
	}
}

func TestInboundOfIsTheThreadsSettingThenItsEnvironmentsThenAccept(t *testing.T) {
	t.Parallel()
	host := &fakeHost{settings: &pb.Settings{EnvInbound: map[string]string{"prod": "refuse", "dev": ""}}}
	s := newTestService(host)
	cases := []struct {
		name string
		t    store.Thread
		want string
	}{
		{"its own setting wins", store.Thread{Inbound: "ask", Needs: []byte(`{"env":"prod"}`)}, "ask"},
		{"its environment's setting", store.Thread{Needs: []byte(`{"env":"prod"}`)}, "refuse"},
		{"an environment with an empty setting", store.Thread{Needs: []byte(`{"env":"dev"}`)}, "accept"},
		{"an environment with no setting", store.Thread{Needs: []byte(`{"env":"staging"}`)}, "accept"},
		{"no environment reads as dev", store.Thread{}, "accept"},
	}
	for _, c := range cases {
		if got := s.inboundOf(context.Background(), c.t); got != c.want {
			t.Errorf("%s: inboundOf = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestInboundRankOrdersAcceptAskRefuse(t *testing.T) {
	t.Parallel()
	if inboundRank("accept") >= inboundRank("ask") || inboundRank("ask") >= inboundRank("refuse") {
		t.Fatalf("ranks: accept %d, ask %d, refuse %d", inboundRank("accept"), inboundRank("ask"), inboundRank("refuse"))
	}
}

func TestSetInboundRefusesAValueThatIsNotASetting(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"allow", "ACCEPT", "ask ", "deny", "0"} {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			err := newTestService(host).SetInbound(context.Background(), "th_1", v, "you")
			if err == nil {
				t.Fatalf("SetInbound(%q) succeeded", v)
			}
			if code := codeOf(t, err); code != "bad_request" {
				t.Fatalf("code = %q, want bad_request", code)
			}
			if host.audits != 0 || host.emits != 0 {
				t.Fatal("a refused setting was audited or emitted")
			}
		})
	}
}

// Both answers are known from the two threads alone, before the project's visibility is read.
func TestVisibleToNeverCrossesProjectsOrShowsAThreadItself(t *testing.T) {
	t.Parallel()
	s := newTestService(&fakeHost{})
	a := store.Thread{ID: "th_a", ProjectID: "p_1"}
	if s.VisibleTo(context.Background(), a, store.Thread{ID: "th_b", ProjectID: "p_2", ParentID: pgval.PText("th_a")}) {
		t.Fatal("a thread sees a thread of another project")
	}
	if s.VisibleTo(context.Background(), a, a) {
		t.Fatal("a thread sees itself as a peer")
	}
}

func TestCutKeepsHistoryTextUnderItsLimit(t *testing.T) {
	t.Parallel()
	short := strings.Repeat("a", historyCut)
	if got := cut(short); got != short {
		t.Fatalf("text at the limit was cut to %d bytes", len(got))
	}
	got := cut(short + "bcd")
	if got != short+"…" {
		t.Fatalf("cut kept %d bytes ending %q", len(got), got[len(got)-5:])
	}
	if got := cut(""); got != "" {
		t.Fatalf("cut(\"\") = %q", got)
	}
}
