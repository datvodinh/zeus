// Package late is what a computer wrote after the copy its standby took over: where that copy ended (Took), the
// rows set aside that it lacks (Late), their report (Build), and the thread the report becomes for the coordinator
// on the computer that holds the project (Service.Receive).
package late

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// Took is where a taken copy ended: each stream's head, and a hash of every other row it held, table by table.
type Took struct {
	TakenMs int64 `json:"taken_ms"`
	// CopiedMs is the time of the copy's last event: the report's window starts there.
	CopiedMs int64            `json:"copied_ms"`
	Streams  map[string]int64 `json:"streams"`
	Tables   map[string]Table `json:"tables"`
}

// Table is one table of a copy: the columns its rows had, and the hash of each row over them, sorted.
type Table struct {
	Cols []string `json:"cols"`
	Rows []string `json:"rows"`
}

// Taking reads a copy's rows, a batch at a time, as carry.Export wrote them.
type Taking struct {
	t Took
}

func NewTaking() *Taking {
	return &Taking{t: Took{Streams: map[string]int64{}, Tables: map[string]Table{}}}
}

// event is the part of an events row the late records read.
type event struct {
	Stream string          `json:"stream"`
	Seq    json.Number     `json:"seq"`
	Kind   string          `json:"kind"`
	Ts     time.Time       `json:"ts"`
	Body   json.RawMessage `json:"body"`
}

// Add reads a batch of rows of table.
func (k *Taking) Add(table string, rows []byte) error {
	var list []json.RawMessage
	if err := json.Unmarshal(rows, &list); err != nil {
		return fmt.Errorf("rows of %s: %w", table, err)
	}
	for _, row := range list {
		switch table {
		case "stream_heads":
			var h struct {
				Stream string      `json:"stream"`
				Seq    json.Number `json:"seq"`
			}
			if err := json.Unmarshal(row, &h); err != nil {
				return err
			}
			seq, err := h.Seq.Int64()
			if err != nil {
				return err
			}
			k.t.Streams[h.Stream] = seq
		case "events":
			var e event
			if err := json.Unmarshal(row, &e); err != nil {
				return err
			}
			k.t.CopiedMs = max(k.t.CopiedMs, e.Ts.UnixMilli())
		default:
			if followers[table] {
				continue
			}
			tb := k.t.Tables[table]
			if tb.Cols == nil {
				cols, err := columns(row)
				if err != nil {
					return err
				}
				tb.Cols = cols
			}
			h, err := Hash(row, tb.Cols)
			if err != nil {
				return err
			}
			tb.Rows = append(tb.Rows, h)
			k.t.Tables[table] = tb
		}
	}
	return nil
}

// Took is what was read, made at taken.
func (k *Taking) Took(taken time.Time) Took {
	t := k.t
	t.TakenMs = taken.UnixMilli()
	for name, tb := range t.Tables {
		slices.Sort(tb.Rows)
		t.Tables[name] = tb
	}
	return t
}

func decodeRow(row []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(row))
	// Numbers stay as their text, so a bigint is not rounded through a float.
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}

func columns(row []byte) ([]string, error) {
	m, err := decodeRow(row)
	if err != nil {
		return nil, err
	}
	cols := make([]string, 0, len(m))
	for c := range m {
		cols = append(cols, c)
	}
	slices.Sort(cols)
	return cols, nil
}

// Hash is a row's hash over cols: a column added since (a later schema) is left out, and one that is missing counts
// as null. With no cols every column counts.
func Hash(row []byte, cols []string) (string, error) {
	m, err := decodeRow(row)
	if err != nil {
		return "", err
	}
	if cols != nil {
		kept := make(map[string]any, len(cols))
		for _, c := range cols {
			kept[c] = m[c]
		}
		m = kept
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:12]), nil
}
