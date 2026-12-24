package agents

import (
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
)

const workerQuick = `{"rules":[{"match":["start:"],"steps":[{"text":"On it."}]}]}`

// However far away the broker is, a thread's program waits for one answer of it, and not for one after another.
func TestAThreadStartsAtOnce(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerQuick})
	line := y.box.Behind(y.b)
	start := func(title string) time.Duration {
		at := time.Now()
		_, p := y.starts(title)
		p.reads("On it.")
		turns := kit.Calls(y.box.Calls(), "turn")
		return time.UnixMilli(int64(turns[len(turns)-1]["ts"].(float64))).Sub(at)
	}
	near := start("start: near")
	const there = time.Second // and as long back
	line.Far(there)
	// The computer hears of the thread, and what it asks then is answered.
	if far := start("start: far"); far > near+3*there+there/2 {
		t.Errorf("its program began after %v, and after %v when the broker was near", far, near)
	} else {
		t.Logf("%v near, %v far", near, far)
	}
}
