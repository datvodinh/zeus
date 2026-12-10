package carry

import (
	"testing"

	"pgregory.net/rapid"
)

// Rule: a project carried to another database arrives whole. However the rows are sized, Export's batches hold every
// row once and in order, none is empty, and a batch is over the limit only when it is that one row.
func TestPiecesKeepEveryRowInOrder(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		limit := rapid.IntRange(1, 64).Draw(t, "limit")
		rows := rapid.SliceOf(rapid.StringN(1, 96, -1)).Draw(t, "rows")
		var back []string
		for i, batch := range pieces(rows, limit) {
			if len(batch) == 0 {
				t.Fatalf("batch %d is empty", i)
			}
			size := 0
			for _, row := range batch {
				back = append(back, string(row))
				size += len(row)
			}
			if size > limit && len(batch) > 1 {
				t.Fatalf("batch %d holds %d rows and %d bytes, over the limit %d", i, len(batch), size, limit)
			}
		}
		if len(back) != len(rows) {
			t.Fatalf("%d rows came out of %d", len(back), len(rows))
		}
		for i := range rows {
			if back[i] != rows[i] {
				t.Fatalf("row %d is %q, want %q", i, back[i], rows[i])
			}
		}
	})
}
