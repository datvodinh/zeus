package placement

import (
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// No bug behind this one: the rule was checked in the invariants pass and held. It is kept so it stays true.
// Property: for any request and any set of computers, a thread is either paused with no computer named, or placed
// on a listed computer that is approved, connected, not one to avoid, of a fitting role and environment, with
// room, and with a harness that computer has, that the request allows and that has headroom.
func TestPlaceOnlyPicksAComputerThatFits(t *testing.T) {
	harnesses := []string{"claude", "codex", "opencode", "gemini", "grok"}
	some := func(t *rapid.T, label string) []string {
		return rapid.SliceOfDistinct(rapid.SampledFrom(harnesses), rapid.ID[string]).Draw(t, label)
	}
	rapid.Check(t, func(t *rapid.T) {
		var machines []Machine
		for i := range rapid.IntRange(0, 6).Draw(t, "computers") {
			id := string(rune('a' + i))
			machines = append(machines, Machine{
				ID: id, Name: rapid.SampledFrom([]string{"mac", "server", id}).Draw(t, "name"),
				Role:      rapid.SampledFrom([]string{"code", "computer", "capability"}).Draw(t, "role"),
				Env:       rapid.SampledFrom([]string{"dev", "prod"}).Draw(t, "env"),
				Harnesses: some(t, "has"),
				Online:    rapid.Bool().Draw(t, "online"), Approved: rapid.Bool().Draw(t, "approved"),
				Running: rapid.IntRange(0, 3).Draw(t, "running"), Capacity: rapid.IntRange(0, 3).Draw(t, "capacity"),
			})
		}
		req := Request{
			Needs: Needs{
				Kind:   rapid.SampledFrom([]string{"", "code", "computer"}).Draw(t, "kind"),
				Env:    rapid.SampledFrom([]string{"", "dev", "prod"}).Draw(t, "needs env"),
				Prefer: rapid.SliceOf(rapid.SampledFrom([]string{"mac", "server", "a"})).Draw(t, "prefer"),
			},
			Harness:   rapid.SampledFrom(append([]string{""}, harnesses...)).Draw(t, "fixed harness"),
			Available: some(t, "available"),
			Avoid:     rapid.SliceOf(rapid.SampledFrom([]string{"a", "b", "c"})).Draw(t, "avoid"),
		}
		d := Place(req, machines)
		if d.Paused {
			if d.Machine != "" {
				t.Fatalf("paused and placed on %s", d.Machine)
			}
			return
		}
		i := slices.IndexFunc(machines, func(m Machine) bool { return m.ID == d.Machine })
		if i < 0 {
			t.Fatalf("placed on %q, which is not a listed computer", d.Machine)
		}
		m := machines[i]
		roleOK := m.Role == "computer" || (req.Needs.Kind != "computer" && m.Role == "code")
		switch {
		case !m.Approved, !m.Online, slices.Contains(req.Avoid, m.ID), !roleOK:
			t.Fatalf("placed on %+v for %+v", m, req)
		case req.Needs.Env != "" && m.Env != req.Needs.Env:
			t.Fatalf("placed in %s, needs %s", m.Env, req.Needs.Env)
		case m.Capacity > 0 && m.Running >= m.Capacity:
			t.Fatalf("placed on a full computer: %d of %d", m.Running, m.Capacity)
		case !slices.Contains(m.Harnesses, d.Harness):
			t.Fatalf("harness %q is not on the computer (%v)", d.Harness, m.Harnesses)
		case req.Harness != "" && d.Harness != req.Harness:
			t.Fatalf("harness %q, the thread is fixed to %q", d.Harness, req.Harness)
		case len(req.Available) > 0 && !slices.Contains(req.Available, d.Harness):
			t.Fatalf("harness %q has no headroom (%v)", d.Harness, req.Available)
		}
	})
}
