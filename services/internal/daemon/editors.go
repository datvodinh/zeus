package daemon

import (
	"context"
	"net"
	"net/http"
	"net/url"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/reach"
	"example.com/app/services/internal/daemon/editor"
)

// newEditors is the editors this computer runs for its owner (off unless the daemon was given an editor's command).
func (d *Daemon) newEditors() *editor.Service {
	return editor.New(editor.Config{
		Cmd: d.cfg.EditorCmd, WorkDir: d.cfg.WorkDir, Dial: d.editorDial, Log: d.log,
		Report: func(ctx context.Context, r *pb.EditorReport) {
			_, _ = d.call(ctx, &pb.Request{Params: &pb.Request_EditorReport{EditorReport: r}})
		},
	})
}

// editorDial opens one more connection to the broker for an editor, with this computer's certificate like the
// daemon socket, and hands it back as a plain stream of bytes.
func (d *Daemon) editorDial(ctx context.Context, conn string) (net.Conn, error) {
	tc, err := d.st.tlsConfig()
	if err != nil {
		return nil, err
	}
	ws, _, err := websocket.Dial(ctx, reach.SocketURL(d.st.DaemonURL)+"/v1/editor/conn?conn="+url.QueryEscape(conn), &websocket.DialOptions{HTTPClient: &http.Client{Transport: reach.Transport(d.st.DaemonURL, tc)}}) //nolint:bodyclose // the websocket owns the response body
	if err != nil {
		return nil, err
	}
	ws.SetReadLimit(-1)
	// The connection lives as long as the editor uses it, not as long as the dial took.
	return websocket.NetConn(context.WithoutCancel(ctx), ws, websocket.MessageBinary), nil
}
