package input

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"example.com/app/shared/media"
)

// recorder is a backend that writes down what it was asked to do.
type recorder struct{ calls []string }

func (r *recorder) move(x, y float64, held byte) {
	r.calls = append(r.calls, fmt.Sprintf("move %.2f,%.2f held %d", x, y, held))
}

func (r *recorder) button(b byte, down bool, clicks int) {
	r.calls = append(r.calls, fmt.Sprintf("button %d %v %d", b, down, clicks))
}

func (r *recorder) key(_ Codes, usage uint16, down bool) {
	r.calls = append(r.calls, fmt.Sprintf("key %#x %v", usage, down))
}

func (r *recorder) wheel(dx, dy int) { r.calls = append(r.calls, fmt.Sprintf("wheel %d,%d", dx, dy)) }
func (r *recorder) text(s string)    { r.calls = append(r.calls, "text "+s) }

func newTest() (*Injector, *recorder) {
	r := &recorder{}
	now := time.Unix(1000, 0)
	j := newInjector(r)
	j.now = func() time.Time { return now }
	return j, r
}

func TestAMoveEndsAClickRun(t *testing.T) {
	t.Parallel()
	j, r := newTest()
	j.Apply(media.Input{Op: media.InputButtonDown, Button: media.ButtonLeft})
	j.Apply(media.Input{Op: media.InputButtonUp, Button: media.ButtonLeft})
	j.Apply(media.Input{Op: media.InputMove, X: 30000, Y: 30000})
	j.Apply(media.Input{Op: media.InputButtonDown, Button: media.ButtonLeft})
	if got := r.calls[len(r.calls)-1]; got != "button 1 true 1" {
		t.Fatalf("got %q after a move", got)
	}
}

func TestUnknownKeysAndStrayUpsAreDropped(t *testing.T) {
	t.Parallel()
	j, r := newTest()
	j.Apply(media.Input{Op: media.InputKeyDown, Key: 0x03})
	j.Apply(media.Input{Op: media.InputButtonUp, Button: media.ButtonLeft})
	j.Apply(media.Input{Op: media.InputKeyUp, Key: 0x05})
	if len(r.calls) != 0 {
		t.Fatalf("got %q", r.calls)
	}
}

func TestWheelAndTextPassThrough(t *testing.T) {
	t.Parallel()
	j, r := newTest()
	j.Apply(media.Input{Op: media.InputWheel, DX: 0, DY: 120})
	j.Apply(media.Input{Op: media.InputText, Text: "hé"})
	if !slices.Equal(r.calls, []string{"wheel 0,120", "text hé"}) {
		t.Fatalf("got %q", r.calls)
	}
}

func sscan(c string, kind *string, id *int, down *bool, clicks *int) (int, error) {
	if n, err := fmt.Sscanf(c, "button %d %t %d", id, down, clicks); err == nil {
		*kind = "button"
		return n, nil
	}
	n, err := fmt.Sscanf(c, "key %v %t", id, down)
	*kind = "key"
	return n + 1, err
}
