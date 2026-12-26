package acp

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters/acp/quirks"
	"example.com/app/worker/daemon/harness/procgroup"
)

// DeviceTTL is how long a ChatGPT device code lasts.
const DeviceTTL = 15 * time.Minute

// OpenCodeSignedIn reports whether OpenCode's data under home holds a ChatGPT sign-in.
func OpenCodeSignedIn(home string) bool {
	b, err := os.ReadFile(filepath.Join(quirks.DataDirs(home)["XDG_DATA_HOME"], "opencode", "auth.json"))
	if err != nil {
		return false
	}
	var auth map[string]struct {
		Type string `json:"type"`
	}
	return json.Unmarshal(b, &auth) == nil && auth["openai"].Type == "oauth"
}

var (
	ansi     = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
	goTo     = regexp.MustCompile(`Go to:\s*(https://\S+)`)
	codeLine = regexp.MustCompile(`Enter code:\s*([A-Z0-9-]{4,})`)
	grokURL  = regexp.MustCompile(`open this URL in your browser:\s*(https://\S+)`)
	grokCode = regexp.MustCompile(`Confirm this code in your browser:\s*([A-Z0-9-]{4,})`)
)

// OpenCodeLogin signs OpenCode's data under home in to ChatGPT with its headless device sign-in. onCode gets the
// code; it returns when the sign-in finished, the code expired or ctx ended. ErrNoDevice means no code came.
func OpenCodeLogin(ctx context.Context, bin, home string, onCode func(harness.Device)) error {
	if bin == "" {
		bin = quirks.OpenCode.Binary
	}
	cmd := exec.Command(bin, "auth", "login", "-p", "openai", "-m", "ChatGPT Pro/Plus (headless)")
	cmd.Env = withoutKeys()
	for k, v := range quirks.DataDirs(home) {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.Env = append(cmd.Env, `OPENCODE_CONFIG_CONTENT={"autoupdate":false,"share":"disabled"}`)
	return deviceLogin(ctx, cmd, goTo, codeLine, func() bool { return OpenCodeSignedIn(home) }, onCode)
}

// GrokSignedIn reports whether the Grok home holds a Grok sign-in.
func GrokSignedIn(home string) bool {
	b, err := os.ReadFile(filepath.Join(home, "auth.json"))
	if err != nil {
		return false
	}
	var auth map[string]struct {
		Key     string `json:"key"`
		Refresh string `json:"refresh_token"`
	}
	if json.Unmarshal(b, &auth) != nil {
		return false
	}
	for _, a := range auth {
		if a.Key != "" && a.Refresh != "" {
			return true
		}
	}
	return false
}

// GrokLogin signs the Grok home in with Grok's device-code sign-in (a SuperGrok or X Premium plan).
func GrokLogin(ctx context.Context, bin, home string, onCode func(harness.Device)) error {
	if bin == "" {
		bin = quirks.Grok.Binary
	}
	cmd := exec.Command(bin, "login", "--device-auth")
	cmd.Env = append(withoutKeys(), "GROK_HOME="+home)
	return deviceLogin(ctx, cmd, grokURL, grokCode, func() bool { return GrokSignedIn(home) }, onCode)
}

func withoutKeys() []string {
	var env []string
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !quirks.IsKeyVar(k) {
			env = append(env, kv)
		}
	}
	return env
}

// deviceLogin runs a CLI's device sign-in, reads the address and code it prints and waits for it to finish.
func deviceLogin(ctx context.Context, cmd *exec.Cmd, urlRe, codeRe *regexp.Regexp, signedIn func() bool, onCode func(harness.Device)) error {
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	procgroup.Own(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%w: %w", harness.ErrNoDevice, err)
	}
	exited := make(chan error, 1)
	go func() {
		exited <- cmd.Wait()
		_ = pw.Close()
	}()
	var mu sync.Mutex
	var out bytes.Buffer
	got := make(chan harness.Device, 1) // closed once all that it says was read
	go func() {
		defer close(got)
		buf := make([]byte, 4096)
		sent := false
		for {
			n, err := pr.Read(buf)
			mu.Lock()
			out.Write(buf[:n])
			text := ansi.ReplaceAllString(out.String(), "")
			mu.Unlock()
			if !sent {
				u, c := urlRe.FindStringSubmatch(text), codeRe.FindStringSubmatch(text)
				if u != nil && c != nil {
					sent = true
					got <- harness.Device{URL: u[1], Code: c[1], Expires: time.Now().Add(DeviceTTL)}
				}
			}
			if err != nil {
				return
			}
		}
	}()
	tail := func() string {
		mu.Lock()
		defer mu.Unlock()
		return lastLines(strings.TrimSpace(ansi.ReplaceAllString(out.String(), "")), 3)
	}
	select {
	case d, ok := <-got:
		if !ok {
			return fmt.Errorf("%w: %w %s", harness.ErrNoDevice, cmp.Or(<-exited, errors.New("it ended")), tail())
		}
		onCode(d)
	case <-ctx.Done():
		_ = procgroup.Kill(cmd)
		return errors.New("the sign-in was stopped")
	case <-time.After(time.Minute):
		_ = procgroup.Kill(cmd)
		return fmt.Errorf("%w: no code came", harness.ErrNoDevice)
	}
	wctx, cancel := context.WithTimeout(ctx, DeviceTTL)
	defer cancel()
	select {
	case err := <-exited:
		if err != nil || !signedIn() {
			return fmt.Errorf("the sign-in did not finish: %s", tail())
		}
		return nil
	case <-wctx.Done():
		_ = procgroup.Kill(cmd)
		if ctx.Err() != nil {
			return errors.New("the sign-in was stopped")
		}
		return errors.New("the sign-in code expired")
	}
}
