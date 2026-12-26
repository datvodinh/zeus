package late

import (
	"encoding/json"
	"slices"
)

// Rows are a project's rows by table, as carry.Export wrote them.
type Rows map[string][]json.RawMessage

// Add appends a batch of rows of table.
func (r Rows) Add(table string, rows []byte) error {
	var list []json.RawMessage
	if err := json.Unmarshal(rows, &list); err != nil {
		return err
	}
	r[table] = append(r[table], list...)
	return nil
}

// followers are tables whose rows follow other records, never late on their own: stream_heads the events, policy_files
// Settings, the state writer's own the records it commits from, coordinator_agents the wakes, and an agent's journal what
// its computer wrote, which has its events in the thread and gives the rest to whoever holds the project.
var followers = map[string]bool{
	"stream_heads": true, "policy_files": true, "state_files": true, "state_heads": true, "state_changes": true,
	"agent_journals": true, "agent_lines": true, "agent_calls": true, "coordinator_agents": true,
}

// Late are the rows of aside the copy did not hold: an event past its stream's head in the copy, and any other row
// that is not in the copy as it is, new or changed, but a follower's. A row that was in the copy and is gone from
// aside is not late: nothing was written.
func Late(t Took, aside Rows) (Rows, error) {
	out := Rows{}
	for table, rows := range aside {
		for _, row := range rows {
			late, err := isLate(t, table, row)
			if err != nil {
				return nil, err
			}
			if late {
				out[table] = append(out[table], row)
			}
		}
	}
	return out, nil
}

func isLate(t Took, table string, row json.RawMessage) (bool, error) {
	if followers[table] {
		return false, nil
	}
	if table == "events" {
		var e event
		if err := json.Unmarshal(row, &e); err != nil {
			return false, err
		}
		seq, err := e.Seq.Int64()
		if err != nil {
			return false, err
		}
		return seq > t.Streams[e.Stream], nil
	}
	tb := t.Tables[table]
	h, err := Hash(row, tb.Cols)
	if err != nil {
		return false, err
	}
	_, found := slices.BinarySearch(tb.Rows, h)
	return !found, nil
}

// Empty says whether no table has a row.
func (r Rows) Empty() bool {
	for _, rows := range r {
		if len(rows) > 0 {
			return false
		}
	}
	return true
}
