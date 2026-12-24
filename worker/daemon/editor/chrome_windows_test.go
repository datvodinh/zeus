package editor

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"example.com/app/worker/daemon/harness/procgroup"
)

// shows opens the page in Chrome and waits until its text has what is wanted.
func shows(t *testing.T, chrome, at, want string) {
	t.Helper()
	profile, err := os.MkdirTemp("", "chrome-") //nolint:usetesting // Chrome may hold a file a moment longer, which fails t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command(chrome, "--headless=new", "--no-first-run", "--remote-debugging-port=0", "--user-data-dir="+profile, "--window-size=1400,900", at)
	procgroup.Own(c)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = procgroup.Kill(c)
		_ = c.Wait()
		_ = os.RemoveAll(profile)
	}()
	ctx, stop := context.WithTimeout(t.Context(), 3*time.Minute)
	defer stop()
	text := ""
	for ctx.Err() == nil {
		if got, err := pageText(ctx, filepath.Join(profile, "DevToolsActivePort"), at); err != nil {
			text = "(" + err.Error() + ")"
		} else if text = got; strings.Contains(strings.ToLower(text), strings.ToLower(want)) {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("the editor at %s does not show %s:\n%.3000s", at, want, text)
}

// pageText asks Chrome, by the port it wrote down, for the text of the page at an address.
func pageText(ctx context.Context, portFile, at string) (string, error) {
	b, err := os.ReadFile(portFile)
	if err != nil {
		return "", err
	}
	port, _, _ := strings.Cut(string(b), "\n")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+strings.TrimSpace(port)+"/json/list", nil)
	if err != nil {
		return "", err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	var pages []struct{ Type, URL, WebSocketDebuggerURL string }
	if err := json.NewDecoder(res.Body).Decode(&pages); err != nil {
		return "", err
	}
	base, _, _ := strings.Cut(at, "?")
	for _, p := range pages {
		if p.Type == "page" && strings.HasPrefix(p.URL, base) {
			return textOf(ctx, p.WebSocketDebuggerURL)
		}
	}
	return "", os.ErrNotExist
}

func textOf(ctx context.Context, debugger string) (string, error) {
	ws, _, err := websocket.Dial(ctx, debugger, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = ws.CloseNow() }()
	ws.SetReadLimit(1 << 24)
	ask := map[string]any{"id": 1, "method": "Runtime.evaluate", "params": map[string]any{"expression": "document.body.innerText"}}
	if err := wsjson.Write(ctx, ws, ask); err != nil {
		return "", err
	}
	var said struct {
		Result struct{ Result struct{ Value string } }
	}
	err = wsjson.Read(ctx, ws, &said)
	return said.Result.Result.Value, err
}
