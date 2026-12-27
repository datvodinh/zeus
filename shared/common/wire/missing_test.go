package wire

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestMissingIsNotFoundOnlyWhenNothingFailed(t *testing.T) {
	away := errors.New("connection refused")
	refused := &Error{Code: "unavailable", Message: "Mini is offline", Reason: "away"}
	for name, c := range map[string]struct {
		err  error
		want string
	}{
		"no row":            {pgx.ErrNoRows, "not_found: no such thread t_1"},
		"a wrapped no row":  {fmt.Errorf("read: %w", pgx.ErrNoRows), "not_found: no such thread t_1"},
		"somebody else's":   {nil, "not_found: no such thread t_1"},
		"the database away": {away, "connection refused"},
		"a refusal":         {refused, "unavailable: Mini is offline"},
	} {
		if got := Missing(c.err, "no such thread %s", "t_1").Error(); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
