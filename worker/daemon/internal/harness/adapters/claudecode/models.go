package claudecode

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/internal/harness"
	"example.com/app/worker/daemon/internal/harness/procgroup"
)

var _ harness.Lister = Adapter{}

// Models asks Claude Code for its models with the initialize control request, before any turn: the list its model
// picker shows for this sign-in.
func (a Adapter) Models(ctx context.Context, s harness.Spec) ([]*pb.ModelInfo, string, error) {
	bin := s.Binary
	if bin == "" {
		bin = a.Binary()
	}
	dir, err := os.MkdirTemp("", "cc-models-")
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	mcpFile := filepath.Join(dir, "mcp.json")
	if err := writeJSON(mcpFile, map[string]any{"mcpServers": map[string]any{}}); err != nil {
		return nil, "", err
	}
	argv := append(append([]string{}, s.Sandbox...), bin, "-p", "--input-format", "stream-json", "--output-format", "stream-json",
		"--verbose", "--setting-sources", "project,local", "--strict-mcp-config", "--mcp-config", mcpFile)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	if s.HomeDir != "" {
		cmd.Env = append(cmd.Env, "CLAUDE_CONFIG_DIR="+s.HomeDir)
	}
	for k, v := range s.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	procgroup.Own(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, "", err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, "", err
	}
	var stderr strings.Builder
	cmd.Stderr = &limitWriter{w: &stderr, n: 16 << 10}
	if err := cmd.Start(); err != nil {
		return nil, "", fmt.Errorf("start %s: %w", bin, err)
	}
	defer func() {
		_ = procgroup.Kill(cmd)
		_ = cmd.Wait()
	}()
	req, _ := json.Marshal(map[string]any{"type": "control_request", "request_id": "models", "request": map[string]any{"subtype": "initialize"}})
	if _, err := stdin.Write(append(req, '\n')); err != nil {
		return nil, "", err
	}
	type entry struct {
		Value        string   `json:"value"`
		DisplayName  string   `json:"displayName"`
		Description  string   `json:"description"`
		EffortLevels []string `json:"supportedEffortLevels"`
	}
	type reply struct {
		models  []entry
		version string
		err     error
	}
	got := make(chan reply, 1)
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 1<<20), 64<<20)
		for sc.Scan() {
			var l struct {
				Type     string `json:"type"`
				Response struct {
					Subtype   string `json:"subtype"`
					RequestID string `json:"request_id"`
					Error     string `json:"error"`
					Response  struct {
						Models  []entry `json:"models"`
						Version string  `json:"claude_code_version"`
					} `json:"response"`
				} `json:"response"`
			}
			if json.Unmarshal(sc.Bytes(), &l) != nil || l.Type != "control_response" || l.Response.RequestID != "models" {
				continue
			}
			if l.Response.Subtype != "success" {
				got <- reply{err: errors.New(cmp(l.Response.Error, "claude code refused the initialize request"))}
				return
			}
			got <- reply{models: l.Response.Response.Models, version: l.Response.Response.Version}
			return
		}
		msg := strings.TrimSpace(stderr.String())
		got <- reply{err: errors.New(cmp(lastLines(msg, 5), "claude code exited before listing its models"))}
	}()
	tctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var r reply
	select {
	case r = <-got:
	case <-tctx.Done():
		return nil, "", errors.New("claude code did not list its models within a minute")
	}
	if r.err != nil {
		return nil, "", r.err
	}
	out := make([]*pb.ModelInfo, 0, len(r.models))
	for _, m := range r.models {
		if m.Value == "" {
			continue
		}
		out = append(out, &pb.ModelInfo{
			Id: m.Value, Name: cmp(m.DisplayName, m.Value), Description: m.Description,
			Provider: "Anthropic", IsDefault: m.Value == "default", Efforts: m.EffortLevels,
		})
	}
	return out, r.version, nil
}

func cmp(s, or string) string {
	if strings.TrimSpace(s) == "" {
		return or
	}
	return s
}
