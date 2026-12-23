package workplace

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
	"example.com/app/worker/daemon/doors"
)

func (p *Place) scanner() checkpoint.Scanner {
	p.mu.Lock()
	defer p.mu.Unlock()
	return checkpoint.Scanner{Known: p.known}
}

func (p *Place) repoSrc() (string, string) {
	repo := p.a.Thread.GetNeeds().GetRepo()
	if repo == "" {
		return "", ""
	}
	return repo, p.src
}

// restore brings the thread's work from the computer it was on into dir. It returns why it could not, if it could not,
// and then dir is a new folder; an error is that there is none either.
func (p *Place) restore(dir string) (string, error) {
	repo, src := p.repoSrc()
	fail := func(why string) (string, error) {
		if src != "" {
			return why, checkpoint.Fresh(dir, src, p.a.Thread.Id)
		}
		return why, os.MkdirAll(dir, 0o700)
	}
	c, base, err := p.d.httpClient()
	if err != nil {
		return fail(err.Error())
	}
	res, err := c.Get(base + "/v1/checkpoints/" + p.id)
	if err != nil {
		return fail("the saved work could not be fetched")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fail(fmt.Sprintf("the saved work could not be fetched (%s)", strings.TrimSpace(string(b))))
	}
	if _, err := checkpoint.Restore(res.Body, dir, src, p.a.Thread.Id, p.a.Checkpoint.Id); err != nil {
		p.d.log.Warn("restore", "run", p.id, "repo", repo, "err", err)
		return fail("the saved work could not be unpacked: " + err.Error())
	}
	return "", nil
}

// SaveCheckpoint uploads the work folder at a turn end. One at a time; a turn that ends meanwhile is saved after it.
func (p *Place) SaveCheckpoint(ctx context.Context) {
	if p.cwd == "" || p.script() {
		return
	}
	p.ckMu.Lock()
	defer p.ckMu.Unlock()
	repo, _ := p.repoSrc()
	tmp, err := os.CreateTemp("", "ck-*.tgz")
	if err != nil {
		return
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	m, err := checkpoint.Save(p.cwd, p.a.Thread.Id, repo, p.scanner(), tmp)
	_ = tmp.Close()
	if err != nil {
		p.d.log.Warn("checkpoint", "run", p.id, "err", err)
		return
	}
	p.upload(ctx, tmp.Name(), m)
}

func (p *Place) upload(ctx context.Context, path string, m checkpoint.Meta) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	c, base, err := p.d.httpClient()
	if err != nil {
		return
	}
	mj, _ := json.Marshal(m)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, base+"/v1/checkpoints/"+p.id, f)
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("X-Checkpoint-Meta", base64.StdEncoding.EncodeToString(mj))
	res, err := c.Do(req)
	if err != nil {
		p.d.log.Warn("checkpoint upload", "run", p.id, "err", err)
		return
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		p.d.log.Warn("checkpoint upload", "run", p.id, "status", res.StatusCode)
	}
}

// PushBranch is for a checkpoint too big to carry, approved in the Inbox: the work goes to origin as a branch, through
// the doors, and the checkpoint only points at it.
func (p *Place) PushBranch(ctx context.Context, b *pb.RunPushBranch, d *doors.Doors) {
	p.ckMu.Lock()
	defer p.ckMu.Unlock()
	repo, _ := p.repoSrc()
	m, err := checkpoint.PushWIP(p.cwd, p.a.Thread.Id, b.Branch, pushEnv(d.Env(), d.Proxy()), p.scanner())
	if err != nil {
		p.d.log.Warn("push work branch", "run", p.id, "err", err)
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
		p.upload(ctx, tmp.Name(), m)
	}
}

// pushEnv is the agent's git environment for a push the daemon makes itself: through the agent's proxy, which takes it
// to the broker's gate.
func pushEnv(agent, proxy map[string]string) []string {
	env := []string{"http_proxy=" + proxy["http_proxy"]}
	for k, v := range agent {
		if strings.HasPrefix(k, "GIT_") {
			env = append(env, k+"="+v)
		}
	}
	return env
}
