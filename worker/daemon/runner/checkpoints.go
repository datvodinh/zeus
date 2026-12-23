package runner

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
)

func (r *run) scanner() checkpoint.Scanner {
	r.mu.Lock()
	defer r.mu.Unlock()
	return checkpoint.Scanner{Known: r.known}
}

func (r *run) repoSrc() (string, string) {
	repo := r.a.Thread.GetNeeds().GetRepo()
	if repo == "" {
		return "", ""
	}
	return repo, r.src
}

// restore brings the thread's work from the computer it was on into dir. It returns why it could not, if it could not,
// and then dir is a new folder; an error is that there is none either.
func (r *run) restore(dir string) (string, error) {
	repo, src := r.repoSrc()
	fail := func(why string) (string, error) {
		if src != "" {
			return why, checkpoint.Fresh(dir, src, r.a.Thread.Id)
		}
		return why, os.MkdirAll(dir, 0o700)
	}
	c, base, err := r.d.httpClient()
	if err != nil {
		return fail(err.Error())
	}
	res, err := c.Get(base + "/v1/checkpoints/" + r.id)
	if err != nil {
		return fail("the saved work could not be fetched")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fail(fmt.Sprintf("the saved work could not be fetched (%s)", strings.TrimSpace(string(b))))
	}
	if _, err := checkpoint.Restore(res.Body, dir, src, r.a.Thread.Id, r.a.Checkpoint.Id); err != nil {
		r.d.log.Warn("restore", "run", r.id, "repo", repo, "err", err)
		return fail("the saved work could not be unpacked: " + err.Error())
	}
	return "", nil
}

// saveCheckpoint uploads the work folder at a turn end. One at a time per run; a turn that ends meanwhile is saved
// after it.
func (r *run) saveCheckpoint(ctx context.Context) {
	if r.cwd == "" || r.a.Run.Harness == "script" {
		return
	}
	r.ckMu.Lock()
	defer r.ckMu.Unlock()
	repo, _ := r.repoSrc()
	tmp, err := os.CreateTemp("", "ck-*.tgz")
	if err != nil {
		return
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	m, err := checkpoint.Save(r.cwd, r.a.Thread.Id, repo, r.scanner(), tmp)
	_ = tmp.Close()
	if err != nil {
		r.d.log.Warn("checkpoint", "run", r.id, "err", err)
		return
	}
	r.upload(ctx, tmp.Name(), m)
}

func (r *run) upload(ctx context.Context, path string, m checkpoint.Meta) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	c, base, err := r.d.httpClient()
	if err != nil {
		return
	}
	mj, _ := json.Marshal(m)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, base+"/v1/checkpoints/"+r.id, f)
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("X-Checkpoint-Meta", base64.StdEncoding.EncodeToString(mj))
	res, err := c.Do(req)
	if err != nil {
		r.d.log.Warn("checkpoint upload", "run", r.id, "err", err)
		return
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		r.d.log.Warn("checkpoint upload", "run", r.id, "status", res.StatusCode)
	}
}

// pushBranch: a checkpoint too big to carry, approved in the Inbox: the work goes to origin as a branch and the
// checkpoint only points at it.
func (r *run) pushBranch(ctx context.Context, b *pb.RunPushBranch) {
	r.ckMu.Lock()
	defer r.ckMu.Unlock()
	repo, _ := r.repoSrc()
	m, err := checkpoint.PushWIP(r.cwd, r.a.Thread.Id, b.Branch, r.pushEnv(), r.scanner())
	if err != nil {
		r.d.log.Warn("push work branch", "run", r.id, "err", err)
		return
	}
	m.Repo = repo
	tmp, err := os.CreateTemp("", "ck-*.tgz")
	if err != nil {
		return
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	err = checkpoint.Pushed(m, tmp)
	_ = tmp.Close()
	if err == nil {
		r.upload(ctx, tmp.Name(), m)
	}
}

// pushEnv is the run's git environment for a push the daemon makes itself: through the run's egress proxy, which
// takes it to the broker's gate.
func (r *run) pushEnv() []string {
	env := r.gitEnv()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.doors != nil {
		env = append(env, "http_proxy="+r.doors.Proxy()["http_proxy"])
	}
	return env
}

func (r *run) gitEnv() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for k, v := range r.env {
		if strings.HasPrefix(k, "GIT_") {
			out = append(out, k+"="+v)
		}
	}
	return out
}
