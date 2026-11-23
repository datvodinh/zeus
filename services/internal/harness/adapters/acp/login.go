package acp

import (
	"bytes"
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

	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/adapters/acp/quirks"
	"example.com/app/services/internal/harness/procgroup"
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
)

// OpenCodeLogin signs OpenCode's data under home in to ChatGPT with its headless device sign-in. onCode gets the
// code; it returns when the sign-in finished, the code expired or ctx ended. ErrNoDevice means no code came.
func OpenCodeLogin(ctx context.Context, bin, home string, onCode func(harness.Device)) error {
	if bin == "" {
		bin = quirks.OpenCode.Binary
	}
	cmd := exec.Command(bin, "auth", "login", "-p", "openai", "-m", "ChatGPT Pro/Plus (headless)")
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if _, isKey := quirks.OpenCode.KeyVars[k]; !isKey {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	for k, v := range quirks.DataDirs(home) {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.Env = append(cmd.Env, `OPENCODE_CONFIG_CONTENT={"autoupdate":false,"share":"disabled"}`)
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	procgroup.Own(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%w: %v", harness.ErrNoDevice, err)
	}
	exited := make(chan error, 1)
	go func() {
		exited <- cmd.Wait()
		_ = pw.Close()
	}()
	var mu sync.Mutex
	var out bytes.Buffer
	got := make(chan harness.Device, 1)
	go func() {
		buf := make([]byte, 4096)
		sent := false
		for {
			n, err := pr.Read(buf)
			mu.Lock()
			out.Write(buf[:n])
			text := ansi.ReplaceAllString(out.String(), "")
			mu.Unlock()
			if !sent {
				u, c := goTo.FindStringSubmatch(text), codeLine.FindStringSubmatch(text)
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
	case d := <-got:
		onCode(d)
	case err := <-exited:
		return fmt.Errorf("%w: %v %s", harness.ErrNoDevice, err, tail())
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
		if err != nil || !OpenCodeSignedIn(home) {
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
