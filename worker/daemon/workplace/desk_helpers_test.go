package workplace

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"example.com/app/worker/daemon/link/linktest"
)

const (
	fakeSidecarVar = "WORKPLACE_FAKE_SIDECAR"
	fakeLabelVar   = "WORKPLACE_FAKE_LABEL"
)

// tinyJPEG is a 1 by 1 JPEG, all a screenshot needs to be here.
const tinyJPEG = "/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP//////////////////////////////////////////////////////////////////////////////////////wgALCAABAAEBAREA/8QAFBABAAAAAAAAAAAAAAAAAAAAAP/aAAgBAQABPxA="

// fakeSidecar answers the sidecar's JSON-RPC on stdin: label is the word under every point and in focus, and each
// action that changes the screen is written to journal.
func fakeSidecar(journal, label string) {
	in := bufio.NewScanner(os.Stdin)
	out := json.NewEncoder(os.Stdout)
	for in.Scan() {
		var req struct {
			ID     int64           `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(in.Bytes(), &req) != nil {
			continue
		}
		var res any = map[string]any{}
		switch req.Method {
		case "start":
			res = map[string]int{"width": 1280, "height": 800}
		case "screenshot":
			res = map[string]any{"jpeg": tinyJPEG, "width": 1280, "height": 800}
		case "label_at", "focused_label":
			res = map[string]string{"label": label, "source": "ax"}
		case "click", "type", "key", "scroll":
			f, err := os.OpenFile(journal, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err == nil {
				_, _ = f.WriteString(req.Method + " " + string(req.Params) + "\n")
				_ = f.Close()
			}
		}
		_ = out.Encode(map[string]any{"id": req.ID, "result": res})
	}
}

// atDesk is the place of a run of harness whose desktop is the fake sidecar, showing label everywhere; acted lists what
// it did.
func atDesk(t *testing.T, b *linktest.Broker, s Stream, harness, label string) (p *Place, acted func() []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake sidecar is started through env")
	}
	journal := filepath.Join(t.TempDir(), "acted")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	d := newPlaces(t, b, Config{Sandboxes: func() bool { return true }}, "env", fakeSidecarVar+"="+journal, fakeLabelVar+"="+label, self)
	p = d.Open(assigned("r1", harness), s)
	t.Cleanup(func() { p.desk.Close() })
	return p, func() []string {
		b, _ := os.ReadFile(journal)
		var acted []string
		for line := range strings.Lines(string(b)) {
			acted = append(acted, strings.Fields(line)[0])
		}
		return acted
	}
}
