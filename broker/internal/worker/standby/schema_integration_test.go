//go:build integration

package standby

import (
	"encoding/json"
	"testing"

	"example.com/app/shared/common/tunnel"
)

func TestACopyIsMadeAgainWhenTheSchemaChanges(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name          string
		from, standby float64
		want          bool
	}{
		{"both computers updated past the copy", 8, 8, true},
		{"only the standby updated: its copy opens forward", 7, 8, false},
		{"only the project's computer updated: the standby keeps a copy it can open", 8, 7, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, fl, _ := newStandby(t)
			from := fl.Connect(t, "m1", script{
				tunnel.KindCopyList:     says(`{}`),
				tunnel.KindCopyMark:     says("mark"),
				tunnel.KindCopyOutBegin: says("mark"),
				tunnel.KindMoveOutNext:  pieces(t),
			}.answer)
			from.Open(t, c.from)
			to := fl.Connect(t, "m2", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 7, Mark: "mark"}})}.answer)
			to.Open(t, c.standby)
			fl.Hold(t, "m1", held("p1", "m1", "m2"))

			s.Pass(t.Context())

			begins := to.Frames(tunnel.KindCopyBegin)
			if !c.want {
				if len(begins) != 0 {
					t.Fatalf("copied again: %v", bodies(begins))
				}
				return
			}
			var begin tunnel.CopyBegin
			if len(begins) != 1 || json.Unmarshal(begins[0].Body, &begin) != nil || begin.Schema != 8 {
				t.Fatalf("copy.begin frames = %v, want one on schema 8", bodies(begins))
			}
			if c := bodies(to.Frames(tunnel.KindCopyCommit)); len(c) != 1 {
				t.Fatalf("commits = %v", c)
			}
		})
	}
}

func TestATakeoverWaitsForAStandbyWithANewerCopy(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	to := fl.Connect(t, "m2", script{
		tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 8, Mark: "mark"}}),
		tunnel.KindSideCall: says(`{}`),
	}.answer)
	to.Open(t, 7)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))
	fl.Hold(t, "m1", held("p2", "m1", "m2"))

	s.Pass(t.Context())
	s.Pass(t.Context())

	if n := len(to.Frames(tunnel.KindCopyTake)); n != 0 {
		t.Fatalf("%d take-overs with a copy newer than the standby's records", n)
	}
	if home(t, fl, "p1") != "m1" {
		t.Fatal("the project's home changed without a take-over")
	}

	to.Open(t, 8)
	s.Pass(t.Context())

	if n := len(to.Frames(tunnel.KindCopyTake)); n != 1 {
		t.Fatalf("%d take-overs once the standby updated, want 1", n)
	}
	if home(t, fl, "p1") != "m2" || home(t, fl, "p2") != "m1" {
		t.Fatal("not taken over once the standby updated, or the project with no copy was")
	}
}

func TestAnOlderCopyIsTakenOver(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	to := fl.Connect(t, "m2", script{
		tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 7, Mark: "mark"}}),
		tunnel.KindSideCall: says(`{}`),
	}.answer)
	to.Open(t, 8)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	s.Pass(t.Context())
	s.Pass(t.Context())

	if n := len(to.Frames(tunnel.KindCopyTake)); n != 1 || home(t, fl, "p1") != "m2" {
		t.Fatalf("%d take-overs with a copy older than the standby's records, want 1", n)
	}
}
