package daemon

import (
	"context"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/media"
	"example.com/app/worker/daemon/remote"
)

// remoteCodecs are the codecs the capture helper encodes, one at a time: the broker names a watch's. It cannot say
// whether this computer's hardware has HEVC, so an app that gets no picture in it asks for H.264.
func remoteCodecs() []string { return []string{"h264", "hevc"} }

// newRemote is this computer's remote desktop, or nil when the daemon was given no capture helper.
func (d *Daemon) newRemote() *remote.Remote {
	if d.cfg.RemoteHelper == "" {
		return nil
	}
	return remote.New(remote.Config{
		Helper: d.cfg.RemoteHelper, Sunshine: d.cfg.RemoteSunshine, StillEvery: 30 * time.Second,
		TLS: d.st.tlsConfig, OnStill: d.sendStill, Log: d.log,
	})
}

func (d *Daemon) remoteID() string { return "remote:" + d.st.MachineID }

// remoteSwitch starts or stops the capture helper as the broker says, in the order the events came; the broker hears
// ready with the first still. Reports go out apart, since this runs on the socket's reader.
func (d *Daemon) remoteSwitch(on bool) {
	if d.remote == nil {
		go d.reportRemote("unavailable", "helper")
		return
	}
	d.remoteReady.Store(false)
	if on {
		d.remote.On()
		return
	}
	d.remote.Off()
	go d.reportRemote("off", "")
}

// remoteWatch links the helper to the media process the broker named, or ends the link.
func (d *Daemon) remoteWatch(ctx context.Context, w *pb.ScreenWatch) {
	if d.remote == nil {
		d.reportRemote("unavailable", "helper")
		return
	}
	if !w.On {
		d.remote.Leave(w.Session)
		return
	}
	if err := d.remote.Watch(ctx, remote.Session{ID: w.Session, Addr: w.MediaAddr, Codec: w.Codec}); err != nil {
		d.log.Warn("remote: the watch did not start", "session", w.Session, "media", w.MediaAddr, "err", err)
		d.reportRemote("unavailable", "quic")
	}
}

func (d *Daemon) sendStill(s media.Still) {
	ctx := d.Life()
	_, _ = d.Call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{
		Desktop: d.remoteID(), Jpeg: s.JPEG, Width: int32(s.Width), Height: int32(s.Height), Cover: true,
	}}})
	if !d.remoteReady.Swap(true) {
		d.reportRemote("ready", "")
	}
}

func (d *Daemon) reportRemote(state, reason string) {
	_, _ = d.Call(d.Life(), &pb.Request{Params: &pb.Request_RemoteReport{RemoteReport: &pb.RemoteReport{
		State: state, Reason: reason, Codecs: remoteCodecs(),
	}}})
}

func isRemote(desktop string) bool { return strings.HasPrefix(desktop, "remote:") }

// remoteFacts says the computer has a remote desktop, off until the broker turns it on.
func remoteFacts(cfg Config) *pb.RemoteDesktop {
	if cfg.RemoteHelper == "" {
		return nil
	}
	return &pb.RemoteDesktop{State: "off", Codecs: remoteCodecs()}
}
