package computers

import (
	"slices"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

// EditorOff is the editor setting of a computer that offers none.
const EditorOff = "off"

// Editors are the editors a computer's page may name. Each one's command is written in the daemon.
var Editors = []string{"code-server", "openvscode-server", "vscode"}

// IdleMinutes are the times Close Idle Sessions offers.
var IdleMinutes = []int32{5, 10, 30, 60}

// SettingNames are the settings a daemon may say a flag holds, or failed.
var SettingNames = []string{"editor", "desktops", "idle", "checkouts"}

// CheckedSettings keeps what a daemon said of its settings: names the broker knows and errors cut to a line. chosen
// and editor_address are the broker's own to fill. Nil for a daemon too old to say.
func CheckedSettings(s *pb.MachineSettingsState) *pb.MachineSettingsState {
	if s == nil {
		return nil
	}
	known := func(in, all []string) []string {
		var out []string
		for _, n := range all {
			if slices.Contains(in, n) {
				out = append(out, n)
			}
		}
		return out
	}
	out := &pb.MachineSettingsState{
		Editors: known(s.Editors, Editors), DesktopsFound: s.DesktopsFound, Local: known(s.Local, SettingNames), Locked: s.Locked,
		Applied: &pb.MachineSettings{},
	}
	if a := s.Applied; a != nil {
		if a.Editor != nil {
			e := cutLine(*a.Editor)
			out.Applied.Editor = &e
		}
		out.Applied.Desktops, out.Applied.IdleMinutes = a.Desktops, a.IdleMinutes
	}
	for _, n := range SettingNames {
		if e := s.Errors[n]; e != "" {
			if out.Errors == nil {
				out.Errors = map[string]string{}
			}
			out.Errors[n] = cutLine(e)
		}
	}
	return out
}

// SettingsView is a computer's settings as its row shows them, nil for a daemon too old and for a capability node.
func SettingsView(role string, f Facts, editorAddress bool) *pb.MachineSettingsState {
	if f.SettingsSaid == nil || role == "capability" {
		return nil
	}
	v := proto.CloneOf(f.SettingsSaid)
	v.EditorAddress = editorAddress
	if v.Chosen = proto.CloneOf(f.Settings); v.Chosen == nil {
		v.Chosen = &pb.MachineSettings{}
	}
	return v
}

func cutLine(s string) string {
	if r := []rune(s); len(r) > 200 {
		return string(r[:200])
	}
	return s
}
