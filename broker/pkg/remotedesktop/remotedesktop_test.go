package remotedesktop

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestTheRowSaysWhereTheRemoteDesktopStands(t *testing.T) {
	t.Parallel()
	helper := computers.Facts{Remote: true, RemoteCodecs: []string{"h264"}}
	on := helper
	on.RemoteOn = true
	for _, c := range []struct {
		name          string
		f             computers.Facts
		online        bool
		report        *pb.RemoteReport
		still         bool
		state, reason string
		nilRow        bool
	}{
		{name: "no capture helper", f: computers.Facts{RemoteOn: true}, online: true, nilRow: true},
		{name: "off", f: helper, online: true, state: "off"},
		{name: "on, offline", f: on, state: "unavailable", reason: "away"},
		{name: "on, nothing said yet", f: on, online: true, state: "allow"},
		{name: "on, still off on the computer", f: on, online: true, report: &pb.RemoteReport{State: "off"}, state: "allow"},
		{name: "ready", f: on, online: true, report: &pb.RemoteReport{State: "ready"}, still: true, state: "ready"},
		{name: "a watch failed", f: on, online: true, report: &pb.RemoteReport{State: "unavailable", Reason: "quic"}, state: "unavailable", reason: "quic"},
	} {
		s := New(nil, nil, nil, nil)
		if c.report != nil {
			s.live["m"] = &live{state: c.report.State, reason: c.report.Reason}
		}
		if c.still {
			s.live["m"].still = &pb.ScreenFrame{Jpeg: []byte{1}}
		}
		r := s.View("m", c.f, c.online)
		if c.nilRow {
			if r != nil {
				t.Errorf("%s: %v, want none", c.name, r)
			}
			continue
		}
		if r.GetState() != c.state || r.GetReason() != c.reason || (r.GetStillMs() != 0) != c.still || len(r.GetCodecs()) != 1 {
			t.Errorf("%s: %v, want %s (%s), still %v", c.name, r, c.state, c.reason, c.still)
		}
	}
}

type pushes struct{ got []*pb.Event }

func (p *pushes) ViewerID() string                           { return "v" }
func (p *pushes) Push(_ context.Context, ev *pb.Event) error { p.got = append(p.got, ev); return nil }

func TestAnAppThatStoppedOrLeftGetsNoStill(t *testing.T) {
	t.Parallel()
	s := New(nil, nil, nil, nil)
	s.live["m"] = &live{state: "ready", still: &pb.ScreenFrame{Desktop: "remote:m", Jpeg: []byte{1}, Thumb: true}}
	v := &pushes{}
	s.Watch(t.Context(), v, "m", true)
	if len(v.got) != 1 || v.got[0].GetScreenFrame().GetDesktop() != "remote:m" {
		t.Fatalf("the newest still at once: %v", v.got)
	}
	s.Watch(t.Context(), v, "m", false)
	if len(s.viewers("m")) != 0 {
		t.Fatal("a viewer that stopped is still reading")
	}
	s.Watch(t.Context(), v, "m", true)
	s.ViewerGone(v)
	if len(s.viewers("m")) != 0 {
		t.Fatal("a viewer that left is still reading")
	}
}

func TestTheCodecIsTheAppsFirstThatEveryoneHas(t *testing.T) {
	both, one := []string{"hevc", "h264"}, []string{"h264"}
	for _, c := range []struct {
		app      []string
		others   [][]string
		computer []string
		want     string
	}{
		{both, nil, both, "hevc"},
		{both, nil, one, "h264"},
		{[]string{"hevc"}, nil, one, "h264"},
		{one, nil, both, "h264"},
		{both, [][]string{both, both}, both, "hevc"},
		{both, [][]string{both, one}, both, "h264"},
		{both, [][]string{nil}, both, "h264"},
		{one, [][]string{both}, both, "h264"},
		{nil, nil, nil, "h264"},
	} {
		if got := pickCodec(c.app, c.others, c.computer); got != c.want {
			t.Errorf("pickCodec(%v, %v, %v) = %s, want %s", c.app, c.others, c.computer, got, c.want)
		}
	}
}

// Another app that asked for a new session may be gone before the old one is closed: the apps watching that one learn of
// its end only from the media process.
func TestASessionIsClosedOnTheMediaProcessAlsoForAnAppThatIsGone(t *testing.T) {
	t.Parallel()
	var got []string
	media := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
	}))
	defer media.Close()
	s := New(nil, nil, computers.NewOnline(), nil)
	s.Media = Media{API: media.URL, Host: "media"}
	ss := &session{id: "rs_1", machine: "m", viewers: map[string][]string{"v": nil}}
	s.sessions["m"] = ss
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	s.close(gone, ss)
	if len(got) != 1 || got[0] != "DELETE /v1/sessions/rs_1" {
		t.Fatalf("the media process heard %q", got)
	}
}
