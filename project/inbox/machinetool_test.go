package inbox

import (
	"encoding/json"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestFleetRowsShowOnlyWhatTheProjectMayUse(t *testing.T) {
	t.Parallel()
	ms := []*pb.Machine{
		{Id: "m_mac", Name: "mac", Role: "code", Os: "macos", Online: true, Apps: []string{"xcode"}},
		{
			Id: "m_box", Name: "box", Os: "linux", Description: "the build box", Labels: []string{"rack=3"}, Apps: []string{"docker"},
			Hardware: &pb.MachineHardware{Cpu: "M4", Cores: 12, MemoryBytes: 36 << 30, DiskBytes: 3 << 29, Gpu: "none"},
		},
		{Id: "m_new", Name: "waiting", Os: "linux"},
	}
	for _, c := range []struct {
		access string
		open   bool
	}{{"always", true}, {"once", true}, {"ask", false}} {
		b, _ := json.Marshal(fleetRows(map[string]string{"m_mac": "always", "m_box": c.access}, ms))
		var got struct{ Machines []map[string]any }
		if err := json.Unmarshal(b, &got); err != nil || len(got.Machines) != 2 {
			t.Fatalf("%s: got %s (%v), want the two approved machines", c.access, b, err)
		}
		mac, box := got.Machines[0], got.Machines[1]
		if mac["name"] != "mac" || mac["online"] != true || mac["os"] != "macos" || mac["access"] != "always" {
			t.Errorf("mac: %v", mac)
		}
		for _, k := range []string{"description", "labels", "hardware"} {
			if _, ok := mac[k]; ok {
				t.Errorf("mac has %s though nothing was reported", k)
			}
		}
		if box["name"] != "box" || box["os"] != "linux" || box["online"] != false || box["access"] != c.access {
			t.Errorf("%s: box: %v", c.access, box)
		}
		for _, k := range []string{"description", "labels", "hardware", "apps", "activity", "role"} {
			if _, ok := box[k]; ok != c.open {
				t.Errorf("%s: box shows %s = %v, want %v", c.access, k, ok, c.open)
			}
		}
		if hw, _ := box["hardware"].(map[string]any); c.open && (hw["memory_gb"] != 36.0 || hw["disk_gb"] != 1.0 || hw["cores"] != 12.0 || hw["cpu"] != "M4") {
			t.Errorf("hardware: %v", hw)
		}
	}
}
