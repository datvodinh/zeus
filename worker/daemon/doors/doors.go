// Package doors is what an agent's program reaches outside its folder: our tools and its hooks, git's credentials, the
// network, its SSH keys and the values of its connections. Each program has its own, and they close with it.
package doors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/mcpstdio"
	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
	"example.com/app/worker/daemon/egress"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/pushgate"
	"example.com/app/worker/daemon/runenv"
)

// Behind answers what a program asks. An answer takes as long as it takes: some wait for a person.
type Behind interface {
	// Allow says whether a step may happen, or a host may be reached (the action is "network"), and why not.
	Allow(ctx context.Context, ap *pb.Approval) (ok bool, reason string)
	Credential(ctx context.Context, g *pb.GitCredentialGet) (*pb.GitCredential, error)
	Tool(ctx context.Context, name string, args json.RawMessage) toolsock.Response
}

// Config says which doors a program gets.
type Config struct {
	// ID names its sockets and its file.
	ID      string
	Harness string
	Cwd     string
	// Self is the daemon's binary: the program's helpers are run from it.
	Self   string
	Jail   Jail
	Behind Behind
	// Push takes what git sends to the push gate.
	Push http.Handler
	// Given is what its connections give it at the start. With File it finds the values in a file, those of a later Let
	// too; without it they are in its environment, and stay as they are.
	Given Given
	File  bool
	// Only are all that a program reaches that has nothing else: neither hooks nor git, connections or a way out of ours.
	Only *Server
}

// Server is a set of our tools. It is data, so that a keeper which is older than the daemon has those of the daemon.
type Server struct {
	Name  string          `json:"name"`
	Tools []mcpstdio.Tool `json:"tools"`
	// Helper is the command of our binary that has them on its standard input and output, for a harness that takes no
	// others.
	Helper string `json:"helper"`
}

// Doors are one program's.
type Doors struct {
	c      Config
	env    map[string]string
	prefix []string
	proxy  *egress.Proxy
	socket *toolsock.Server
	server *mcpstdio.HTTPServer

	mu     sync.Mutex
	closed bool
	keys   *runenv.Agent
	hide   *runenv.Redactor
	lapse  *time.Timer
}

// Open opens them. What waits behind them ends with ctx.
func Open(ctx context.Context, c Config) (*Doors, error) {
	d := &Doors{c: c, env: map[string]string{}}
	if err := d.open(ctx); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func (d *Doors) open(ctx context.Context) error {
	if d.c.Only != nil {
		return d.only(ctx)
	}
	if err := d.give(); err != nil {
		return err
	}
	proxySock := ""
	if d.c.Jail.Kind != Free {
		if SandboxBin() == "" {
			return errors.New("this machine cannot run scripts in a sandbox (bubblewrap is missing or blocked)")
		}
		proxySock = d.sock("ae")
		_ = os.Remove(proxySock)
	}
	var err error
	if d.proxy, err = egress.Start(d.host, proxySock); err != nil {
		return err
	}
	d.proxy.Pass(seam.PushGate, d.c.Push)
	out := d.proxy.Env()
	if d.c.Jail.Kind != Free {
		d.prefix = d.c.Jail.prefix(d.c.Self, d.c.Cwd, proxySock)
		out = egress.EnvFor("http://" + bridgeAddr)
	}
	maps.Copy(d.env, out)
	sock := d.sock("ad")
	// The program's own scripts reach its artifact tools the way it does: "$DAEMON_BIN" artifact ...
	d.env["DAEMON_SOCK"], d.env["DAEMON_BIN"] = sock, d.c.Self
	if d.c.Jail.Kind != Files {
		maps.Copy(d.env, git(d.c.Self, sock))
	}
	d.socket, err = toolsock.Listen(ctx, sock, d.answer)
	return err
}

// only opens the tools of a program that has nothing else.
func (d *Doors) only(ctx context.Context) (err error) {
	d.socket, err = toolsock.Listen(ctx, d.sock("ad"), func(ctx context.Context, req toolsock.Request) toolsock.Response {
		if req.Op != "tool" {
			return toolsock.Response{Error: "unknown op"}
		}
		return d.c.Behind.Tool(ctx, req.Tool, req.Args)
	})
	if err != nil {
		return err
	}
	d.server, err = mcpstdio.ListenHTTP(d.c.Only.Name, d.c.Only.Tools, d.c.Behind.Tool)
	return err
}

func (d *Doors) sock(kind string) string { return place(kind, d.c.ID, ".sock") }

func place(kind, id, ext string) string { return filepath.Join(os.TempDir(), kind+"-"+id+ext) }

// git has git ask us for credentials: a short-lived token that reads the agent's repositories, and for a push a permit
// for the broker's gate, which it reaches through the proxy. Helpers of the person's own config are cleared first.
func git(self, sock string) map[string]string {
	config := append([][2]string{
		{"credential.helper", ""},
		{"credential.helper", "!" + quote(self) + " git-credential --sock " + quote(sock)},
		{"credential.useHttpPath", "true"},
	}, pushgate.GitConfig()...)
	env := map[string]string{"GIT_TERMINAL_PROMPT": "0", "GIT_CONFIG_COUNT": strconv.Itoa(len(config))}
	for n, kv := range config {
		env[fmt.Sprintf("GIT_CONFIG_KEY_%d", n)], env[fmt.Sprintf("GIT_CONFIG_VALUE_%d", n)] = kv[0], kv[1]
	}
	return env
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Env is what points a program at them.
func (d *Doors) Env() map[string]string { return maps.Clone(d.env) }

// Give points a session at them, its environment aside. computer offers it the computer's tools as well.
func (d *Doors) Give(s *harness.Spec, computer bool) {
	if d.server != nil {
		// Over HTTP on this computer, with a token for this program only.
		s.MCP = &harness.MCPServer{
			Name: d.c.Only.Name, URL: d.server.URL, Headers: map[string]string{"Authorization": "Bearer " + d.server.Token},
			Command: d.c.Self, Args: []string{d.c.Only.Helper, "-sock", d.socket.Path()},
		}
		return
	}
	args := []string{"mcp", "--sock", d.socket.Path()}
	if computer {
		args = append(args, "--computer")
	}
	s.MCP = &harness.MCPServer{Name: "agent", Command: d.c.Self, Args: args}
	s.HookCommand = []string{d.c.Self, "hook", "--sock", d.socket.Path()}
	s.Ask, s.Sandbox = d.Ask, d.prefix
}

// Proxy is the way out as this computer has it: a jailed program's own environment names a bridge that is only in its
// jail.
func (d *Doors) Proxy() map[string]string { return d.proxy.Env() }

// Close closes them. A Let that comes later does nothing.
func (d *Doors) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}
	d.closed = true
	if d.proxy != nil {
		d.proxy.Close()
	}
	if d.lapse != nil {
		d.lapse.Stop()
	}
	if d.c.File {
		runenv.RemoveFile(d.File())
	}
	if d.keys != nil {
		d.keys.Close()
	}
	if d.socket != nil {
		d.socket.Close()
	}
	if d.server != nil {
		d.server.Close()
	}
}
