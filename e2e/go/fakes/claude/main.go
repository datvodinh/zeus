// Command claude is a stand-in for the Claude Code CLI in end-to-end tests. It speaks the same stream-json protocol,
// runs the PreToolUse hook from --settings and calls the MCP server from --mcp-config, following a scenario file
// (FAKE_SCENARIO) instead of a model. Shapes match the recordings in proto/testdata/claudecode.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fake struct {
	out     *bufio.Writer
	session string
	model   string
	cwd     string
	hook    string
	mcpName string
	mcp     *mcp.ClientSession
	scen    Scenario
	used    map[int]bool
	outMu   sync.Mutex
	recMu   sync.Mutex
	// interrupt is signalled by a control_request interrupt from stdin.
	interrupt chan struct{}
	turn      int
	env       map[string]any
	last      map[string]any
	// vars holds every MCP result's fields; start_thread also keeps each new thread as thread1, thread2, ...
	vars     map[string]any
	starts   int
	msgN     int
	toolN    int
	ctx      context.Context
	stateDir string
}

// setupToken acts like `claude setup-token` in a terminal when FAKE_SETUP_TOKEN is set: a sign-in link, then the
// pasted code; GOOD-CODE prints a long-lived token, anything else fails. Each start gets a fresh link.
func setupToken() {
	if os.Getenv("FAKE_SETUP_TOKEN") == "" {
		fmt.Println("setup-token is not available here")
		os.Exit(1)
	}
	state := os.Getenv("FAKE_STATE")
	n := 1
	if b, err := os.ReadFile(filepath.Join(state, "setup-starts")); err == nil {
		_, _ = fmt.Sscan(string(b), &n)
		n++
	}
	_ = os.WriteFile(filepath.Join(state, "setup-starts"), []byte(strconv.Itoa(n)), 0o600)
	url := fmt.Sprintf("https://claude.com/cai/oauth/authorize?code=true&client_id=fake&state=s%d", n)
	fmt.Print("Welcome to Claude Code\r\n\x1b[2mOpening browser to sign in\x1b[0m\r\n")
	fmt.Printf("Browser didn't open? Use the URL below to sign in\r\n\x1b]8;id=1;%s\x07%s\x1b]8;;\x07\r\nPaste code here if prompted > ", url, url[:60])
	var line []byte
	in := bufio.NewReader(os.Stdin)
	for {
		c, err := in.ReadByte()
		if err != nil || c == '\r' || c == '\n' {
			break
		}
		line = append(line, c)
	}
	code := strings.TrimSpace(string(line))
	if code != "GOOD-CODE" {
		fmt.Print("\r\nOAuth error: Invalid code\r\n")
		os.Exit(1)
	}
	fmt.Print("\r\n\x1b[32m✓ Long-lived authentication token created successfully!\x1b[0m\r\n\r\nYour OAuth token (valid for 1 year):\r\n\r\n\x1b[1msk-ant-oat01-fake-setup-token-0123456789abcdefghij\x1b[0m\r\n\r\nStore this token securely.\r\n")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "setup-token" {
		setupToken()
		return
	}
	fs := flag.NewFlagSet("claude", flag.ContinueOnError)
	var mcpConfig, settings, resume, model, appendSys, tools, allowed, disallowed, inFmt, outFmt, perm, sources string
	var verbose, partial, strict, printMode bool
	fs.BoolVar(&printMode, "p", false, "")
	fs.StringVar(&inFmt, "input-format", "", "")
	fs.StringVar(&outFmt, "output-format", "", "")
	fs.BoolVar(&verbose, "verbose", false, "")
	fs.BoolVar(&partial, "include-partial-messages", false, "")
	fs.StringVar(&perm, "permission-mode", "", "")
	fs.StringVar(&sources, "setting-sources", "", "")
	fs.StringVar(&model, "model", "claude-sonnet-5-5", "")
	fs.StringVar(&resume, "resume", "", "")
	fs.StringVar(&appendSys, "append-system-prompt", "", "")
	fs.StringVar(&tools, "tools", "", "")
	fs.StringVar(&allowed, "allowedTools", "", "")
	fs.StringVar(&disallowed, "disallowedTools", "", "")
	fs.BoolVar(&strict, "strict-mcp-config", false, "")
	fs.StringVar(&mcpConfig, "mcp-config", "", "")
	fs.StringVar(&settings, "settings", "", "")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if os.Getenv("FAKE_REQUIRE_TOKEN") != "" && os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") == "" && os.Getenv("ANTHROPIC_API_KEY") == "" {
		fmt.Fprintln(os.Stderr, "Not logged in")
		os.Exit(1)
	}
	f := &fake{out: bufio.NewWriter(os.Stdout), model: model, used: map[int]bool{}, interrupt: make(chan struct{}, 1), last: map[string]any{}, ctx: context.Background()}
	f.cwd, _ = os.Getwd()
	f.stateDir = os.Getenv("FAKE_STATE")
	f.session = resume
	if f.session == "" {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		f.session = hex.EncodeToString(b)
	}
	b, err := os.ReadFile(os.Getenv("FAKE_SCENARIO"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "no scenario:", err)
		os.Exit(1)
	}
	if err := json.Unmarshal(b, &f.scen); err != nil {
		fmt.Fprintln(os.Stderr, "bad scenario:", err)
		os.Exit(1)
	}
	helperKey := ""
	if settings != "" {
		var s struct {
			APIKeyHelper string `json:"apiKeyHelper"`
			Hooks        struct {
				PreToolUse []struct {
					Hooks []struct {
						Command string `json:"command"`
					} `json:"hooks"`
				} `json:"PreToolUse"`
			} `json:"hooks"`
		}
		if b, err := os.ReadFile(settings); err == nil && json.Unmarshal(b, &s) == nil && len(s.Hooks.PreToolUse) > 0 && len(s.Hooks.PreToolUse[0].Hooks) > 0 {
			f.hook = s.Hooks.PreToolUse[0].Hooks[0].Command
		}
		if s.APIKeyHelper != "" {
			// Like Claude Code: the key comes from the helper's stdout.
			out, err := exec.Command("sh", "-c", s.APIKeyHelper).Output()
			if err != nil {
				helperKey = "error"
			} else {
				helperKey = strings.TrimSpace(string(out))
			}
		}
	}
	// FAKE_OWN_SIGN_IN names the folder holding the machine's own sign-in. Like the real one, any other config folder
	// with no token, key or helper is not logged in, and sessions live in the config folder: a resume finds only the
	// sessions there.
	if own := os.Getenv("FAKE_OWN_SIGN_IN"); own != "" {
		dir := os.Getenv("CLAUDE_CONFIG_DIR")
		if dir != own && os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") == "" && os.Getenv("ANTHROPIC_API_KEY") == "" && helperKey == "" {
			fmt.Println(`{"type":"result","subtype":"success","is_error":true,"result":"Not logged in · Please run /login"}`)
			os.Exit(1)
		}
		file := filepath.Join(dir, "projects", regexp.MustCompile(`[^a-zA-Z0-9]`).ReplaceAllString(f.cwd, "-"), f.session+".jsonl")
		if _, err := os.Stat(file); resume != "" && err != nil {
			fmt.Fprintln(os.Stderr, "No conversation found with session ID: "+resume)
			os.Exit(1)
		}
		_ = os.MkdirAll(filepath.Dir(file), 0o700)
		_ = os.WriteFile(file, []byte("{}\n"), 0o600)
	}
	if mcpConfig != "" {
		f.connectMCP(mcpConfig)
	}
	// Which logins reached the process (never their values).
	f.record("start", map[string]any{
		"args": os.Args[1:], "resume": resume, "system": appendSys, "tools": tools, "allowed": allowed, "disallowed": disallowed, "model": model,
		"has_oauth": os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "", "has_api_key": os.Getenv("ANTHROPIC_API_KEY") != "", "isolated": os.Getenv("CLAUDE_CONFIG_DIR") != "", "config_dir": os.Getenv("CLAUDE_CONFIG_DIR"),
		"oauth_hash": hashOf(os.Getenv("CLAUDE_CODE_OAUTH_TOKEN")), "api_key_hash": hashOf(os.Getenv("ANTHROPIC_API_KEY")),
		"key_helper": helperKey != "", "helper_key_hash": hashOf(helperKey), "auto_memory_off": os.Getenv("CLAUDE_CODE_DISABLE_AUTO_MEMORY") == "1",
	})
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 16<<20)
	// stdin is read alongside the turn, so an interrupt lands while a step is still sleeping.
	lines := make(chan []byte, 64)
	go func() {
		for in.Scan() {
			b := append([]byte(nil), in.Bytes()...)
			var l struct {
				Type    string `json:"type"`
				Request struct {
					Subtype string `json:"subtype"`
				} `json:"request"`
				RequestID string `json:"request_id"`
			}
			if json.Unmarshal(b, &l) == nil && l.Type == "control_request" && l.Request.Subtype == "interrupt" {
				f.record("interrupt", map[string]any{})
				f.emit(map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": l.RequestID}})
				select {
				case f.interrupt <- struct{}{}:
				default:
				}
				continue
			}
			lines <- b
		}
		close(lines)
	}()
	for b := range lines {
		var l struct {
			Type    string `json:"type"`
			Request struct {
				Subtype string `json:"subtype"`
				Model   string `json:"model"`
			} `json:"request"`
			RequestID string `json:"request_id"`
			Message   struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(b, &l) != nil {
			continue
		}
		switch l.Type {
		case "control_request":
			if l.Request.Subtype == "initialize" {
				f.record("models_probe", map[string]any{"has_oauth": os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "", "config_dir": os.Getenv("CLAUDE_CONFIG_DIR")})
				f.emit(map[string]any{"type": "control_response", "response": map[string]any{
					"subtype": "success", "request_id": l.RequestID,
					"response": map[string]any{"models": f.models(), "claude_code_version": "0.0.0-fake"},
				}})
				continue
			}
			if l.Request.Subtype == "set_model" {
				f.model = l.Request.Model
				f.record("set_model", map[string]any{"model": f.model})
			}
			f.emit(map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": l.RequestID}})
		case "user":
			var sb strings.Builder
			for _, c := range l.Message.Content {
				sb.WriteString(c.Text)
			}
			f.runTurn(sb.String())
		}
	}
	if f.mcp != nil {
		_ = f.mcp.Close()
	}
}

func hashOf(s string) string {
	if s == "" {
		return ""
	}
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:4])
}

// models is what initialize lists: $FAKE_STATE/models-claude-code.json when a test wrote one (the CLI's list
// changing between probes), else a small list of its own.
func (f *fake) models() any {
	if b, err := os.ReadFile(filepath.Join(f.stateDir, "models-claude-code.json")); err == nil {
		var v any
		if json.Unmarshal(b, &v) == nil {
			return v
		}
	}
	efforts := []string{"low", "medium", "high"}
	return []map[string]any{
		{"value": "default", "displayName": "Default (recommended)", "description": "The fake's default", "supportsEffort": true, "supportedEffortLevels": efforts},
		{"value": "opus", "displayName": "Opus", "description": "Fake large model", "supportsEffort": true, "supportedEffortLevels": efforts},
		{"value": "sonnet", "displayName": "Sonnet", "description": "Fake middle model", "supportsEffort": true, "supportedEffortLevels": efforts},
		{"value": "haiku", "displayName": "Haiku", "description": "Fake small model"},
	}
}

func (f *fake) record(kind string, v map[string]any) {
	if f.stateDir == "" {
		return
	}
	f.recMu.Lock()
	defer f.recMu.Unlock()
	v["kind"], v["session"], v["ts"] = kind, f.session, time.Now().UnixMilli()
	b, _ := json.Marshal(v)
	fh, err := os.OpenFile(filepath.Join(f.stateDir, "calls.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = fh.Close() }()
	_, _ = fh.Write(append(b, '\n'))
}
