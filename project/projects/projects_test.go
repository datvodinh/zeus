package projects

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type fakeHost struct {
	online   map[string]bool
	hostErr  map[string]error
	checked  []string
	repoErr  error
	repos    []string
	writeErr error
	written  []string
	audits   []string
	moved    []string
	mu       sync.Mutex
	emitted  []*pb.StreamEvent
	stopped  []string
}

func (h *fakeHost) StopRun(_ context.Context, machine, run string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopped = append(h.stopped, machine+":"+run)
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	ev.Stream = stream
	h.emitted = append(h.emitted, ev)
	return ev
}

// rows are the project rows put on the projects stream, in order.
func (h *fakeHost) rows() []*pb.Project {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*pb.Project
	for _, ev := range h.emitted {
		out = append(out, ev.GetProjectChanged().GetProject())
	}
	return out
}

func (h *fakeHost) Audit(_ context.Context, _, action string, _ any) {
	h.audits = append(h.audits, action)
}

func (h *fakeHost) MachineOnline(machine string) bool { return h.online[machine] }

func (h *fakeHost) CheckHost(_ context.Context, machine string) error {
	h.checked = append(h.checked, machine)
	return h.hostErr[machine]
}

func (h *fakeHost) HostMoved(_ context.Context, project, from, to string) {
	h.moved = append(h.moved, project+":"+from+">"+to)
}

func (h *fakeHost) Repository(_ context.Context, repo string, makeIt bool) error {
	if makeIt {
		repo += " (make)"
	}
	h.repos = append(h.repos, repo)
	return h.repoErr
}

func (h *fakeHost) WriteInstructions(_ context.Context, project, text string) error {
	h.written = append(h.written, project+":"+text)
	return h.writeErr
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want a wire error %q", err, code)
	}
}

func TestProjectFieldsFillDefaultsAndRefuseUnknownValues(t *testing.T) {
	t.Parallel()
	f, err := projectFields("  Web  ", "", "", "")
	if err != nil || f.name != "Web" || f.vis != "project" {
		t.Fatalf("projectFields = %+v, %v; want Web / project", f, err)
	}
	if f, err = projectFields("Web", "env", "", ""); err != nil || f.vis != "project" {
		t.Fatalf("the old env visibility = %+v, %v; want project", f, err)
	}
	f, err = projectFields("Web", "tree", "globe", "teal")
	if err != nil || f.vis != "tree" {
		t.Fatalf("projectFields = %+v, %v", f, err)
	}
	cases := []struct {
		name, vis, icon, color, want string
	}{
		{"", "", "", "", "needs a name"},
		{" \t\n", "", "", "", "needs a name"},
		{"Web", "all", "", "", "session visibility"},
		{"Web", "", "rocket", "", "unknown project icon rocket"},
		{"Web", "", "", "pink", "unknown project color pink"},
	}
	for _, c := range cases {
		_, err := projectFields(c.name, c.vis, c.icon, c.color)
		wantCode(t, err, "bad_request")
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("projectFields(%+v) error = %v, want one containing %q", c, err, c.want)
		}
	}
}

func TestCheckInstructionsRefusesASecret(t *testing.T) {
	t.Parallel()
	if err := checkInstructions("Use pnpm. Ask before deploys."); err != nil {
		t.Fatalf("plain instructions were refused: %v", err)
	}
	if err := checkInstructions(""); err != nil {
		t.Fatalf("empty instructions were refused: %v", err)
	}
	wantCode(t, checkInstructions("the key is sk-ant-api03-abcdEFGH"), "secret_in_state")
	wantCode(t, checkInstructions(strings.Repeat("x", 1<<20)+" AKIAIOSFODNN7EXAMPLE"), "secret_in_state")
}

func TestCreateRefusesBeforeAnythingIsWritten(t *testing.T) {
	t.Parallel()
	noHost := errors.New("that computer cannot host")
	cases := []struct {
		name string
		in   *pb.ProjectCreate
		host *fakeHost
		code string
		is   error
	}{
		{name: "no name", in: &pb.ProjectCreate{Repository: "acme/web"}, code: "bad_request"},
		{name: "unknown avatar", in: &pb.ProjectCreate{Name: "Web", Avatar: "wizard-9"}, code: "bad_request"},
		{name: "a secret in the instructions", in: &pb.ProjectCreate{Name: "Web", Instructions: "token AKIAIOSFODNN7EXAMPLE"}, code: "secret_in_state"},
		{name: "a computer that cannot host", in: &pb.ProjectCreate{Name: "Web", CoordinatorMachine: "m1"}, host: &fakeHost{hostErr: map[string]error{"m1": noHost}}, is: noHost},
		{name: "no repository", in: &pb.ProjectCreate{Name: "Web"}, code: "repository_required"},
		{name: "blank repository", in: &pb.ProjectCreate{Name: "Web", Repository: "  "}, code: "repository_required"},
		{name: "a repository that is no owner/name", in: &pb.ProjectCreate{Name: "Web", Repository: "https://github.com/acme/web"}, code: "bad_request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := c.host
			if h == nil {
				h = &fakeHost{}
			}
			_, err := New(nil, nil, h).Create(context.Background(), who.Identity{UserID: "u1"}, c.in)
			if c.is != nil {
				if !errors.Is(err, c.is) {
					t.Fatalf("Create error = %v, want %v", err, c.is)
				}
			} else {
				wantCode(t, err, c.code)
			}
			if len(h.repos)+len(h.written)+len(h.audits)+len(h.rows()) != 0 {
				t.Errorf("a refused create reached the host: %+v", h)
			}
		})
	}
}

func TestStandbyChoice(t *testing.T) {
	t.Parallel()
	cannot := errors.New("cannot host")
	cases := []struct {
		name          string
		on, had       string
		moveTo, asked string
		want          string
		code          string
		is            error
		checked       bool
	}{
		{name: "nothing asked keeps it", on: "m1", had: "m2", want: "m2"},
		{name: "nothing asked and none", on: "m1", want: ""},
		{name: "turned off", on: "m1", had: "m2", asked: StandbyOff, want: ""},
		{name: "moving the coordinator onto its standby clears it", on: "m1", had: "m2", moveTo: "m2", want: ""},
		{name: "the same one again is not checked again", on: "m1", had: "m2", asked: "m2", want: "m2"},
		{name: "a new one is checked and taken", on: "m1", had: "m2", asked: "m3", want: "m3", checked: true},
		{name: "a first one is checked and taken", on: "m1", asked: "m2", want: "m2", checked: true},
		{name: "no coordinator computer yet", asked: "m2", code: "bad_request"},
		{name: "the coordinator's own computer", on: "m1", asked: "m1", code: "bad_request"},
		{name: "the computer the coordinator moves to", on: "m1", moveTo: "m3", asked: "m3", code: "bad_request"},
		{name: "the old standby while moving onto it", on: "m1", had: "m2", moveTo: "m2", asked: "m2", code: "bad_request"},
		{name: "one that cannot host", on: "m1", asked: "bad", is: cannot, checked: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := &fakeHost{hostErr: map[string]error{"bad": cannot}}
			s := New(nil, nil, h)
			got, err := s.standbyChoice(context.Background(),
				store.Project{CoordinatorMachine: c.on, CoordinatorStandby: c.had},
				&pb.ProjectUpdate{CoordinatorMachine: c.moveTo, CoordinatorStandby: c.asked})
			switch {
			case c.is != nil:
				if !errors.Is(err, c.is) {
					t.Fatalf("error = %v, want %v", err, c.is)
				}
			case c.code != "":
				wantCode(t, err, c.code)
			case err != nil || got != c.want:
				t.Fatalf("standbyChoice = %q, %v; want %q", got, err, c.want)
			}
			if (len(h.checked) > 0) != c.checked {
				t.Errorf("computers checked = %v, want checked = %v", h.checked, c.checked)
			}
		})
	}
}

func TestHostState(t *testing.T) {
	t.Parallel()
	s := New(nil, nil, &fakeHost{online: map[string]bool{"m1": true}})
	cases := []struct {
		p    store.Project
		want string
	}{
		{store.Project{}, "no_host"},
		{store.Project{CoordinatorMachine: "m2"}, "away"},
		{store.Project{CoordinatorMachine: "m1"}, "ready"},
		{store.Project{CoordinatorMachine: "m1", StandbyFor: "m2"}, "standby"},
		{store.Project{CoordinatorMachine: "m2", StandbyFor: "m1"}, "away"},
	}
	for _, c := range cases {
		if got := s.hostState(c.p); got != c.want {
			t.Errorf("hostState(%+v) = %q, want %q", c.p, got, c.want)
		}
	}
}
