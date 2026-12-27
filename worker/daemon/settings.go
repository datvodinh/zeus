package daemon

import (
	"cmp"
	"context"
	"path/filepath"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/editor/vscode"
	"example.com/app/worker/daemon/settings"
)

// newSettings is what you set for this computer on its page. The daemon's parts read it when they use it.
func (d *Daemon) newSettings() *settings.Service {
	local := d.cfg.Local
	local.Sidecar, local.Checkouts = d.cfg.SidecarCmd, d.cfg.Repos
	local.SidecarSet = local.SidecarSet || len(d.cfg.SidecarCmd) > 0
	var code *vscode.CLI
	if from := d.cfg.EditorDownloads; from != "off" {
		code = &vscode.CLI{Dir: filepath.Join(d.st.Dir, "bin"), From: cmp.Or(from, vscode.Downloads)}
	}
	return settings.New(settings.Config{
		Local: local, VSCode: code, File: filepath.Join(d.st.Dir, "settings.json"), Log: d.log,
		EditorOff: func() { d.editors.StopAll() },
		Report: func(ctx context.Context, s *pb.MachineSettingsState) {
			_, _ = d.Call(ctx, &pb.Request{Params: &pb.Request_SettingsReport{SettingsReport: s}})
		},
	})
}

// Facts describes this machine to the broker, with what is left to finish on it.
func (d *Daemon) Facts() *pb.Machine {
	cfg := d.cfg
	cfg.SidecarCmd, cfg.Repos = d.settings.Sidecar(), d.settings.Checkouts()
	m := Facts(cfg)
	m.Setup, m.Settings, m.Editor = d.setup.now(), d.settings.State(), d.editors.Available()
	return m
}
