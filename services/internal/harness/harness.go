package harness

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

// Spec says how to start one session.
type Spec struct {
	// Binary overrides the harness executable (tests point it at a fake).
	Binary string
	Cwd    string
	Model  string
	// Prompt is the first user message.
	Prompt string
	// Resume is a native session id to continue.
	Resume string
	// SystemPrompt is appended to the harness's own.
	SystemPrompt string
	// Env is added to the process environment (leased credentials, never logged).
	Env map[string]string
	// HomeDir isolates the harness's config (CLAUDE_CONFIG_DIR, CODEX_HOME) when set.
	HomeDir string
	// MCP is a stdio MCP server the session gets as "agent" (or "coordinator" for hosts).
	MCP *MCPServer
	// HookCommand answers Claude Code PreToolUse hooks (stdin JSON in, decision JSON out).
	HookCommand []string
	// Ask decides a permission request raised inside the harness protocol (Codex, ACP).
	Ask func(ctx context.Context, a *pb.Approval) (allow bool, reason string)
	// AllowedTools limits the harness's own tools ("" entry = none). Nil keeps the harness default.
	AllowedTools []string
	// Timeout bounds a script run (0 = the adapter's default).
	Timeout time.Duration
	// APIKeyHelper prints the API key on demand (Claude Code apiKeyHelper); the key is then not in Env.
	APIKeyHelper []string
	// Tools are agent tools an in-process harness offers its model (the computer-use loop); Call runs one, computer
	// actions included ("computer_<action>").
	Tools []ToolDef
	Call  func(ctx context.Context, name string, input json.RawMessage) (ToolResult, error)
	// ChatGPT signs the harness in with the short-lived part of a shared sign-in, kept in memory (Codex
	// chatgptAuthTokens); RefreshChatGPT gets the current one when the harness says it was refused.
	ChatGPT        *ChatGPTTokens
	RefreshChatGPT func(ctx context.Context) (*ChatGPTTokens, error)
	// Sandbox is the command prefix the harness process runs under: bubblewrap whose only network is the egress
	// bridge (for scripts also a read-only file system with the home folder hidden). Empty runs it directly.
	Sandbox []string
}

// ChatGPTTokens is a ChatGPT access token with the account it belongs to.
type ChatGPTTokens struct {
	Access, Account, Plan string
}

// ToolDef is one tool an in-process harness offers its model.
type ToolDef struct {
	Name, Description string
	Schema            map[string]any
}

// ToolResult is what a tool returned: text, and for screenshots a JPEG.
type ToolResult struct {
	Text  string
	Image []byte
	// Size of the screen the image shows.
	Width, Height int
}

// MCPServer is one MCP server: streamable HTTP (URL + Headers) where the adapter supports it, else stdio
// (Command + Args), the shim for hosts whose remote MCP support is unverified. A server may offer both.
type MCPServer struct {
	Name    string
	URL     string
	Headers map[string]string
	Command string
	Args    []string
	Env     map[string]string
}

// Item is one thing a session produced: a stream event, a usage sample, or its native session id.
type Item struct {
	Event   *pb.StreamEvent
	Usage   *pb.Usage
	Session string
}

// Process is a running session.
type Process interface {
	// Items closes when the process exits.
	Items() <-chan Item
	// Send starts a new turn, or steers the current one, with a user message.
	Send(ctx context.Context, text string) error
	// SetModel takes effect at the next turn.
	SetModel(ctx context.Context, model string) error
	// Interrupt stops the current turn and keeps the session.
	Interrupt(ctx context.Context) error
	// Kill ends the process.
	Kill()
	// Wait returns when the process has exited.
	Wait() error
}

// Adapter starts sessions of one harness.
type Adapter interface {
	Name() string
	// Binary is the default executable name, used to detect the harness on a machine.
	Binary() string
	Start(ctx context.Context, s Spec) (Process, error)
}

// Lister is an adapter whose CLI lists the models it takes for the sign-in in Spec (Env and HomeDir, as for a run).
// The list is the CLI's own, read through its protocol; version is the CLI's version as it reports it.
type Lister interface {
	Models(ctx context.Context, s Spec) (models []*pb.ModelInfo, version string, err error)
}

var (
	mu       sync.Mutex
	adapters = map[string]Adapter{}
)

// Register makes an adapter available by name.
func Register(a Adapter) {
	mu.Lock()
	defer mu.Unlock()
	adapters[a.Name()] = a
}

// Get returns a registered adapter.
func Get(name string) (Adapter, error) {
	mu.Lock()
	defer mu.Unlock()
	a, ok := adapters[name]
	if !ok {
		return nil, fmt.Errorf("no harness adapter %q", name)
	}
	return a, nil
}

// Names lists registered adapters.
func Names() []string {
	mu.Lock()
	defer mu.Unlock()
	var out []string
	for n := range adapters {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Device is a device-code sign-in waiting for the person: open URL and enter Code before Expires.
type Device struct {
	Code    string
	URL     string
	Expires time.Time
}

// ErrNoDevice: the harness could not start a device sign-in at all (no code came), as opposed to a code that expired.
var ErrNoDevice = errors.New("the sign-in could not start")
