package settings

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// computer is a Service on a computer with these programs; off counts how often its editors were ended.
func computer(file string, l Local, off *int, programs ...string) *Service {
	return New(Config{
		Local: l, File: file, Log: slog.New(slog.DiscardHandler),
		Has:       func(p string) bool { return slices.Contains(programs, p) },
		EditorOff: func() { *off++ }, Report: func(context.Context, *pb.MachineSettingsState) {},
	})
}

func want(editor string, idle int32) *pb.MachineSettings {
	return &pb.MachineSettings{Editor: &editor, IdleMinutes: &idle}
}

func TestOnlyAnEditorFoundHereIsStarted(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("code-server does not run there")
	}
	for _, c := range []struct {
		name    string
		local   Local
		take    *pb.MachineSettings
		cmd     []string
		applied string
		failed  bool
	}{
		{"nothing chosen", Local{}, &pb.MachineSettings{}, nil, "off", false},
		{"one that is here", Local{}, want("code-server", 5), []string{"code-server"}, "code-server", false},
		{"VS Code by its name", Local{}, want("vscode", 5), []string{"code", "serve-web", "--accept-server-license-terms"}, "vscode", false},
		{"one that is not here", Local{}, want("openvscode-server", 5), nil, "off", true},
		{"a command in place of a name", Local{}, want("sh -c id", 5), nil, "off", true},
		{"a program here that is no editor", Local{}, want("sh", 5), nil, "off", true},
		{"a flag", Local{EditorSet: true, Editor: []string{"/opt/my-editor", "--x"}}, want("code-server", 5), []string{"/opt/my-editor", "--x"}, "my-editor", false},
		{"a flag whose program is gone", Local{EditorSet: true, Editor: []string{"/opt/gone"}}, want("code-server", 5), nil, "off", false},
		{"an empty flag", Local{EditorSet: true}, want("code-server", 5), nil, "off", false},
		{"locked", Local{Lock: true}, want("code-server", 5), nil, "off", false},
	} {
		s := computer(filepath.Join(t.TempDir(), "settings.json"), c.local, new(int), "code-server", "code", "sh", "/opt/my-editor")
		s.Take(t.Context(), c.take)
		st := s.State()
		if got := s.Editor(); !slices.Equal(got, c.cmd) || st.Applied.GetEditor() != c.applied || (st.Errors["editor"] != "") != c.failed {
			t.Errorf("%s: runs %q, says %v", c.name, got, st)
		}
	}
}

func TestTheIdleTimeIsTheFlagsThenYoursThenTenMinutes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		local   Local
		minutes int32
		want    time.Duration
		says    int32
		failed  bool
	}{
		{"nothing chosen", Local{Idle: DefaultIdle}, 0, 10 * time.Minute, 10, false},
		{"chosen", Local{Idle: DefaultIdle}, 60, time.Hour, 60, false},
		{"off the list", Local{Idle: DefaultIdle}, 1, 10 * time.Minute, 10, true},
		{"a flag", Local{Idle: 90 * time.Second, IdleSet: true}, 60, 90 * time.Second, 2, false},
		{"locked", Local{Idle: DefaultIdle, Lock: true}, 60, 10 * time.Minute, 10, false},
	} {
		s := computer(filepath.Join(t.TempDir(), "settings.json"), c.local, new(int))
		s.Take(t.Context(), want("", c.minutes))
		st := s.State()
		if s.Idle() != c.want || st.Applied.GetIdleMinutes() != c.says || (st.Errors["idle"] != "") != c.failed {
			t.Errorf("%s: %v, says %v", c.name, s.Idle(), st)
		}
	}
}

func TestSettingsThatCannotBeReadAreNone(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(file, []byte(`{"editor": 5`), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := computer(file, Local{}, new(int), "code-server"); s.Editor() != nil || s.Idle() != DefaultIdle {
		t.Fatalf("a broken file gives %v", s.State())
	}
}

// The broker hears of an editor that came or went since the last look, and nothing when all is the same.
func TestALookReportsOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("code-server does not run there")
	}
	has, told := false, []*pb.MachineSettingsState{}
	s := New(Config{
		File: filepath.Join(t.TempDir(), "settings.json"), Log: slog.New(slog.DiscardHandler), EditorOff: func() {},
		Has:    func(p string) bool { return has && p == "code-server" },
		Report: func(_ context.Context, st *pb.MachineSettingsState) { told = append(told, st) },
	})
	for _, now := range []bool{false, false, true, true, false} {
		has = now
		s.look()
		s.report(t.Context(), false)
	}
	if len(told) != 3 || len(told[1].Editors) != 1 || len(told[2].Editors) != 0 {
		t.Fatalf("told %v", told)
	}
}
