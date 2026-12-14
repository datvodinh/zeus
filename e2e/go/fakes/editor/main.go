// Command editor is a stand-in for an editor server (VS Code's, openvscode-server or code-server) in end-to-end
// tests. It takes the flags the daemon gives the real ones, listens on the unix socket it is told, and serves a
// page, an echo and a socket under its base path. Built as openvscode-server (told its base path) and as code-server
// (serves at the root, whatever the path in the browser).
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/coder/websocket"
)

func main() {
	var sock, base string
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		next := func() string {
			i++
			if i < len(args) {
				return args[i]
			}
			return ""
		}
		switch args[i] {
		case "--socket-path", "--socket":
			sock = next()
		case "--server-base-path":
			base = strings.TrimRight(next(), "/")
		case "--auth":
			next()
		case "--fail":
			fmt.Fprintln(os.Stderr, "the fake editor was told to fail")
			os.Exit(3)
		}
	}
	if sock == "" {
		fmt.Fprintln(os.Stderr, "no socket path")
		os.Exit(2)
	}
	cwd, _ := os.Getwd()
	ln, err := net.Listen("unix", sock)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	mux := http.NewServeMux()
	// The page: what a browser test looks for, and a script that proves a socket goes through.
	mux.HandleFunc("GET "+base+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		trees, readonly := workspaceOf(r.URL.Query().Get("workspace"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// A real server sends its own frame rule; the broker must take it off and put its own.
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		// VS Code's server sends its own frame rule in a policy of its own, beside its content policy.
		w.Header().Add("Content-Security-Policy", "script-src 'self' 'unsafe-inline'; frame-ancestors 'self'")
		w.Header().Add("Content-Security-Policy", "frame-ancestors 'self'")
		_, _ = fmt.Fprintf(w, `<!doctype html><title>fake editor</title>
<h1 id="name">Fake editor (%s)</h1><p id="folder">%s</p><p id="cwd">%s</p><p id="trees">%s</p><p id="readonly">%s</p><p id="socket">connecting</p>
<script>
const ws = new WebSocket((location.protocol === "https:" ? "wss://" : "ws://") + location.host + location.pathname + "ws");
ws.onopen = () => ws.send("ping from the page");
ws.onmessage = (e) => { document.getElementById("socket").textContent = e.data; };
</script>`, filepath.Base(os.Args[0]), r.URL.Query().Get("folder"), cwd, trees, readonly)
	})
	// What the server saw of a request, so a test can check what the broker passed on.
	mux.HandleFunc(base+"/echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"method": r.Method, "path": r.URL.Path, "host": r.Host, "body": string(body), "cookie": r.Header.Get("Cookie"), "cwd": cwd,
		})
	})
	// The editor's terminal and Source Control: git, run in a folder with the server's own environment, as the real
	// servers run it for the person.
	mux.HandleFunc("POST "+base+"/terminal", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Dir  string   `json:"dir"`
			Args []string `json:"args"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		cmd := exec.CommandContext(r.Context(), "git", in.Args...)
		cmd.Dir = in.Dir
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			code = 1
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"out": string(out), "code": code})
	})
	mux.HandleFunc("GET "+base+"/ws", func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		for {
			typ, b, err := ws.Read(r.Context())
			if err != nil {
				return
			}
			if err := ws.Write(r.Context(), typ, append([]byte("echo: "), b...)); err != nil {
				return
			}
		}
	})
	_ = http.Serve(ln, mux)
}
