package late

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/project/carry"
)

// Bug H1 (project-host-resilience): late work was set aside and never read. Property: whatever every carried table
// holds at the copy and whatever changes after, also on a later schema with a column more, the late records are
// exactly the rows added or changed and the events past the copy's heads; a follower's rows are never late.
func TestTheReportListsExactlyTheLateRecords(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		copied, aside, want := Rows{}, Rows{}, map[string][]string{}
		later := rapid.Bool().Draw(rt, "later schema")
		for _, table := range carry.Names() {
			switch table {
			case "stream_heads":
				continue
			case "policy_files", "state_files", "state_heads", "state_changes", "agent_journals", "agent_lines", "agent_calls", "coordinator_agents":
				// Written again from the records wherever the project runs, or sent again by the agent's computer: never late,
				// new or changed.
				aside[table] = append(aside[table], encode(rt, row(rt, table, 0)))
				continue
			case "events":
				events(rt, copied, aside, want)
				continue
			}
			n := rapid.IntRange(0, 5).Draw(rt, table+" rows")
			for i := range n {
				r := row(rt, table, i)
				copied[table] = append(copied[table], encode(rt, r))
				switch rapid.SampledFrom([]string{"same", "same", "changed", "gone", "changed back"}).Draw(rt, table+" fate") {
				case "same", "changed back":
					aside[table] = append(aside[table], encode(rt, grow(r, later)))
				case "changed":
					if rapid.Bool().Draw(rt, "text changed") {
						r["text"] = r["text"].(string) + " and more"
					} else {
						// Past a float's precision: a bigint read as a float would not change.
						r["n"] = json.Number(strconv.FormatInt(int64(1)<<60+int64(i)+1, 10))
					}
					b := encode(rt, grow(r, later))
					aside[table] = append(aside[table], b)
					want[table] = append(want[table], string(b))
				}
			}
			for i := range rapid.IntRange(0, 3).Draw(rt, table+" new") {
				b := encode(rt, grow(row(rt, table, 100+i), later))
				aside[table] = append(aside[table], b)
				want[table] = append(want[table], string(b))
			}
		}
		took := takeInBatches(rt, copied)

		got, err := Late(took, aside)
		if err != nil {
			rt.Fatal(err)
		}
		for _, table := range carry.Names() {
			g := strs(got[table])
			w := want[table]
			slices.Sort(g)
			slices.Sort(w)
			if !slices.Equal(g, w) {
				rt.Fatalf("%s: late %v, want %v", table, g, w)
			}
		}
		if got.Empty() != (len(want) == 0) {
			rt.Fatalf("empty %v with %d tables late", got.Empty(), len(want))
		}
	})
}

// events puts the copy's events of two streams with their heads into copied, the same and later ones into aside.
func events(rt *rapid.T, copied, aside Rows, want map[string][]string) {
	for _, stream := range []string{"chat:p1", "thread:t1"} {
		n := rapid.IntRange(0, 4).Draw(rt, stream+" copied")
		k := rapid.IntRange(0, 3).Draw(rt, stream+" late")
		for seq := 1; seq <= n+k; seq++ {
			b := encode(rt, map[string]any{
				"stream": stream, "seq": seq, "id": strconv.Itoa(seq), "kind": "chat.message",
				"ts": time.Unix(int64(seq), 0).UTC().Format(time.RFC3339Nano), "body": map[string]any{"seq": strconv.Itoa(seq)},
			})
			aside["events"] = append(aside["events"], b)
			if seq <= n {
				copied["events"] = append(copied["events"], b)
			} else {
				want["events"] = append(want["events"], string(b))
			}
		}
		if n > 0 {
			copied["stream_heads"] = append(copied["stream_heads"], encode(rt, map[string]any{"stream": stream, "seq": n}))
		}
		aside["stream_heads"] = append(aside["stream_heads"], encode(rt, map[string]any{"stream": stream, "seq": n + k}))
	}
}

func row(rt *rapid.T, table string, i int) map[string]any {
	return map[string]any{
		"id": fmt.Sprintf("%s-%d", table, i), "text": rapid.SampledFrom([]string{"a", "b", "<tag> & \"quote\""}).Draw(rt, "text"),
		"n": json.Number(strconv.FormatInt(int64(1)<<60+int64(i), 10)), "nested": map[string]any{"z": 1, "a": []any{"x", nil}}, "gone": nil,
	}
}

// grow is a row as a later schema exports it: with a column more.
func grow(r map[string]any, later bool) map[string]any {
	out := maps.Clone(r)
	if later {
		out["added_later"] = "default"
	}
	return out
}

func encode(rt *rapid.T, r map[string]any) json.RawMessage {
	b, err := json.Marshal(r)
	if err != nil {
		rt.Fatal(err)
	}
	return b
}

// takeInBatches reads the copy as a copy file holds it: table by table in any order, each in batches.
func takeInBatches(rt *rapid.T, copied Rows) Took {
	k := NewTaking()
	tables := make([]string, 0, len(copied))
	for t := range copied {
		tables = append(tables, t)
	}
	slices.Sort(tables)
	tables = rapid.Permutation(tables).Draw(rt, "order")
	for _, t := range tables {
		rows := copied[t]
		for len(rows) > 0 {
			n := rapid.IntRange(1, len(rows)).Draw(rt, "batch")
			b, err := json.Marshal(rows[:n])
			if err != nil {
				rt.Fatal(err)
			}
			if err := k.Add(t, b); err != nil {
				rt.Fatal(err)
			}
			rows = rows[n:]
		}
	}
	return k.Took(time.Now())
}

func strs(rows []json.RawMessage) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, string(r))
	}
	return out
}
