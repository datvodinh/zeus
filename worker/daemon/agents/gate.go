package agents

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"example.com/app/worker/daemon/pushgate"
)

// gate is where the keepers bring what git sends to the push gate: only a daemon has this computer's certificate. Every
// daemon has it at the same path.
type gate struct{ srv *http.Server }

func gatePath(dir string) string {
	path := filepath.Join(dir, "push.sock")
	if len(path) > 100 {
		// There is no room for more in the address of a socket.
		sum := sha256.Sum256([]byte(dir))
		path = filepath.Join(os.TempDir(), fmt.Sprintf("ap-%x.sock", sum[:8]))
	}
	return path
}

func (s *Service) open() *gate {
	path := gatePath(s.cfg.Dir)
	_ = os.Remove(path)
	l, err := net.Listen("unix", path)
	if err == nil {
		err = os.Chmod(path, 0o600)
	}
	if err != nil {
		s.log.Error("agents cannot push", "err", err)
		return nil
	}
	g := &gate{&http.Server{Handler: &pushgate.Forwarder{Broker: s.link.HTTPClient}, ReadHeaderTimeout: 30 * time.Second}}
	go func() { _ = g.srv.Serve(l) }()
	return g
}

// close lets a push end that is on its way. Git says of one that is cut only that it failed.
func (g *gate) close() {
	if g == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if g.srv.Shutdown(ctx) != nil {
		_ = g.srv.Close()
	}
}
