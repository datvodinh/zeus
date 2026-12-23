package harness

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// HookWait is how long HookCommand waits for an answer before it refuses the step itself: longer than an approval
// waits for a person, whose own answer then comes first.
const HookWait = 31 * time.Minute

// ToolWait is how long a harness has to wait for one of our tools: longer than its MCP server does itself (mcpstdio),
// whose own answer then comes first.
const ToolWait = 36 * time.Minute

// Spec says how to start one session.
type Spec struct {
	// Binary overrides the harness executable (tests point it at a fake).
	Binary string
	Cwd    string
	Model  string
	// Prompt is the first user message. A session without one does nothing before its first Send.
	Prompt string
	// Resume is a native session id to continue.
	Resume string
	// SystemPrompt is appended to the harness's own.
	SystemPrompt string
	// Env is added to the process environment (leased secrets, and a provider key the daemon read from its own
	// environment; never logged).
	Env map[string]string
	// HomeDir isolates the harness's config (CLAUDE_CONFIG_DIR, CODEX_HOME) when set.
	HomeDir string
	// MCP is a stdio MCP server the session gets as "agent" (or "coordinator" for hosts).
	MCP *MCPServer
	// HookCommand answers Claude Code PreToolUse hooks (stdin JSON in, decision JSON out), within HookWait.
	HookCommand []string
	// Ask decides a permission request raised inside the harness protocol (Codex, ACP).
	Ask func(ctx context.Context, a *pb.Approval) (allow bool, reason string)
	// AllowedTools limits the harness's own tools ("" entry = none). Nil keeps the harness default.
	AllowedTools []string
	// Timeout bounds a script run (0 = the adapter's default).
	Timeout time.Duration
	// Tools are agent tools an in-process harness offers its model (the computer-use loop); Call runs one, computer
	// actions included ("computer_<action>").
	Tools []ToolDef
	Call  func(ctx context.Context, name string, input json.RawMessage) (ToolResult, error)
	// Group is the control group the harness process starts in (Linux); nil is that of the daemon.
	Group *os.File
	// Sandbox is the command prefix the harness process runs under: bubblewrap whose only network is the egress
	// bridge (for scripts also a read-only file system with the home folder hidden). Empty runs it directly.
	Sandbox []string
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

// Item is one thing a session produced: a stream event, a usage sample, its native session id, or the id of a message
// that it has read now (Reader).
type Item struct {
	Event   *pb.StreamEvent
	Usage   *pb.Usage
	Session string
	Took    string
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

// Reader is a Process that also reads in the middle of a turn, and says when it has read a message.
type Reader interface {
	Process
	// SendAs is Send for a message with an id. One that is sent twice is read once.
	SendAs(ctx context.Context, id, text string) error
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

// Device is a device-code sign-in waiting for the person: open URL and enter Code before Expires.
type Device struct {
	Code    string
	URL     string
	Expires time.Time
}

// ErrNoDevice: the harness could not start a device sign-in at all (no code came), as opposed to a code that expired.
var ErrNoDevice = errors.New("the sign-in could not start")
