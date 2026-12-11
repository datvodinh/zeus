package main

import (
	"testing"
	"time"
)

func TestRemoveArgsTakeTheIdAndTheFlagsInAnyOrder(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"w_a", "-yes"}, {"-yes", "w_a"}, {"--yes", "w_a", "-wait=5s"}, {"-wait", "5s", "w_a", "-yes"}} {
		id, yes, wait, err := removeArgs(args)
		if err != nil || id != "w_a" || !yes {
			t.Errorf("removeArgs(%q) = %q, %v, %v; want w_a and -yes", args, id, yes, err)
		}
		if wait != time.Minute && wait != 5*time.Second {
			t.Errorf("removeArgs(%q) wait = %v", args, wait)
		}
	}
	if id, yes, wait, err := removeArgs([]string{"w_a"}); err != nil || id != "w_a" || yes || wait != time.Minute {
		t.Errorf("removeArgs(w_a) = %q, %v, %v, %v; want no -yes and a minute", id, yes, wait, err)
	}
	for _, args := range [][]string{{"w_a", "w_b", "-yes"}, {"w_a", "-force"}, {"w_a", "-wait"}, {"w_a", "-wait=soon"}, {"-yes=maybe", "w_a"}} {
		if _, _, _, err := removeArgs(args); err == nil {
			t.Errorf("removeArgs(%q) took it", args)
		}
	}
}
