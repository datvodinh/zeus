package logins

import (
	"context"
	"os"
	"path/filepath"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func (d *Service) ChatGPTUnavailable() string {
	return filepath.Join(d.Home("opencode"), "chatgpt-unavailable")
}

func (d *Service) signer(harness string) (Signer, bool) {
	var s Signer
	switch harness {
	case "codex":
		s = d.CodexSigner()
	case "opencode":
		if _, err := os.Stat(d.ChatGPTUnavailable()); err == nil {
			return s, false
		}
		s = d.OpenCodeSigner()
	case "grok-build":
		s = d.GrokSigner()
	}
	return s, s.Bin != ""
}

func (d *Service) Start(ctx context.Context, harness string) {
	s, ok := d.signer(harness)
	if !ok {
		d.Report(ctx, &pb.LoginReport{Harness: harness, Done: true, Error: "it has no sign-in that can be started from here"})
		return
	}
	look, cancel := context.WithTimeout(ctx, 20*time.Second)
	in, _ := s.SignedIn(look)
	cancel()
	if in {
		d.lookNow()
		d.Report(ctx, &pb.LoginReport{Harness: harness, Done: true, Ok: true})
		return
	}
	for {
		f := d.For(s)
		select {
		case <-f.Ready():
		case <-ctx.Done():
			return
		}
		dv := f.Code()
		if f.live() {
			d.Report(ctx, &pb.LoginReport{Harness: harness, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
			return
		}
		select {
		case <-f.Done():
		case <-ctx.Done():
			return
		}
		if dv.Code == "" {
			return
		}
	}
}
