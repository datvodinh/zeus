package snapshots

import (
	"context"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/computers"
)

// Bug: off forgot the picture before it wrote the switch, so one that arrived in between was kept (PR 293).
// Property: wherever a picture lands while the switch goes off, and wherever it goes off while a picture is being
// kept, nothing is held or handed out once it is off.
func TestNothingOutlivesTurningPicturesOff(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		on := true
		s := service(&on)
		ctx := context.Background()
		var beforeWrite, afterWrite, afterRead func()
		run := func(f *func()) {
			if g := *f; g != nil {
				*f = nil
				g()
			}
		}
		read := s.facts
		s.facts = func(ctx context.Context, m string) (computers.Facts, bool) {
			f, ok := read(ctx, m)
			run(&afterRead)
			return f, ok
		}
		s.setOn = func(_ context.Context, _ string, v bool) error {
			run(&beforeWrite)
			on = v
			run(&afterWrite)
			return nil
		}
		for i := range rapid.IntRange(1, 6).Draw(t, "rounds") {
			picture := func() { s.Still(ctx, "m", frame(byte(i))) }
			off := func() { _ = s.store(ctx, "m", false) }
			_ = s.store(ctx, "m", true)
			if rapid.Bool().Draw(t, "had one") {
				picture()
			}
			switch rapid.SampledFrom([]string{"before the write", "after the write", "off while keeping", "after"}).Draw(t, "lands") {
			case "before the write":
				beforeWrite = picture
				off()
			case "after the write":
				afterWrite = picture
				off()
			case "off while keeping":
				afterRead = off
				picture()
			default:
				off()
				picture()
			}
			v := &viewer{id: "v"}
			s.Watch(ctx, v, "m", true)
			if s.live["m"] != nil || v.count() != 0 {
				t.Fatalf("a picture is held (%v) or handed out (%d) with the switch off", s.live["m"] != nil, v.count())
			}
			s.Watch(ctx, v, "m", false)
		}
	})
}
