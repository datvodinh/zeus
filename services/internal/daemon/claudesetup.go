package daemon

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"sync"
	"time"

	"github.com/creack/pty"

	pb "example.com/app/services/gen/protocolv1"
)

// The one-time Claude token setup: `claude setup-token` runs here in a terminal, its sign-in page goes to the Inbox,
// the code you paste there comes back to its prompt, and the long-lived token it prints goes to the broker, which
// gives it to every machine. A wrong code starts a fresh page in the same item, a few times; a page nobody used is
// replaced by a fresh one when it gets old, so the item waits in the Inbox until you come to it.

const setupTries = 3

var (
	setupLink  = regexp.MustCompile(`\x1b\]8;[^;\x07\x1b]*;(https://[^\x07\x1b]*oauth/authorize[^\x07\x1b]*)`)
	setupURL   = regexp.MustCompile(`https://\S*oauth/authorize\S*`)
	setupToken = regexp.MustCompile(`(sk-ant-oat01-[A-Za-z0-9_-]{20,})(\s|$)`)
	ansi       = regexp.MustCompile(`\x1b\[[0-9;?<>=]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[@-Z\\-_]`)
)

type claudeSetup struct {
	codes chan string
	stop  chan struct{}
	once  sync.Once
	// login is the app's sign-in this setup runs for (its reports carry the id), or empty for the first-machine setup.
	login string
}

func (c *claudeSetup) end() { c.once.Do(func() { close(c.stop) }) }

// onClaudeSetup starts the setup, passes it a pasted code, or stops it.
func (d *Daemon) onClaudeSetup(m *pb.ClaudeSetup) {
	d.loginMu.Lock()
	cur := d.setup
	switch {
	case m.Stop:
		d.loginMu.Unlock()
		if cur != nil {
			cur.end()
		}
		return
	case m.Code != "":
		d.loginMu.Unlock()
		if cur != nil {
			select {
			case cur.codes <- m.Code:
			default:
			}
		}
		return
	case cur != nil:
		d.loginMu.Unlock()
		return
	}
	bin := d.harnessBin("claude-code")
	if bin == "" {
		d.loginMu.Unlock()
		go d.report(d.lifeCtx(), &pb.LoginReport{Harness: "claude-code", Paste: true, Done: true})
		return
	}
	c := &claudeSetup{codes: make(chan string, 1), stop: make(chan struct{})}
	d.setup = c
	d.loginMu.Unlock()
	go func() {
		token := d.runClaudeSetup(bin, c)
		d.loginMu.Lock()
		if d.setup == c {
			d.setup = nil
		}
		d.loginMu.Unlock()
		d.report(d.lifeCtx(), &pb.LoginReport{Harness: "claude-code", Paste: true, Done: true, Ok: token != "", Token: token})
	}()
}

// runClaudeSetup returns the token, or "" when the setup could not finish here.
func (d *Daemon) runClaudeSetup(bin string, c *claudeSetup) string {
	life := d.lifeCtx()
	home, err := os.MkdirTemp("", "claude-setup-")
	if err != nil {
		return ""
	}
	defer func() { _ = os.RemoveAll(home) }()
	for tries := 0; tries < setupTries && life.Err() == nil; {
		token, asked, err := d.claudeSetupOnce(life, bin, home, c)
		if token != "" {
			return token
		}
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			d.log.Warn("claude setup", "err", err)
		}
		switch {
		case asked:
			tries++
		case !errors.Is(err, context.DeadlineExceeded):
			return ""
		}
	}
	return ""
}

// claudeSetupOnce runs `claude setup-token` once: asked says a code was pasted into it, so a fresh page can follow.
func (d *Daemon) claudeSetupOnce(life context.Context, bin, home string, c *claudeSetup) (token string, asked bool, err error) {
	ctx, cancel := context.WithTimeout(life, d.cfg.SetupPage)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "setup-token")
	cmd.Env = append(os.Environ(), "CLAUDE_CONFIG_DIR="+home, "BROWSER=true", "TERM=xterm-256color")
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 50, Cols: 1000})
	if err != nil {
		return "", false, err
	}
	defer func() { _ = f.Close() }()
	out := make(chan []byte, 64)
	go func() {
		defer close(out)
		buf := make([]byte, 4096)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				out <- append([]byte(nil), buf[:n]...)
			}
			if err != nil {
				return
			}
		}
	}()
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	var seen bytes.Buffer
	shown := false
	for {
		select {
		case b, ok := <-out:
			if !ok {
				out = nil
				continue
			}
			seen.Write(b)
			plain := ansi.ReplaceAllString(seen.String(), "")
			if t := tokenIn(plain, false); t != "" && asked {
				return t, asked, nil
			}
			if !shown {
				if u := pageURL(seen.String(), plain); u != "" {
					shown = true
					d.report(ctx, &pb.LoginReport{Harness: "claude-code", Paste: true, Url: u, ExpiresMs: time.Now().Add(d.cfg.SetupPage).UnixMilli(), LoginId: c.login})
				}
			}
		case code := <-c.codes:
			if !shown {
				continue
			}
			asked = true
			if _, err := f.Write([]byte(code + "\r")); err != nil {
				return "", asked, err
			}
		case err := <-exited:
			drain := time.After(500 * time.Millisecond)
		tail:
			for out != nil {
				select {
				case b, ok := <-out:
					if !ok {
						break tail
					}
					seen.Write(b)
				case <-drain:
					break tail
				}
			}
			if t := tokenIn(ansi.ReplaceAllString(seen.String(), ""), true); t != "" && asked {
				return t, asked, nil
			}
			if err == nil {
				err = errors.New("claude setup-token ended without a token")
			}
			return "", asked, err
		case <-c.stop:
			return "", false, nil
		case <-ctx.Done():
			return "", false, ctx.Err()
		}
	}
}

// tokenIn finds the printed token; until the output ends, only one followed by a space, so it is whole.
func tokenIn(plain string, ended bool) string {
	for _, m := range setupToken.FindAllStringSubmatch(plain, -1) {
		if m[2] != "" || ended {
			return m[1]
		}
	}
	return ""
}

func pageURL(raw, plain string) string {
	if m := setupLink.FindStringSubmatch(raw); m != nil {
		return m[1]
	}
	return setupURL.FindString(plain)
}
