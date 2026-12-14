package media

import (
	"bytes"
	"log/slog"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/media"
)

func encode(t interface{ Fatal(...any) }, in media.Input) []byte {
	var b bytes.Buffer
	if err := media.Write(&b, media.Record{Kind: media.KindInput, Input: in}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func drawInput(t *rapid.T) media.Input {
	switch rapid.IntRange(0, 4).Draw(t, "op") {
	case 0:
		return media.Input{Op: media.InputMove, X: rapid.Uint16().Draw(t, "x"), Y: rapid.Uint16().Draw(t, "y")}
	case 1:
		return media.Input{Op: media.InputKeyDown, Key: rapid.Uint16().Draw(t, "key")}
	case 2:
		return media.Input{Op: media.InputButtonUp, Button: media.ButtonLeft}
	case 3:
		return media.Input{Op: media.InputWheel, DY: int16(rapid.IntRange(-240, 240).Draw(t, "dy"))}
	default:
		return media.Input{Op: media.InputReleaseAll}
	}
}

// TestInputComesOnlyFromTheDriver: whoever watches and whoever the broker names, the computer gets exactly the
// driver's input from the channel it belongs on, and a release each time the driver goes.
func TestInputComesOnlyFromTheDriver(t *testing.T) {
	t.Parallel()
	viewers := []string{"", "a", "b", "c"}
	rapid.Check(t, func(t *rapid.T) {
		s := newSession("s", "m", "w", "h264", slog.New(slog.DiscardHandler))
		c := &computer{box: newOutbox()}
		s.attach(c)
		var got, want []media.Record
		driver := ""
		for range rapid.IntRange(1, 60).Draw(t, "steps") {
			if rapid.IntRange(0, 3).Draw(t, "act") == 0 {
				v := rapid.SampledFrom(viewers).Draw(t, "driver")
				if v != driver && driver != "" {
					want = append(want, media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputReleaseAll}})
				}
				driver = v
				s.drive(v)
			} else {
				v := rapid.SampledFrom(viewers).Draw(t, "from")
				ch := channel(rapid.IntRange(0, 1).Draw(t, "channel"))
				in := drawInput(t)
				if v != "" && v == driver && (in.Op == media.InputMove) == (ch == channelMoves) {
					want = append(want, media.Record{Kind: media.KindInput, Input: in})
				}
				s.input(v, ch, encode(t, in))
			}
			got = append(got, c.box.take()...)
		}
		if len(got) != len(want) {
			t.Fatalf("the computer got %d records, want %d", len(got), len(want))
		}
		for i := range want {
			if !media.Equal(got[i], want[i]) {
				t.Fatalf("record %d is %+v, want %+v", i, got[i], want[i])
			}
		}
	})
}

func TestInputThatIsNotOneRecordIsDropped(t *testing.T) {
	t.Parallel()
	s := newSession("s", "m", "w", "h264", slog.New(slog.DiscardHandler))
	c := &computer{box: newOutbox()}
	s.attach(c)
	s.drive("a")
	k := encode(t, media.Input{Op: media.InputKeyDown, Key: 4})
	for _, data := range [][]byte{nil, k[:len(k)-1], append(append([]byte{}, k...), k...), {0, 0, 0, 1, 1}} {
		s.input("a", channelKeys, data)
	}
	if got := c.box.take(); len(got) != 0 {
		t.Fatalf("passed on %d records from malformed messages", len(got))
	}
}
