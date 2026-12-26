package acp

import (
	"context"
	"os"
	"slices"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

var _ harness.Lister = Adapter{}

// session is a new session as an agent reports it. Its models are in a field of their own, or among its options with a
// newer agent.
type session struct {
	ID      string       `json:"sessionId"`
	Models  *sessModels  `json:"models"`
	Options []sessOption `json:"configOptions"`
}

type sessModels struct {
	Current   string      `json:"currentModelId"`
	Available []sessModel `json:"availableModels"`
}

type sessModel struct {
	ID          string `json:"modelId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type sessOption struct {
	ID       string       `json:"id"`
	Category string       `json:"category"`
	Current  any          `json:"currentValue"`
	Choices  []sessChoice `json:"options"`
}

// sessChoice is a value of an option, or a group of them.
type sessChoice struct {
	Value       string       `json:"value"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Choices     []sessChoice `json:"options"`
}

// models is nil when the agent lists none.
func (s *session) models() *sessModels {
	if s.Models != nil {
		return s.Models
	}
	i := slices.IndexFunc(s.Options, func(o sessOption) bool { return o.Category == "model" || o.Category == "" && o.ID == "model" })
	if i < 0 {
		return nil
	}
	m := &sessModels{}
	m.Current, _ = s.Options[i].Current.(string)
	m.add(s.Options[i].Choices)
	return m
}

func (m *sessModels) add(cs []sessChoice) {
	for _, c := range cs {
		if len(c.Choices) > 0 {
			m.add(c.Choices)
			continue
		}
		m.Available = append(m.Available, sessModel{ID: c.Value, Name: c.Name, Description: c.Description})
	}
}

// efforts are the suffixes an agent lists as variants of one model ("openai/gpt-x/high", "… (high)").
var efforts = map[string]bool{"none": true, "minimal": true, "low": true, "medium": true, "high": true, "xhigh": true, "max": true, "ultra": true}

// Models opens a session signed in as a run is and reads the models it reports. Variants that only add an effort
// ("provider/model/high") fold into the model's efforts.
func (a Adapter) Models(ctx context.Context, s harness.Spec) ([]*pb.ModelInfo, string, error) {
	if s.Cwd == "" {
		dir, err := os.MkdirTemp("", "acp-models-")
		if err != nil {
			return nil, "", err
		}
		defer func() { _ = os.RemoveAll(dir) }()
		s.Cwd = dir
	}
	s.MCP, s.Resume = nil, ""
	p, _, err := a.open(ctx, s)
	if err != nil {
		return nil, "", err
	}
	go func() {
		for range p.items {
		}
	}()
	defer p.Kill()
	if p.listed == nil {
		return nil, p.agent.Version, nil
	}
	var out []*pb.ModelInfo
	byID := map[string]*pb.ModelInfo{}
	for _, m := range p.listed.Available {
		if m.ID == "" {
			continue
		}
		if i := strings.LastIndex(m.ID, "/"); i > 0 && efforts[m.ID[i+1:]] {
			if base := byID[m.ID[:i]]; base != nil {
				base.Efforts = append(base.Efforts, m.ID[i+1:])
				if m.ID == p.listed.Current {
					base.IsDefault, base.DefaultEffort = true, m.ID[i+1:]
				}
				continue
			}
		}
		provider, name := providerName(a.a.Name, m.ID, m.Name)
		info := &pb.ModelInfo{Id: m.ID, Name: name, Description: m.Description, Provider: provider, IsDefault: m.ID == p.listed.Current}
		byID[m.ID] = info
		out = append(out, info)
	}
	return out, p.agent.Version, nil
}

// providerName splits "OpenAI/GPT-5" into its maker and model name; ids without a maker take the agent's own.
func providerName(agent, id, name string) (string, string) {
	if name == "" {
		name = id
	}
	if p, n, ok := strings.Cut(name, "/"); ok && n != "" {
		return p, n
	}
	if p, _, ok := strings.Cut(id, "/"); ok {
		return p, name
	}
	switch agent {
	case "gemini-cli":
		return "Google", name
	case "grok-build":
		return "xAI", name
	}
	return "", name
}
