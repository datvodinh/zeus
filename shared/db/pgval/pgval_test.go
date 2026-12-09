package pgval

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestNullReadsAsZeroAndEmpty(t *testing.T) {
	t.Parallel()
	if Ms(pgtype.Timestamptz{}) != 0 {
		t.Fatal("a NULL time is not 0")
	}
	if Ms(pgtype.Timestamptz{Time: time.UnixMilli(5), Valid: false}) != 0 {
		t.Fatal("a NULL time with a value behind it was read")
	}
	if Text(pgtype.Text{}) != "" || Text(pgtype.Text{String: "left over", Valid: false}) != "" {
		t.Fatal("a NULL text is not empty")
	}
}

func TestValuesRoundTrip(t *testing.T) {
	t.Parallel()
	at := time.UnixMilli(1_800_000_000_123)
	if got := Tsz(at); !got.Valid || !got.Time.Equal(at) || Ms(got) != 1_800_000_000_123 {
		t.Fatalf("Tsz = %+v", got)
	}
	if got := PText("x"); !got.Valid || Text(got) != "x" {
		t.Fatalf("PText(x) = %+v", got)
	}
	if got := PText(""); got.Valid {
		t.Fatal("the empty string is stored as a value, not NULL")
	}
	if Ms(Tsz(time.UnixMilli(-1))) != -1 {
		t.Fatal("a time before 1970 lost its sign")
	}
}
