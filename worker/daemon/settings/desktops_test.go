package settings

import (
	"context"
	"log/slog"
	"path/filepath"
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestDesktopsAreOnWhereTheyCanRunUnlessYouSaidNo(t *testing.T) {
	t.Parallel()
	yes, no, found := new(true), new(false), []string{"sandbox-sidecar", "cua"}
	for _, c := range []struct {
		name                    string
		local                   Local
		chosen                  *bool
		sidecar, engine, failed bool
		want                    []string
	}{
		{"nothing chosen", Local{}, nil, true, true, false, found},
		{"chosen", Local{}, yes, true, true, false, found},
		{"turned off", Local{}, no, true, true, false, nil},
		{"no sidecar", Local{}, nil, false, true, false, nil},
		{"no Docker or Podman", Local{}, nil, true, false, false, nil},
		{"chosen, and Docker is gone", Local{}, yes, true, false, true, nil},
		{"a flag, whatever is chosen", Local{SidecarSet: true, Sidecar: []string{"mine"}}, no, false, false, false, []string{"mine"}},
		{"an empty flag", Local{SidecarSet: true}, yes, true, true, false, nil},
		{"locked", Local{Lock: true}, no, true, true, false, found},
	} {
		s := New(Config{
			Local: c.local, File: filepath.Join(t.TempDir(), "settings.json"), Log: slog.New(slog.DiscardHandler),
			Has: func(p string) bool { return c.sidecar && p == sidecar }, Engine: func() bool { return c.engine },
			EditorOff: func() {}, Report: func(context.Context, *pb.MachineSettingsState) {},
		})
		s.Take(t.Context(), &pb.MachineSettings{Desktops: c.chosen})
		st := s.State()
		if got := s.Sidecar(); !slices.Equal(got, c.want) || st.Applied.GetDesktops() != (c.want != nil) || (st.Errors["desktops"] != "") != c.failed {
			t.Errorf("%s: %q, says %v", c.name, got, st)
		}
	}
}
