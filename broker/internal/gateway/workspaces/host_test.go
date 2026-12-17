package workspaces

import (
	"errors"
	"net/http"
	"path/filepath"
	"testing"
)

func TestReadOrCreateFailsWhereItCannotWrite(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "no-such-folder", "token")
	if got, err := readOrCreate(path, "fresh"); err == nil {
		t.Fatalf("token = %q with nowhere to keep it, want an error", got)
	}
}

func TestServeTreatsAClosedServerAsACleanEnd(t *testing.T) {
	t.Parallel()
	broken := errors.New("address already in use")
	if err := serve(nil, func() error { return nil }); err != nil {
		t.Fatalf("nil became %v", err)
	}
	if err := serve(nil, func() error { return http.ErrServerClosed }); err != nil {
		t.Fatalf("a closed server became %v", err)
	}
	if err := serve(nil, func() error { return broken }); !errors.Is(err, broken) {
		t.Fatalf("err = %v, want the listener's own", err)
	}
}
