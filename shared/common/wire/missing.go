package wire

import (
	"database/sql"
	"errors"
)

// Missing says why a row could not be used: not_found in these words when there is no such row or it is not the one
// asked for (err is nil), and err itself when the lookup failed. A database that does not answer is not a thing that
// is gone.
func Missing(err error, format string, args ...any) error {
	if err == nil || errors.Is(err, sql.ErrNoRows) {
		return Errf("not_found", format, args...)
	}
	return err
}
