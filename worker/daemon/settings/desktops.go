package settings

import (
	"context"
	"os/exec"
	"time"
)

// sidecar is the sandbox sidecar's own program, as it is installed.
const sidecar = "sandbox-sidecar"

// engineAnswers says that Docker or Podman runs here for this account. The sidecar does not say: it starts without
// one and fails at the first desktop.
func engineAnswers() bool {
	for _, engine := range []string{"docker", "podman"} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := exec.CommandContext(ctx, engine, "info").Run()
		cancel()
		if err == nil {
			return true
		}
	}
	return false
}

// Sidecar is the command that starts an agent's desktop here now, nil for none. Unless you turned them off, a
// computer that can have desktops has them.
func (s *Service) Sidecar() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sidecar()
}

func (s *Service) sidecar() []string {
	switch {
	case s.cfg.Local.SidecarSet:
		return s.cfg.Local.Sidecar
	case !s.desks || (s.chosen.Desktops != nil && !*s.chosen.Desktops):
		return nil
	}
	return []string{sidecar, "cua"}
}
