// Package pushgate is the broker's gate for git pushes. A computer's git reads its repositories with a token that
// cannot push; its pushes come here instead, and pass only for the refs a permit names, with the GitHub App's
// write token, which never leaves the broker.
package pushgate

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// permitLife is how long a permit lets its computer push.
const permitLife = 5 * time.Minute

// drainMax is how much of a refused push is read before the refusal, so git reads the answer rather than a reset.
const drainMax = 512 << 20

// Permit is what the computer that holds a project lets one computer push: refs of one repository.
type Permit struct {
	Machine string
	Repo    string
	Refs    []string
	until   time.Time
}

// Service is one workspace's gate.
type Service struct {
	// Machine is the computer a request comes from, by its certificate: its id, or the status and why to refuse.
	Machine func(r *http.Request) (id string, code int, why string)
	// Token is the GitHub App's write token for repo.
	Token func(ctx context.Context, repo string) (string, error)
	// Web is where the App's repositories are served (https://github.com); "" when there is no App.
	Web func() string
	// Audit notes each push and each refusal.
	Audit  func(ctx context.Context, actor, action string, detail any)
	Client *http.Client

	mu      sync.Mutex
	permits map[string]Permit
}

// Issue keeps a permit for machine to push refs (full names, refs/heads/...) of repo and returns its token.
func (s *Service) Issue(machine, repo string, refs []string) string {
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	token := "push-permit:" + hex.EncodeToString(raw)
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.permits == nil {
		s.permits = map[string]Permit{}
	}
	for k, p := range s.permits {
		if now.After(p.until) {
			delete(s.permits, k)
		}
	}
	s.permits[token] = Permit{Machine: machine, Repo: strings.ToLower(repo), Refs: slices.Clone(refs), until: now.Add(permitLife)}
	return token
}

// permit is the live permit token names for machine to push to repo.
func (s *Service) permit(token, machine, repo string) (Permit, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.permits[token]
	if !ok || machine == "" || p.Machine != machine || p.Repo != repo || time.Now().After(p.until) {
		return Permit{}, false
	}
	return p, true
}

// refused are the refs of cmds the permit does not name: any one refuses the whole push.
func (p Permit) refused(cmds []command) []string {
	var out []string
	for _, c := range cmds {
		if !slices.Contains(p.Refs, c.Ref) {
			out = append(out, c.Ref)
		}
	}
	return out
}

// Routes is the gate on the daemon listener, by pattern.
func (s *Service) Routes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /v1/push/{owner}/{name}/info/refs":         s.refs,
		"POST /v1/push/{owner}/{name}/git-receive-pack": s.receive,
	}
}

func (s *Service) audit(ctx context.Context, machine, action string, detail map[string]any) {
	if s.Audit != nil {
		s.Audit(ctx, "machine:"+machine, action, detail)
	}
}

// admit is the permit a request carries, checked against the computer that sent it and the repository it names.
func (s *Service) admit(w http.ResponseWriter, r *http.Request) (Permit, bool) {
	machine, code, why := s.Machine(r)
	if code != 0 {
		http.Error(w, why, code)
		return Permit{}, false
	}
	repo := strings.ToLower(r.PathValue("owner") + "/" + r.PathValue("name"))
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	p, ok := s.permit(token, machine, repo)
	if !ok {
		s.audit(r.Context(), machine, "git.push_refused", map[string]any{"repo": repo, "why": "no permit"})
		http.Error(w, "no permit to push to "+repo+" from this computer", http.StatusForbidden)
		return Permit{}, false
	}
	return p, true
}

// refs is the first step of a push: the refs the repository has, which git compares with what it sends.
func (s *Service) refs(w http.ResponseWriter, r *http.Request) {
	p, ok := s.admit(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("service") != "git-receive-pack" {
		http.Error(w, "the gate only takes pushes: fetch from the repository itself", http.StatusForbidden)
		return
	}
	s.forward(w, r, p.Repo, "/info/refs?service=git-receive-pack", nil)
}

// receive is the push itself: it passes when every ref it updates is one the permit names, and is refused whole
// otherwise, each ref with why, as GitHub would refuse a protected branch.
func (s *Service) receive(w http.ResponseWriter, r *http.Request) {
	p, ok := s.admit(w, r)
	if !ok {
		return
	}
	body := io.Reader(r.Body)
	if r.Header.Get("Content-Encoding") == "gzip" {
		zr, err := gzip.NewReader(r.Body)
		if err != nil {
			http.Error(w, "the push does not unzip", http.StatusBadRequest)
			return
		}
		defer func() { _ = zr.Close() }()
		body = zr
	}
	br := bufio.NewReaderSize(body, 64<<10)
	cmds, caps, read, err := readCommands(br)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if refused := p.refused(cmds); len(refused) > 0 {
		s.refuse(w, r, p, cmds, caps, refused, br)
		return
	}
	var refs []string
	for _, c := range cmds {
		refs = append(refs, c.Ref)
	}
	s.audit(r.Context(), p.Machine, "git.push", map[string]any{"repo": p.Repo, "refs": refs})
	s.forward(w, r, p.Repo, "/git-receive-pack", io.MultiReader(bytes.NewReader(read), br))
}

func (s *Service) refuse(w http.ResponseWriter, r *http.Request, p Permit, cmds []command, caps, refused []string, rest io.Reader) {
	_, _ = io.Copy(io.Discard, io.LimitReader(rest, drainMax))
	s.audit(r.Context(), p.Machine, "git.push_refused", map[string]any{"repo": p.Repo, "refs": refused})
	var mine []string
	for _, ref := range p.Refs {
		mine = append(mine, strings.TrimPrefix(ref, "refs/heads/"))
	}
	own := "pushes go only to " + strings.Join(mine, ", ")
	why := func(c command) string {
		if slices.Contains(refused, c.Ref) {
			return own
		}
		return "not pushed: the push also names a branch that is not this thread's"
	}
	if !slices.Contains(caps, "report-status") && !slices.Contains(caps, "report-status-v2") {
		http.Error(w, "refused: "+own, http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(report(caps, cmds, why))
}

// forward sends the request on to the repository on GitHub with the App's write token, and its answer back.
func (s *Service) forward(w http.ResponseWriter, r *http.Request, repo, tail string, body io.Reader) {
	web := ""
	if s.Web != nil {
		web = strings.TrimRight(s.Web(), "/")
	}
	if web == "" {
		http.Error(w, "the broker has no GitHub App", http.StatusServiceUnavailable)
		return
	}
	token, err := s.Token(r.Context(), repo)
	if err != nil {
		http.Error(w, "the GitHub App cannot push to "+repo+": "+err.Error(), http.StatusBadGateway)
		return
	}
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	out, err := http.NewRequestWithContext(r.Context(), method, web+"/"+repo+".git"+tail, body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if body != nil && r.Header.Get("Content-Encoding") == "" {
		out.ContentLength = r.ContentLength
	}
	for _, h := range []string{"Content-Type", "Accept", "Git-Protocol", "User-Agent"} {
		if v := r.Header.Get(h); v != "" {
			out.Header.Set(h, v)
		}
	}
	out.SetBasicAuth("x-access-token", token)
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(out)
	if err != nil {
		http.Error(w, "GitHub cannot be reached: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = res.Body.Close() }()
	for _, h := range []string{"Content-Type", "Cache-Control", "Expires", "Pragma"} {
		if v := res.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(res.StatusCode)
	flush := http.NewResponseController(w)
	buf := make([]byte, 32<<10)
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			_ = flush.Flush()
		}
		if err != nil {
			return
		}
	}
}
