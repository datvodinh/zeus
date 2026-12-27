package settings

import (
	"context"
	"time"
)

// vscodeName is the one editor the daemon can install.
const vscodeName = "vscode"

// installAgain is how long after an install that failed the same choice may start another: every connection to the
// broker brings the choice again.
const installAgain = 30 * time.Minute

// installs are the editors that choosing would install here. s.mu is held.
func (s *Service) installs() []string {
	if s.cfg.VSCode == nil || !s.cfg.VSCode.Runs() || s.cfg.Local.EditorSet || s.cfg.Local.Lock || s.found[vscodeName] != nil {
		return nil
	}
	return []string{vscodeName}
}

// install fetches VS Code when it is chosen and not here. It returns at once; the broker hears how it ended.
func (s *Service) install(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.chosen.GetEditor() != vscodeName || s.installs() == nil || s.installing || time.Since(s.tried) < installAgain {
		return
	}
	s.installing, s.tried, s.failed = true, time.Now(), ""
	// It outlives the connection the choice came on.
	ctx = context.WithoutCancel(ctx)
	go func() {
		s.cfg.Log.Info("installing VS Code", "to", s.cfg.VSCode.Path())
		err := s.cfg.VSCode.Install(ctx)
		if err != nil {
			s.cfg.Log.Warn("VS Code was not installed", "err", err)
		}
		s.look()
		s.mu.Lock()
		s.installing = false
		if err != nil {
			s.failed = err.Error()
		}
		s.mu.Unlock()
		s.report(ctx, false)
	}()
}
