package workspaces

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/db/gen/store"
)

// uses counts what is in each workspace now (a request, an app socket, a computer's connection) and when the last
// of them left. A workspace is idle only with nothing in it.
type uses struct {
	n    map[string]int
	last map[string]time.Time
}

func newUses() uses { return uses{n: map[string]int{}, last: map[string]time.Time{}} }

func (u *uses) take(id string) { u.n[id]++ }

func (u *uses) give(id string, now time.Time) {
	if u.n[id]--; u.n[id] <= 0 {
		delete(u.n, id)
		u.last[id] = now
	}
}

// touch is a reach that does not stay, as a sign-in's audit or a TLS handshake: the idle time starts again.
func (u *uses) touch(id string, now time.Time) {
	if u.n[id] == 0 {
		u.last[id] = now
	}
}

// idle are the workspaces with nothing in them since at least after before now.
func (u *uses) idle(now time.Time, after time.Duration) []string {
	var out []string
	for id, at := range u.last {
		if u.n[id] == 0 && now.Sub(at) >= after {
			out = append(out, id)
		}
	}
	return out
}

func (u *uses) forget(id string) {
	delete(u.n, id)
	delete(u.last, id)
}

// use is a workspace's Server, opened if it is closed, held open until done is called.
func (h *Host) use(ctx context.Context, workspace string) (s *server.Server, done func(), err error) {
	return h.reach(ctx, workspace, true)
}

// serving passes a request to a workspace's handler and keeps the workspace open until it ends: a socket's
// request lasts as long as the socket.
func (h *Host) serving(w http.ResponseWriter, r *http.Request, id string, handler func(*server.Server) http.Handler) bool {
	s, done, err := h.use(r.Context(), id)
	if err != nil {
		return false
	}
	defer done()
	handler(s).ServeHTTP(w, r)
	return true
}

// pinOf is the fingerprint of a workspace's CA as its data folder has it, "" when it has none yet.
func (h *Host) pinOf(ws store.Workspace) string {
	b, err := os.ReadFile(filepath.Join(h.cfg.DataDir, ws.Dir, "ca.pem"))
	if err != nil {
		return ""
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return ""
	}
	cert, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		return ""
	}
	return pairing.Fingerprint(cert.Raw)
}

// closeIdle closes every workspace beside the first that nothing was in for idleAfter. Its pin stays, so its
// computers open it again when they come back.
func (h *Host) closeIdle(ctx context.Context) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range h.uses.idle(time.Now(), h.cfg.WorkspaceIdle) {
		s := h.servers[id]
		h.uses.forget(id)
		if id == h.home || s == nil {
			continue
		}
		if stop := h.stops[id]; stop != nil {
			stop()
		}
		delete(h.servers, id)
		delete(h.stops, id)
		s.Shut("the workspace closed: nobody used it")
		h.unhold(ctx, id)
		h.logger.Info("workspace closed: nobody used it", "workspace", id, "idle", h.cfg.WorkspaceIdle)
	}
}
