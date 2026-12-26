package logins

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/modelkeys"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/adapters/acp"
)

// keyVars are the variables a model provider's key is read from in the daemon's own environment. A key is set on
// the computer by its owner; the broker never has one.
var keyVars = modelkeys.ByHarness

// HasKey says whether the daemon's environment holds a key the harness can run on.
func HasKey(harness string) bool { return modelkeys.Has(harness) }

// claudeDir is where Claude Code keeps this computer's own sign-in.
func claudeDir() string {
	if v := os.Getenv("CLAUDE_CONFIG_DIR"); v != "" {
		return v
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(h, ".claude")
}

// ClaudeOn is what Claude Code runs on here, in the order the CLI itself picks: a key in the daemon's environment
// (ANTHROPIC_API_KEY) before a token there (CLAUDE_CODE_OAUTH_TOKEN) before the sign-in in its config folder. state
// is unknown when none of them shows: the CLI may keep its sign-in in the system's keychain.
func ClaudeOn() (state, kind string) {
	if HasKey("claude-code") {
		return "yes", "api_key"
	}
	if os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "" {
		return "yes", "subscription"
	}
	if st, err := os.Stat(filepath.Join(claudeDir(), ".credentials.json")); err == nil && st.Size() > 0 {
		return "yes", "subscription"
	}
	return "unknown", ""
}

// KeyEnv is the provider keys in the daemon's environment that a harness can run on, by variable.
func KeyEnv(harness string) map[string]string {
	out := map[string]string{}
	for _, v := range keyVars[harness] {
		if k := os.Getenv(v); k != "" {
			out[v] = k
		}
	}
	return out
}

// found is whether one harness is signed in on this computer. It reads what the CLI itself keeps and the daemon's
// environment, and takes nothing out of either.
func (d *Service) found(ctx context.Context, h string) *pb.MachineSignIn {
	out := &pb.MachineSignIn{Harness: h, State: "no"}
	_, out.Starts = d.signer(h)
	yes := func(kind string) *pb.MachineSignIn {
		out.State, out.Kind = "yes", kind
		return out
	}
	file := func(home string) {
		if b, err := os.ReadFile(filepath.Join(home, "auth.json")); err == nil {
			li := readLoginFile(h, string(b))
			out.Account, out.Plan = li.Account, li.Plan
		}
	}
	switch h {
	case "claude-code":
		if state, kind := ClaudeOn(); state == "yes" {
			return yes(kind)
		}
		// Claude Code may keep its sign-in in the system's keychain, where only it looks.
		out.State = "unknown"
		return out
	case "codex":
		s := d.CodexSigner()
		if signedInHome(s.Home) {
			file(s.Home)
			return yes("subscription")
		}
		// No file: Codex may keep it in the keyring, so it is asked.
		if ok, err := s.SignedIn(ctx); err != nil {
			out.State = "unknown"
		} else if ok {
			return yes("subscription")
		}
	case "opencode":
		if s := d.OpenCodeSigner(); func() bool { ok, _ := s.SignedIn(ctx); return ok }() {
			file(s.Home)
			return yes("subscription")
		}
		// A coordinator's host keeps its own ChatGPT sign-in, in the coordinator's folder on this computer.
		if acp.OpenCodeSignedIn(filepath.Join(d.dir, "coordinator", "homes", "opencode")) {
			return yes("subscription")
		}
	case "grok-build":
		if s := d.GrokSigner(); func() bool { ok, _ := s.SignedIn(ctx); return ok }() {
			file(s.Home)
			return yes("subscription")
		}
	}
	if HasKey(h) {
		return yes("api_key")
	}
	return out
}

// Found is the sign-ins WatchFound last read, by harness name; nil before its first look.
func (d *Service) Found() *pb.MachineSignIns {
	d.foundMu.Lock()
	defer d.foundMu.Unlock()
	return d.foundNow
}

// FoundChanged fires when WatchFound read something new.
func (d *Service) FoundChanged() <-chan struct{} { return d.foundCh }

// WatchFound reads which of the harnesses this computer has then are signed in, now and every interval, until ctx
// ends. It runs apart from the connection: a slow CLI never holds a hello or a heartbeat.
func (d *Service) WatchFound(ctx context.Context, harnesses func() []string, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		now := &pb.MachineSignIns{}
		for _, h := range harnesses() {
			if _, ok := keyVars[h]; !ok {
				continue
			}
			look, cancel := context.WithTimeout(ctx, 20*time.Second)
			now.SignIns = append(now.SignIns, d.found(look, h))
			cancel()
		}
		sort.Slice(now.SignIns, func(i, j int) bool { return now.SignIns[i].Harness < now.SignIns[j].Harness })
		d.foundMu.Lock()
		if d.foundNow == nil || !proto.Equal(d.foundNow, now) {
			d.foundNow = now
			// The next heartbeat goes now, so the broker shows it at once.
			select {
			case d.foundCh <- struct{}{}:
			default:
			}
		}
		d.foundMu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-d.lookCh:
		case <-t.C:
		}
	}
}

func (d *Service) lookNow() {
	select {
	case d.lookCh <- struct{}{}:
	default:
	}
}
