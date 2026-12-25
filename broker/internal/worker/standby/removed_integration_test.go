//go:build integration

package standby

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/tunnel"
)

// remove writes a computer down as removed, as Machines.Decide does.
func remove(t *testing.T, fl *homestest.Fleet, machine string) {
	t.Helper()
	if _, err := fl.Pool.Exec(t.Context(), `INSERT INTO machines (id, name, role, public_key, status) VALUES ($1, 'name of ' || $1, 'code', $2, 'revoked')
		ON CONFLICT (id) DO UPDATE SET status = 'revoked'`, machine, []byte(machine)); err != nil {
		t.Fatalf("remove %s: %v", machine, err)
	}
}

func lostWith(t *testing.T, fl *homestest.Fleet, project string) string {
	t.Helper()
	pr := fl.Homes.Row(t.Context(), project)
	if pr == nil {
		t.Fatalf("no row of %s is kept", project)
	}
	return pr.LostWith
}

// A removed computer's project with a standby that keeps a copy runs there at once, without the wait, and stays:
// the take names no computer to go back to. The aside written down for the removed computer is cleared.
func TestARemovedComputersProjectIsTakenOverAtOnce(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, time.Hour)
	to := fl.Connect(t, "m2", script{
		tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 1, Mark: "mark"}}),
		tunnel.KindSideCall: says(`{}`),
	}.answer)
	to.Open(t, 1)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))
	heard(t, fl, "m1", time.Second)

	s.Pass(t.Context())
	if n := len(to.Frames(tunnel.KindCopyTake)); n != 0 {
		t.Fatalf("%d take-overs before the computer was removed and before the wait", n)
	}

	remove(t, fl, "m1")
	s.ComputerRemoved(t.Context())

	takes := to.Frames(tunnel.KindCopyTake)
	var take tunnel.CopyTake
	if len(takes) != 1 || json.Unmarshal(takes[0].Body, &take) != nil {
		t.Fatalf("copy.take frames = %v, want one", bodies(takes))
	}
	if want := (tunnel.CopyTake{Project: "p1", Machine: "m2", Lost: "m1"}); take != want {
		t.Fatalf("copy.take = %+v, want %+v: the project stays on its standby", take, want)
	}
	if home(t, fl, "p1") != "m2" {
		t.Fatal("the project's home is not the standby")
	}
	if n := asides(t, fl); n != 0 {
		t.Fatalf("%d asides left for the removed computer", n)
	}
}

// A removed computer's project with only a backup stays away for a restore; one with neither copy nor backup is
// listed as lost with it, by name; both keep their place.
func TestARemovedComputersProjectWithoutACopy(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, time.Hour)
	s.Backed = func(_ context.Context, p string) (bool, error) { return p == "backed", nil }
	fl.Run(t, "m2", script{tunnel.KindCopyList: says(`{}`)}.answer)
	fl.Hold(t, "m1", held("backed", "m1", ""))
	fl.Hold(t, "m1", held("bare", "m1", ""))
	fl.Hold(t, "m1", held("nocopy", "m1", "m2"))
	fl.Hold(t, "m1", held("waits", "m1", "m3"))
	remove(t, fl, "m1")

	s.ComputerRemoved(t.Context())

	for p, want := range map[string]string{"backed": "", "bare": "name of m1", "nocopy": "name of m1", "waits": ""} {
		if got := lostWith(t, fl, p); got != want {
			t.Errorf("%s lost with %q, want %q", p, got, want)
		}
		if home(t, fl, p) != "m1" {
			t.Errorf("%s left its place", p)
		}
	}
	var listed []string
	for _, pr := range fl.Homes.AwayProjects(t.Context()) {
		if pr.LostWith != "" && pr.CoordinatorState == "away" {
			listed = append(listed, pr.Id)
		}
	}
	slices.Sort(listed)
	if !slices.Equal(listed, []string{"bare", "nocopy"}) {
		t.Fatalf("listed away as lost: %v", listed)
	}
}

// Bug: a backup that could not be looked up, for the moment in which the database was away, counted as none, and the
// project was listed as lost for good. It waits for a pass that knows.
func TestABackupNobodyCanLookUpLosesNoProject(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, time.Hour)
	away := errors.New("the database is away")
	s.Backed = func(context.Context, string) (bool, error) { return false, away }
	fl.Hold(t, "m1", held("p1", "m1", ""))
	remove(t, fl, "m1")

	s.ComputerRemoved(t.Context())
	if got := lostWith(t, fl, "p1"); got != "" {
		t.Fatalf("lost with %q while nobody knows whether a backup is kept", got)
	}
	away = nil
	s.ComputerRemoved(t.Context())
	if got := lostWith(t, fl, "p1"); got != "name of m1" {
		t.Fatalf("lost with %q once it is known that there is no backup", got)
	}
}

// A project its standby runs for a computer that is then removed stays there: the standby is told to stop waiting
// for that computer.
func TestAProjectOnItsStandbyStaysWhenItsComputerIsRemoved(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, time.Hour)
	m2 := fl.Run(t, "m2", script{tunnel.KindCopyList: says(`{}`), tunnel.KindSideCall: says(`{}`)}.answer)
	pr := held("p1", "m2", "")
	pr.StandbyFor = "m1"
	fl.Hold(t, "m2", pr)
	remove(t, fl, "m1")

	s.ComputerRemoved(t.Context())

	var calls []tunnel.SideCall
	for _, f := range m2.Frames(tunnel.KindSideCall) {
		var c tunnel.SideCall
		if json.Unmarshal(f.Body, &c) == nil && c.Op == tunnel.SideStandbyStays {
			calls = append(calls, c)
		}
	}
	if len(calls) != 1 || calls[0].Machine != "m1" {
		t.Fatalf("standby.stays calls = %+v, want one for m1", calls)
	}
	if n := len(m2.Frames(tunnel.KindCopyReturn)); n != 0 {
		t.Fatalf("%d gives back to a removed computer", n)
	}
}
