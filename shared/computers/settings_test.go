package computers

import (
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestOnlyKnownNamesAreKeptOfWhatADaemonSays(t *testing.T) {
	t.Parallel()
	long, chosen := strings.Repeat("é", 500), "code-server"
	got := CheckedSettings(&pb.MachineSettingsState{
		Chosen: &pb.MachineSettings{Editor: &chosen}, EditorAddress: true, Applied: &pb.MachineSettings{Editor: &long},
		Editors: []string{"vscode", "sh", "code-server", "vscode"}, Installs: []string{"sh", "vscode"}, Local: []string{"idle", "root"}, Errors: map[string]string{"editor": long, "other": "x"},
	})
	if !slices.Equal(got.Editors, []string{"code-server", "vscode"}) || !slices.Equal(got.Installs, []string{"vscode"}) || !slices.Equal(got.Local, []string{"idle"}) {
		t.Errorf("editors %v, installs %v, local %v", got.Editors, got.Installs, got.Local)
	}
	if got.Chosen != nil || got.EditorAddress {
		t.Error("a daemon filled what the broker says")
	}
	if len(got.Errors) != 1 || len([]rune(got.Errors["editor"])) != 200 || len([]rune(got.Applied.GetEditor())) != 200 {
		t.Errorf("errors %v", got.Errors)
	}
}

func TestARowHasSettingsOnlyWhereTheyCanBeSet(t *testing.T) {
	t.Parallel()
	said := Facts{SettingsSaid: &pb.MachineSettingsState{}}
	if SettingsView("computer", Facts{}, true) != nil || SettingsView("capability", said, true) != nil {
		t.Error("a daemon too old or a capability node shows settings")
	}
	if v := SettingsView("computer", said, true); v == nil || v.Chosen == nil || !v.EditorAddress || said.SettingsSaid.Chosen != nil {
		t.Errorf("view %v of %v", v, said.SettingsSaid)
	}
}
