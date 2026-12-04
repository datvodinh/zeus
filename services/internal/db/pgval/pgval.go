// Package pgval converts between pgx column values and plain Go values.
package pgval

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Ms is the time in Unix milliseconds, 0 for NULL.
func Ms(t pgtype.Timestamptz) int64 {
	if !t.Valid {
		return 0
	}
	return t.Time.UnixMilli()
}

// Text is the string, "" for NULL.
func Text(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// PText is the column value for s, NULL for "".
func PText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// Tsz is the column value for t.
func Tsz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
