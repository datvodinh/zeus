package artifact

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"unicode/utf8"
)

// A table's limits. Comments pin to a row by its first cell.
const (
	maxTableColumns = 40
	maxRows         = 5000
	maxCell         = 500
)

// checkTable checks table.json: columns, and rows of one cell a column.
func checkTable(c *checker, m map[string]any) {
	c.object("", m, "title", "caption", "columns", "rows")
	c.text("", m, "title", MaxTitle, false)
	c.text("", m, "caption", 300, false)
	cols := c.list("", m, "columns", 1, maxTableColumns, true)
	for i, v := range cols {
		at := item("columns", i)
		col := c.object(at, v, "label", "prefix", "suffix", "decimals")
		if col == nil {
			continue
		}
		c.text(at, col, "label", 60, true)
		c.text(at, col, "prefix", 8, false)
		c.text(at, col, "suffix", 8, false)
		c.whole(at, col, "decimals", 0, 6, 0)
	}
	for i, v := range c.list("", m, "rows", 0, maxRows, true) {
		at := item("rows", i)
		row, ok := v.([]any)
		if !ok {
			c.bad(at, "is a list of cells, [...]")
			continue
		}
		if cols != nil && len(row) != len(cols) {
			c.bad(at, "has one cell a column: %d, not %d", len(cols), len(row))
		}
		for j, cell := range row {
			switch x := cell.(type) {
			case nil, bool:
			case string:
				if utf8.RuneCountInString(x) > maxCell {
					c.bad(item(at, j), "is at most %d characters", maxCell)
				}
			default:
				c.number(item(at, j), cell)
			}
		}
	}
}

// checkCSV checks a table as CSV: a first line that names the columns, then rows of the same number of cells.
func checkCSV(c *checker, b []byte) {
	if !utf8.Valid(b) {
		c.bad("", "is UTF-8 text")
		return
	}
	r := csv.NewReader(bytes.NewReader(b))
	head, err := r.Read()
	if err != nil {
		c.bad("", "has a first line that names the columns")
		return
	}
	if len(head) > maxTableColumns {
		c.bad("line 1", "has at most %d columns (it has %d)", maxTableColumns, len(head))
	}
	for i, h := range head {
		if h == "" || utf8.RuneCountInString(h) > 60 {
			c.bad("line 1", "names column %d in 1 to 60 characters", i+1)
		}
	}
	rows := 0
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line, _ := r.FieldPos(0)
		if err != nil {
			c.bad(csvLine(line), "%s", err.Error())
			return
		}
		if rows++; rows > maxRows {
			c.bad("", "has at most %d rows", maxRows)
			return
		}
		for _, cell := range rec {
			if utf8.RuneCountInString(cell) > maxCell {
				c.bad(csvLine(line), "has a cell over %d characters", maxCell)
				break
			}
		}
	}
}

func csvLine(n int) string { return "line " + strconv.Itoa(n) }
