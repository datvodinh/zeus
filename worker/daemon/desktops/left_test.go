package desktops

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/worker/daemon/sidecar"
)

// up is the desktop of a run with something typed on it.
func (w *world) up(t *testing.T, run string) *Desktop {
	t.Helper()
	k := w.set.Get("run:"+run, run)
	if err := w.at(t, k).Call(deadline(t), "type", map[string]string{"text": run}, nil); err != nil {
		t.Fatal(err)
	}
	return k
}

func (w *world) at(t *testing.T, k *Desktop) *sidecar.Client {
	t.Helper()
	c, err := k.Client(deadline(t))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func typed(t *testing.T, c *sidecar.Client) (text string) {
	t.Helper()
	if err := c.Call(deadline(t), "typed", nil, &text); err != nil {
		t.Fatal(err)
	}
	return text
}

// count is how often the sidecars were asked for something.
func (w *world) count(method string) (n int) {
	for _, c := range w.calls() {
		if strings.HasPrefix(c, method+" ") {
			n++
		}
	}
	return n
}

// The next daemon finds what an agent has on its desktop, also when this one had no time for anything. After the computer
// itself went down there is only a box, and the agent has another desktop.
func TestAnAgentsDesktopOutlivesTheDaemon(t *testing.T) {
	t.Parallel()
	for how, c := range map[string]struct {
		ends    func(w *world, k *Desktop)
		text    string
		started int
	}{
		"left":   {func(w *world, k *Desktop) { w.set.Leave(k); w.endLife() }, "r1", 1},
		"killed": {func(w *world, _ *Desktop) { w.endLife() }, "r1", 1},
		"went down": {func(w *world, k *Desktop) {
			w.endLife()
			k.box.End()()
		}, "", 2},
	} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, "ok")
			c.ends(w, w.up(t, "r1"))
			w = w.next(t)
			k := w.set.Get("run:r1", "r1")
			sc := w.at(t, k)
			if text := typed(t, sc); text != c.text || sc.W != 1280 || sc.H != 800 || w.count("start") != c.started {
				t.Fatalf("it is %dx%d with %q on it, and %d were started", sc.W, sc.H, text, w.count("start"))
			}
			eventually(t, "the reports", func() bool { return slices.Equal(w.reports("run:r1"), []string{"booting/r1", "ready/r1"}) })
			w.set.Drop(k)
			eventually(t, "its end", func() bool { return w.count("stop") == c.started && len(boxes(t, w.dir)) == 0 })
		})
	}
}

// What an earlier daemon had for a run that is over is of no use to anybody.
func TestADesktopWhoseRunIsOverIsSwept(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	for _, run := range []string{"r1", "r2", "r3"} {
		w.up(t, run)
	}
	w.endLife()
	w = w.next(t)
	k := w.set.Get("run:r1", "r1")
	w.set.Sweep([]string{"r2"}) // its place is not open yet
	eventually(t, "the end of r3's", func() bool { return slices.Equal(boxes(t, w.dir), []string{"r1", "r2"}) })
	for _, k := range []*Desktop{k, w.set.Get("run:r2", "r2")} {
		if text := typed(t, w.at(t, k)); "run:"+text != k.id {
			t.Errorf("%s has %q on it", k.id, text)
		}
	}
	if n := w.count("stop"); n != 1 {
		t.Errorf("%d were closed", n)
	}
}

// Whatever is asked of a sandbox that is gone comes to nothing, so the next that an agent does has another one.
func TestADesktopThatEndedByItselfIsBootedAgain(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"run:r1", "host:mac_1"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, "ok")
			k := w.set.Get(id, "r1")
			c := w.at(t, k)
			_ = c.Call(deadline(t), "type", map[string]string{"text": "lost"}, nil)
			if err := c.Call(deadline(t), "die", nil, nil); err == nil {
				t.Fatal("it answers")
			}
			eventually(t, "the off report", func() bool { return slices.Contains(w.reports(id), "off/r1") })
			if text := typed(t, w.at(t, k)); text != "" || w.count("start") != 2 || !k.LentTo("r1") {
				t.Errorf("%q is on it, %d were started, and it is lent to r1: %v", text, w.count("start"), k.LentTo("r1"))
			}
		})
	}
}
