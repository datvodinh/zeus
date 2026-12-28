package fleet

import (
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
)

// refused is whether err is a wire refusal with this code.
func refused(err error, code string) bool {
	var we *wire.Error
	return errors.As(err, &we) && we.Code == code
}

func TestCheckedName(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want string }{
		{"  Studio Mac ", "Studio Mac"},
		{"build-01", "build-01"},
		{strings.Repeat("é", 64), strings.Repeat("é", 64)},
		{" " + strings.Repeat("x", 64) + " ", strings.Repeat("x", 64)},
	} {
		if got, err := checkedName(c.in); err != nil || got != c.want {
			t.Errorf("checkedName(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, in := range []string{"", "   ", strings.Repeat("x", 65), "two\nlines", "tab\there", "c\rr"} {
		if _, err := checkedName(in); !refused(err, "bad_request") {
			t.Errorf("checkedName(%q): %v, want bad_request", in, err)
		}
	}
}
