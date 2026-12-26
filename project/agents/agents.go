// Package agents is your agents: one per harness, with its model, limits and dev allowances.
package agents

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/policy"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/settings"
	pb "example.com/app/shared/gen/protocolv1"
)

// Host is what agents needs from the rest of the broker.
type Host interface {
	Audit(ctx context.Context, actor, action string, detail any)
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
}

type Service struct {
	pool *pgxpool.Pool
	q    *store.Queries
	host Host
}

func New(pool *pgxpool.Pool, q *store.Queries, host Host) *Service {
	return &Service{pool: pool, q: q, host: host}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

var (
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	jsonOut = protojson.MarshalOptions{}
)

// KnownHarnesses are the harnesses an agent can be.
var KnownHarnesses = []string{"claude-code", "codex", "opencode", "computer-use", "gemini-cli", "grok-build"}

func (s *Service) List(ctx context.Context) []*pb.Agent {
	var raw []json.RawMessage
	if b, err := s.q.GetSetting(ctx, settings.Agents); err == nil {
		_ = json.Unmarshal(b, &raw)
	}
	return parsed(raw)
}

func parsed(raw []json.RawMessage) []*pb.Agent {
	out := make([]*pb.Agent, 0, len(raw))
	for _, r := range raw {
		a := &pb.Agent{}
		if jsonIn.Unmarshal(r, a) == nil {
			out = append(out, a)
		}
	}
	return out
}

// change keeps what fn makes of your agents.
func (s *Service) change(ctx context.Context, fn func(as []*pb.Agent) ([]*pb.Agent, error)) error {
	return settings.Change(ctx, s.pool, settings.Agents, func(raw []json.RawMessage) ([]json.RawMessage, error) {
		as, err := fn(parsed(raw))
		if err != nil {
			return nil, err
		}
		out := make([]json.RawMessage, len(as))
		for i, a := range as {
			if out[i], err = jsonOut.Marshal(a); err != nil {
				return nil, err
			}
		}
		return out, nil
	})
}

func (s *Service) Set(ctx context.Context, who who.Identity, a *pb.Agent) (*pb.Agent, error) {
	if a == nil || !slices.Contains(KnownHarnesses, a.Harness) {
		return nil, bad("pick a harness")
	}
	if a.MaxParallel <= 0 {
		a.MaxParallel = 2
	}
	err := s.change(ctx, func(as []*pb.Agent) ([]*pb.Agent, error) {
		i := slices.IndexFunc(as, func(x *pb.Agent) bool {
			return x.Id == a.Id || a.Id == "" && x.Harness == a.Harness
		})
		switch {
		case i >= 0:
			a.Id = as[i].Id
			as[i] = a
		case a.Id == "":
			a.Id = ids.New("ag")
			as = append(as, a)
		default:
			return nil, wire.Errf("not_found", "no such agent")
		}
		return as, nil
	})
	if err != nil {
		return nil, err
	}
	s.host.Audit(ctx, who.UserID, "agent.set", map[string]string{"id": a.Id, "harness": a.Harness})
	go s.host.ReplacePaused(context.WithoutCancel(ctx))
	return a, nil
}

func (s *Service) Delete(ctx context.Context, who who.Identity, id string) error {
	err := s.change(ctx, func(as []*pb.Agent) ([]*pb.Agent, error) {
		return slices.DeleteFunc(as, func(x *pb.Agent) bool { return x.Id == id }), nil
	})
	if err == nil {
		s.host.Audit(ctx, who.UserID, "agent.delete", map[string]string{"id": id})
	}
	return err
}

// agentFor returns the configured agent for a harness, if any.
func For(as []*pb.Agent, harness string) *pb.Agent {
	for _, a := range as {
		if a.Harness == harness {
			return a
		}
	}
	return nil
}

// Command globs behind the agent toggles "Run tests and linters", "Edit files, open PRs", "Install packages".
const (
	testCmds    = "npm test*|npm run test*|npm run lint*|pnpm test*|pnpm run test*|pnpm lint*|pnpm run lint*|yarn test*|go test *|go vet *|golangci-lint *|cargo test*|cargo clippy*|cargo nextest*|pytest*|uv run pytest*|ruff *|make test*|make lint*|eslint *|biome *|tsc*|mise run *test*|mise run *lint*|mise run *check*"
	prCmds      = "git add *|git commit *|git checkout -b *|git switch -c *|gh pr create*|gh pr view*|git push -u origin *|git push origin *"
	packageCmds = "npm install*|npm i *|npm ci*|pnpm install*|pnpm add *|yarn add *|pip install *|uv add *|uv sync*|cargo add *|cargo fetch*|go get *|go mod download*|brew install *|apt-get install *|apt install *"
)

// agentRules turns each agent's toggles into allow rules scoped to its harness.
func Rules(as []*pb.Agent) []policy.Rule {
	var out []policy.Rule
	for _, a := range as {
		h := []string{a.Harness}
		if a.AutoTests {
			out = append(out, policy.Rule{Effect: policy.Allow, Action: []string{"shell"}, Cmd: testCmds, Harness: h, Note: "agent: tests and linters"})
		}
		if a.AutoEdits {
			out = append(out,
				policy.Rule{Effect: policy.Allow, Action: []string{"file_write"}, Harness: h, Note: "agent: edit files"},
				policy.Rule{Effect: policy.Allow, Action: []string{"shell", "push"}, Cmd: prCmds, Harness: h, Note: "agent: open PRs"})
		}
		if a.AutoPackages {
			out = append(out, policy.Rule{Effect: policy.Allow, Action: []string{"shell"}, Cmd: packageCmds, Harness: h, Note: "agent: install packages"})
		}
	}
	return out
}

// Usable is what placement may start on a machine: what it has, narrowed by what you allowed there and by
// each agent's "Runs on" list.
func Usable(m store.Machine, has []string, as []*pb.Agent) []string {
	var out []string
	for _, h := range has {
		// Scripts are the daemon's own runner, not an agent you switch on.
		if h == "script" {
			out = append(out, h)
			continue
		}
		if len(m.Allowed) > 0 && !slices.Contains(m.Allowed, h) {
			continue
		}
		if a := For(as, h); a != nil && len(a.Machines) > 0 && !slices.Contains(a.Machines, m.Name) {
			continue
		}
		out = append(out, h)
	}
	return out
}
