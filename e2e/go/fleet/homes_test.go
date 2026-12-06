package fleet

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The project side on a computer reads your computers and the workspace's settings from its own records, so the
// broker mirrors them there (ADR 0007): when that computer's project side starts, and whenever one changes.
func TestAHostMirrorsYourComputersAndSettings(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "host", Role: "code"})
	id := machineNamed(t, app, "host")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Billing", Env: "dev", CoordinatorMachine: id}}).GetProject().GetProject()
	records(t, app, pr.Id)
	schema := b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_schema LIKE 'records\_%' AND table_name = 'machines'`)
	if len(schema) != 1 {
		t.Fatalf("one computer keeps records: %v", schema)
	}
	in := func(query string) []string { return b.Strings(strings.ReplaceAll(query, "records.", schema[0]+".")) }
	stack.Eventually(t, 20*time.Second, "the host's own row in its records", func() bool {
		return slices.Equal(in(`SELECT name || ':' || status FROM records.machines ORDER BY name`), []string{"host:approved"})
	})

	// A computer you pair later shows up there too, and so does a change to it.
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code"})
	worker := machineNamed(t, app, "worker")
	stack.Eventually(t, 20*time.Second, "the new computer in the host's records", func() bool {
		return slices.Equal(in(`SELECT name || ':' || status FROM records.machines ORDER BY name`), []string{"host:approved", "worker:approved"})
	})
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: worker, Decision: "revoke"}})
	stack.Eventually(t, 20*time.Second, "the revoked computer in the host's records", func() bool {
		rows := in(`SELECT name || ':' || status FROM records.machines ORDER BY name`)
		return len(rows) == 2 && rows[0] == "host:approved" && rows[1] != "worker:approved"
	})

	// The workspace's settings follow, as the same JSON the broker holds.
	st := app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	st.TimeZone = "Asia/Ho_Chi_Minh"
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
	stack.Eventually(t, 20*time.Second, "the settings in the host's records", func() bool {
		theirs := in(`SELECT value::text FROM records.settings WHERE key = 'workspace'`)
		ours := b.Strings(`SELECT value::text FROM public.settings WHERE key = 'workspace'`)
		return len(theirs) == 1 && slices.Equal(theirs, ours) && strings.Contains(theirs[0], "Asia/Ho_Chi_Minh")
	})
}
