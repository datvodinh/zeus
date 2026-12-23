package webstack

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// TestWebStack serves the web suite (apps/pwa/e2e): a control API that starts real brokers serving the built web app,
// pairs daemons with the fake harness, runs the coordinator and seeds state. It runs only with E2E_WEB_STACK set
// to the file where it writes its address, and ends when the suite posts /stop.
func TestWebStack(t *testing.T) {
	out := os.Getenv("E2E_WEB_STACK")
	if out == "" {
		t.Skip("run by the web suite")
	}
	web := os.Getenv("E2E_WEB_DIR")
	if web == "" {
		web = filepath.Join(stack.Root, "apps", "pwa", "app", "dist")
	}
	if _, err := os.Stat(filepath.Join(web, "index.html")); err != nil {
		t.Fatalf("build the web app first: %v", err)
	}
	stack.Bin(t, "broker")
	ws := &webStack{t: t, web: stack.StartWebServer(t, web), brokers: map[string]*webBroker{}, done: make(chan struct{})}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: ws.routes(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	if err := os.WriteFile(out, []byte("http://"+ln.Addr().String()), 0o600); err != nil {
		t.Fatal(err)
	}
	life := 55 * time.Minute
	if d, ok := t.Deadline(); ok {
		life = time.Until(d) - time.Minute
	}
	select {
	case <-ws.done:
	case <-time.After(life):
		ws.once.Do(func() { close(ws.done) })
	}
	_ = srv.Close()
	ws.wg.Wait()
}

type webStack struct {
	t *testing.T
	// web is the address of the web server with the built web app, which every broker passes requests to.
	web     string
	mu      sync.Mutex
	n       int
	brokers map[string]*webBroker
	done    chan struct{}
	once    sync.Once
	wg      sync.WaitGroup
	// holds are the locks on computers' records the web tests hold, by broker id and machine name (hold_test.go).
	holds sync.Map
}

type webBroker struct {
	b        *stack.Broker
	br       *stack.Browser
	app      *stack.App
	machines map[string]*stack.Machine
	coord    *stack.Coordinator
	codes    []string
	github   *stack.FakeGitHub
	code     *codehost.Host
	apple    *stack.FakeApple
	stop     chan struct{}
	stopOnce sync.Once
}

func reply(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

// canHost says whether a connected computer of the broker can take a new project already.
func (ws *webStack) canHost(wb *webBroker) bool {
	if wb.app == nil {
		return false
	}
	res, err := wb.app.Try(&pb.Request_MachineList{MachineList: &pb.MachineList{}})
	if err != nil {
		return false
	}
	for _, m := range res.GetMachines().GetMachines() {
		if m.CanHost && m.Online {
			return true
		}
	}
	return false
}

func (ws *webStack) get(id string) (*webBroker, error) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	b, ok := ws.brokers[id]
	if !ok {
		return nil, fmt.Errorf("no broker %s", id)
	}
	return b, nil
}

func (ws *webStack) routes() http.Handler {
	mux := http.NewServeMux()
	ws.codeHostRoutes(mux)
	ws.offRoute(mux)
	ws.oldProjectRoute(mux)
	ws.ownerLinkRoute(mux)
	mux.HandleFunc("POST /stop", func(w http.ResponseWriter, _ *http.Request) {
		ws.once.Do(func() { close(ws.done) })
		reply(w, map[string]bool{"ok": true}, nil)
	})
	// The web test is over: stop its broker, daemons and coordinator, and drop its database.
	mux.HandleFunc("POST /broker/{id}/stop", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err == nil {
			wb.stopOnce.Do(func() { close(wb.stop) })
			ws.mu.Lock()
			delete(ws.brokers, r.PathValue("id"))
			ws.mu.Unlock()
		}
		reply(w, map[string]bool{"ok": true}, nil)
	})
	// A fresh broker on fresh ports and a fresh database, serving the web app.
	mux.HandleFunc("POST /broker", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			GitHub      bool     `json:"github"`
			Apple       bool     `json:"apple"`
			CodeHost    bool     `json:"codeHost"`
			NoMail      bool     `json:"noMail"`
			NoGitHubApp bool     `json:"noGitHubApp"`
			Args        []string `json:"args"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		wb := &webBroker{machines: map[string]*stack.Machine{}, stop: make(chan struct{})}
		// Each broker lives in its own subtest, so its processes and database go away when the web test ends
		// (POST /broker/{id}/stop) instead of piling up until the whole suite stops.
		ready := make(chan error, 1)
		ws.wg.Go(func() {
			ok := ws.t.Run("broker", func(st *testing.T) {
				var env []string
				if in.GitHub {
					wb.github = stack.StartFakeGitHub(st, stack.GitHubUser{ID: 4242, Login: "dana-gh", Name: "Dana", Email: "dana@example.com"})
					env = append(env, wb.github.Env()...)
				}
				if in.Apple {
					wb.apple = stack.StartFakeApple(st, "apple-sub-1", "dana@example.com", "Dana")
					env = append(env, wb.apple.Env()...)
				}
				if in.CodeHost {
					wb.code = codehost.Start(st, "acme", "web")
					env = append(append(env, wb.code.Env()...), "BROKER_PULL_POLL=500ms")
				}
				args := append([]string{"-schedule-jitter", "0s", "-schedule-retry", "1s", "-relay-timeout", stack.Patience(15 * time.Second).String()}, in.Args...)
				wb.b = stack.StartBroker(st, stack.Options{
					WebURL: ws.web, Env: env, Args: args, MoveAfter: 30 * time.Second, Editor: true, NoMailOutbox: in.NoMail,
					NoGitHubApp: in.NoGitHubApp, Heartbeat: beat(),
				})
				ready <- nil
				select {
				case <-wb.stop:
				case <-ws.done:
				}
				if wb.app != nil {
					wb.app.Close()
				}
			})
			if !ok {
				select {
				case ready <- errors.New("the broker did not start"):
				default:
				}
			}
		})
		if err := <-ready; err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		ws.n++
		id := strconv.Itoa(ws.n)
		ws.brokers[id] = wb
		ws.mu.Unlock()
		reply(w, map[string]string{"id": id, "url": wb.b.URL, "editorURL": wb.b.EditorURL, "daemonURL": wb.b.DaemonURL, "setupToken": wb.b.SetupToken(), "dataDir": wb.b.DataDir}, nil)
	})
	mux.HandleFunc("GET /broker/{id}/mail", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		reply(w, map[string]string{"code": wb.b.MailCode(r.URL.Query().Get("to"))}, nil)
	})
	// The owner, signed up with a software passkey; returns the session cookie for the browser.
	mux.HandleFunc("POST /broker/{id}/owner", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		if wb.app == nil {
			wb.br = wb.b.NewBrowser()
			st, codes := wb.br.Register("Dana", wb.b.SetupToken())
			if st != 200 {
				reply(w, nil, fmt.Errorf("register: %d", st))
				return
			}
			wb.codes = codes
			wb.app = wb.br.Open()
		}
		reply(w, map[string]any{"cookie": wb.br.Cookie(), "recoveryCodes": wb.codes}, nil)
	})
	// Sign in as the owner the app claimed the workspace as, by email code, for /do.
	mux.HandleFunc("POST /broker/{id}/signin", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		var in struct {
			Email string `json:"email"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		br := wb.b.NewBrowser()
		if st, body := br.Post("/v1/auth/email/start", map[string]string{"email": in.Email}); st != 200 {
			reply(w, nil, fmt.Errorf("email start: %d %s", st, body))
			return
		}
		code := wb.b.MailCode(in.Email)
		if st, body := br.Post("/v1/auth/email/finish", map[string]string{"email": in.Email, "code": code}); st != 200 {
			reply(w, nil, fmt.Errorf("email finish: %d %s", st, body))
			return
		}
		app, err := br.TryOpen()
		if err != nil {
			reply(w, nil, err)
			return
		}
		wb.br, wb.app = br, app
		reply(w, map[string]bool{"ok": true}, nil)
	})
	// Use the session a real browser signed in with (GitHub, Apple, email) for /do.
	mux.HandleFunc("POST /broker/{id}/adopt", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		var in struct {
			Cookie string `json:"cookie"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		wb.br = wb.b.NewBrowser()
		wb.br.SetCookie(in.Cookie)
		// The owner's passkey is in the test's browser: what the stack approves for it steps up as /stepup does.
		wb.b.StepUpBy = func() { wb.b.SQL(`UPDATE web_sessions SET stepup_at = now()`) }
		app, err := wb.br.TryOpen()
		if err != nil {
			reply(w, nil, err)
			return
		}
		wb.app = app
		reply(w, map[string]bool{"ok": true}, nil)
	})
	// What /v1/auth/state says about the session the app uses (for example whether it enrolled its device key).
	mux.HandleFunc("POST /broker/{id}/authstate", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err == nil && wb.br == nil {
			err = errors.New("make the owner first")
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		reply(w, wb.br.State(), nil)
	})
	// Confirm on the session the app uses (good for two minutes), as Face ID would: with the owner's passkey when
	// this side holds it, else marked in the broker's database (an owner whose passkey is in the browser's
	// authenticator). {"off": true} ends every session's step-up, so a helper that approved leaves none behind.
	mux.HandleFunc("POST /broker/{id}/stepup", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err == nil && wb.br == nil {
			err = errors.New("make the owner first")
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		var in struct {
			Off bool `json:"off"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		switch {
		case in.Off:
			wb.b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
		case wb.br.Passkey.Created():
			err = wb.br.TryStepUp()
		default:
			wb.b.SQL(`UPDATE web_sessions SET stepup_at = now()`)
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		reply(w, map[string]bool{"ok": true}, nil)
	})
	// One app request as the owner, in protojson.
	mux.HandleFunc("POST /broker/{id}/do", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err == nil && wb.app == nil {
			err = errors.New("make the owner first")
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		var raw json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&raw)
		req := &pb.Request{}
		if err := protojson.Unmarshal(raw, req); err != nil {
			reply(w, nil, err)
			return
		}
		res, err := askAgain(slowStart(), req, wb.app.Raw)
		if err != nil {
			reply(w, nil, err)
			return
		}
		b, _ := protojson.Marshal(res)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	})
	// Upload a file into a project as the owner, as the composer does: text, or a gradient PNG of w×h.
	mux.HandleFunc("POST /broker/{id}/upload", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err == nil && wb.br == nil {
			err = errors.New("make the owner first")
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		var in struct {
			Project string `json:"project"`
			Name    string `json:"name"`
			Text    string `json:"text"`
			W       int    `json:"w"`
			H       int    `json:"h"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		body := []byte(in.Text)
		if in.W > 0 && in.H > 0 {
			img := image.NewRGBA(image.Rect(0, 0, in.W, in.H))
			for x := range in.W {
				for y := range in.H {
					img.Set(x, y, color.RGBA{uint8(60 + x*120/in.W), uint8(70 + y*100/in.H), 140, 255})
				}
			}
			var b bytes.Buffer
			_ = png.Encode(&b, img)
			body = b.Bytes()
		}
		req, _ := http.NewRequest(http.MethodPost, wb.b.URL+"/v1/files/"+in.Project+"/upload?name="+url.QueryEscape(in.Name), bytes.NewReader(body))
		req.Header.Set("Origin", wb.b.URL)
		res, err := wb.br.HTTP.Do(req)
		if err != nil {
			reply(w, nil, err)
			return
		}
		defer func() { _ = res.Body.Close() }()
		out, _ := io.ReadAll(res.Body)
		if res.StatusCode != http.StatusOK {
			reply(w, nil, fmt.Errorf("upload: %d %s", res.StatusCode, out))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(out)
	})
	ws.pairRoute(mux)
	mux.HandleFunc("POST /broker/{id}/machine/{name}/scenario", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		if m == nil {
			reply(w, nil, fmt.Errorf("no machine %s", r.PathValue("name")))
			return
		}
		var in struct {
			Scenario string `json:"scenario"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		m.SetScenario(in.Scenario)
		reply(w, map[string]bool{"ok": true}, nil)
	})
	mux.HandleFunc("POST /broker/{id}/machine/{name}/touch", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		var in struct {
			File string `json:"file"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if m == nil || in.File == "" || strings.ContainsAny(in.File, "/\\") {
			reply(w, nil, fmt.Errorf("no machine %s or bad file", r.PathValue("name")))
			return
		}
		reply(w, map[string]bool{"ok": true}, os.WriteFile(filepath.Join(m.FakeDir, in.File), nil, 0o600))
	})
	mux.HandleFunc("GET /broker/{id}/machine/{name}/calls", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		if m == nil {
			reply(w, nil, fmt.Errorf("no machine %s", r.PathValue("name")))
			return
		}
		reply(w, map[string]string{"calls": m.Calls()}, nil)
	})
	mux.HandleFunc("POST /broker/{id}/coordinator", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		var in struct {
			Scenario string `json:"scenario"`
			// Keep leaves a coordinator that runs as it is: a project needs a computer, not a new scenario.
			Keep bool `json:"keep"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		switch {
		case wb.coord != nil && in.Keep, in.Keep && ws.canHost(wb):
		case wb.coord != nil:
			_ = os.WriteFile(wb.coord.Scenario, []byte(in.Scenario), 0o600)
		case wb.br == nil:
			reply(w, nil, errors.New("make the owner first"))
			return
		default:
			// The coordinator runs on a paired computer: the owner pairs it.
			wb.b.ActAs(wb.br)
			wb.coord = wb.b.StartCoordinator(in.Scenario)
			if wb.b.StepUpBy != nil {
				// No step-up is left behind for the test's own prompts.
				wb.b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
			}
		}
		reply(w, map[string]bool{"ok": true}, nil)
	})
	ws.powerRoutes(mux)
	ws.logRoutes(mux)
	ws.holdRoutes(mux)
	return mux
}
