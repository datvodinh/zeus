package desktops

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// Rule: a person only watches an agent's desktop (remote-desktop D2). Taking over an agent's sandbox was removed, so
// however control and input messages for run: and sandbox: desktops are ordered, nobody drives one and no input for
// one reaches a computer.
func TestNoPersonDrivesAnAgentDesktop(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		r := newRig(Config{HandBack: time.Hour})
		r.auth.ok = rapid.Bool().Draw(t, "stepped up")
		ctx := context.Background()
		keys := []string{"run:r1", "sandbox:m1", "run:nope"}
		viewers := []*fakeViewer{{id: "a"}, {id: "b"}}
		steps := rapid.IntRange(1, 30).Draw(t, "steps")
		for range steps {
			key := rapid.SampledFrom(keys).Draw(t, "key")
			v := rapid.SampledFrom(viewers).Draw(t, "viewer")
			run, desktop := "", key
			if rapid.Bool().Draw(t, "by run") {
				if id, ok := strings.CutPrefix(key, "run:"); ok {
					run, desktop = id, ""
				}
			}
			switch rapid.IntRange(0, 3).Draw(t, "kind") {
			case 0:
				_ = r.s.Control(ctx, v, &pb.ScreenControl{Run: run, Desktop: desktop, TakeOver: true})
			case 1:
				_ = r.s.Control(ctx, v, &pb.ScreenControl{Run: run, Desktop: desktop, Background: true})
			case 2:
				_ = r.s.Control(ctx, v, &pb.ScreenControl{Run: run, Desktop: desktop})
			default:
				_ = r.s.Input(ctx, v, &pb.ScreenInput{Run: run, Desktop: desktop, Action: "click"})
			}
			for _, k := range keys {
				if r.s.Driving(k) {
					t.Fatalf("a person drives %s", k)
				}
			}
		}
		if got := r.link.inputs(); len(got) != 0 {
			t.Fatalf("the computer was sent %v for an agent's desktop", got)
		}
	})
}

// watched is a computer's daemon and its desktops, which outlive it. It says where they stand whenever it has a new
// connection, and again while nobody can say whose they are.
type watched struct {
	r     *rig
	up    map[string]string
	knows map[string]*pb.ScreenWatch
	owes  map[string][]string
	// meanwhile happens once while something is on its way to the daemon.
	meanwhile func()
}

func (d *watched) hears(ev *pb.Event) {
	w := ev.GetScreenWatch()
	if w == nil {
		return
	}
	if do := d.meanwhile; do != nil {
		d.meanwhile = nil
		do()
	}
	if d.up[w.Desktop] != "" {
		d.knows[w.Desktop] = w
	}
}

// starts has another daemon, and the broker saw the line of the last one end, or not.
func (d *watched) starts(isSeen bool) {
	if isSeen {
		d.r.s.MachineGone(context.Background(), "m1")
	}
	d.r.m = computers.NewMachine("m1", "one", &fakeLink{onPush: d.hears})
	d.r.s.online.Add(d.r.m)
	d.knows, d.owes = map[string]*pb.ScreenWatch{}, map[string][]string{}
	for id, state := range d.up {
		d.owes[id] = []string{state}
	}
	d.says()
}

func (d *watched) stands(id, state string) {
	if state == "off" {
		delete(d.up, id)
		delete(d.knows, id)
	} else {
		d.up[id] = state
	}
	d.owes[id] = append(d.owes[id], state)
	d.says()
}

func (d *watched) says() {
	for _, id := range slices.Sorted(maps.Keys(d.owes)) {
		for len(d.owes[id]) > 0 {
			dk := &pb.Desktop{Id: id, Kind: "sandbox", Run: strings.TrimPrefix(id, "run:"), State: d.owes[id][0]}
			if d.r.s.Report(context.Background(), d.r.m, dk) != nil {
				break
			}
			d.owes[id] = d.owes[id][1:]
		}
	}
}

// Bug: a daemon that was started again was not told who watches the desktops it had found, and the picture stood still.
// Rule: whatever comes in between, the daemon of a desktop that is up knows who watches it, and the broker how it stands.
func TestADaemonKnowsWhoWatches(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		r := newRig(Config{})
		r.h.addRun("r2", "m1", "running")
		d := &watched{r: r, up: map[string]string{}, knows: map[string]*pb.ScreenWatch{}, owes: map[string][]string{}}
		r.link.onPush = d.hears
		desks := rapid.SampledFrom([]string{"run:r1", "run:r2"})
		viewers := rapid.SampledFrom([]*fakeViewer{{id: "a"}, {id: "b"}})
		watches := func() func() {
			v, w := viewers.Draw(t, "app"), &pb.ScreenWatch{Desktop: desks.Draw(t, "desktop"), On: rapid.Bool().Draw(t, "on"), Thumb: rapid.Bool().Draw(t, "thumb")}
			return func() { _ = r.s.Watch(context.Background(), v, w) }
		}
		t.Repeat(map[string]func(*rapid.T){
			"an app watches": func(*rapid.T) { watches()() },
			"an app watches while the daemon is told": func(*rapid.T) { d.meanwhile = watches() },
			"a desktop is": func(*rapid.T) {
				d.stands(desks.Draw(t, "desktop"), rapid.SampledFrom([]string{"booting", "ready", "off"}).Draw(t, "state"))
			},
			"another daemon":      func(*rapid.T) { d.starts(rapid.Bool().Draw(t, "its end is seen")) },
			"the project is away": func(*rapid.T) { r.h.away, r.h.leaves = rapid.Bool().Draw(t, "now"), rapid.Bool().Draw(t, "soon") },
			"it is said again":    func(*rapid.T) { d.says() },
		})
		r.h.away, r.h.leaves = false, false
		d.says()
		if rapid.Bool().Draw(t, "another daemon at last") {
			d.starts(false)
		}
		if wrong := d.wrong(); wrong != "" {
			t.Fatal(wrong)
		}
	})
}

// wrong is what the daemon or the broker has other than it is.
func (d *watched) wrong() string {
	for _, id := range []string{"run:r1", "run:r2"} {
		if stands := d.r.s.desks[id].GetState(); stands != d.up[id] {
			return id + " is " + d.up[id] + ", and the broker has it " + stands
		}
		want, has := d.r.s.wanted(id, strings.TrimPrefix(id, "run:")), d.knows[id]
		if d.up[id] != "" && (want.On != has.GetOn() || want.Thumb != has.GetThumb()) {
			return id + " is watched, " + want.String() + ", and its daemon knows " + has.String()
		}
	}
	return ""
}
