package daemon

import (
	"context"
	"path/filepath"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/settings"
)

// newSettings is what you set for this computer on its page. The daemon's parts read it when they use it.
func (d *Daemon) newSettings() *settings.Service {
	return settings.New(settings.Config{
		Local: d.cfg.Local, File: filepath.Join(d.st.Dir, "settings.json"), Log: d.log,
		EditorOff: func() { d.editors.StopAll() },
		Report: func(ctx context.Context, s *pb.MachineSettingsState) {
			_, _ = d.Call(ctx, &pb.Request{Params: &pb.Request_SettingsReport{SettingsReport: s}})
		},
	})
}
