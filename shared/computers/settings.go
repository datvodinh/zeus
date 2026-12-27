package computers

import (
	"maps"
	"slices"
	"strings"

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

// MaxCheckouts is how many checkouts a computer's page may name.
const MaxCheckouts = 50

// checkoutError begins the name of one checkout's error; its path follows.
const checkoutError = "checkouts:"

// CheckedCheckouts keeps the checkouts a daemon said it uses, names and paths cut to a line; nil when it said nothing.
func CheckedCheckouts(in *pb.MachineCheckouts) *pb.MachineCheckouts {
	if in == nil {
		return nil
	}
	out := &pb.MachineCheckouts{}
	for _, c := range in.Checkouts[:min(len(in.Checkouts), MaxCheckouts)] {
		if c.GetRepo() != "" {
			out.Checkouts = append(out.Checkouts, &pb.MachineCheckout{Repo: cutLine(c.Repo), Path: cutPath(c.Path)})
		}
	}
	return out
}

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
		Editors: known(s.Editors, Editors), Installs: known(s.Installs, Editors), DesktopsFound: s.DesktopsFound, Local: known(s.Local, SettingNames), Locked: s.Locked,
		Applied: &pb.MachineSettings{},
	}
	if a := s.Applied; a != nil {
		if a.Editor != nil {
			e := cutLine(*a.Editor)
			out.Applied.Editor = &e
		}
		out.Applied.Desktops, out.Applied.IdleMinutes = a.Desktops, a.IdleMinutes
		out.Applied.Checkouts = CheckedCheckouts(a.Checkouts)
	}
	for _, n := range slices.Sorted(maps.Keys(s.Errors)) {
		p, checkout := strings.CutPrefix(n, checkoutError)
		if e := s.Errors[n]; e != "" && (checkout || slices.Contains(SettingNames, n)) && len(out.Errors) < MaxCheckouts+len(SettingNames) {
			if out.Errors == nil {
				out.Errors = map[string]string{}
			}
			if checkout {
				n = checkoutError + cutPath(p)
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

func cutLine(s string) string { return cut(s, 200) }

// cutPath is for a path, which may be long: 1024 characters.
func cutPath(s string) string { return cut(s, MaxPath) }

// MaxPath is the longest path of a checkout.
const MaxPath = 1024

func cut(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return string(r[:most])
	}
	return s
}
