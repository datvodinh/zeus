package policy

import (
	"fmt"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"
)

// File is a project's policy as .zeus/policy.yaml holds it: the agent mode, Settings > Network and the saved
// "always allow" rules that apply to the project.
type File struct {
	Mode    string
	Network Network
	Rules   []Rule
}

type yamlFile struct {
	Mode    string      `yaml:"mode"`
	Network yamlNetwork `yaml:"network"`
	Rules   []yamlRule  `yaml:"rules,omitempty"`
}

type yamlNetwork struct {
	OnlyListedHosts bool     `yaml:"only_listed_hosts"`
	Blocked         []string `yaml:"blocked,omitempty"`
}

type yamlRule struct {
	Effect  Effect   `yaml:"effect"`
	Action  []string `yaml:"action,omitempty"`
	Cmd     string   `yaml:"cmd,omitempty"`
	Except  string   `yaml:"except,omitempty"`
	Harness []string `yaml:"harness,omitempty"`
	Expires string   `yaml:"expires,omitempty"`
	Note    string   `yaml:"note,omitempty"`
	ID      string   `yaml:"id,omitempty"`
	By      string   `yaml:"by,omitempty"`
}

const fileHead = "# The project's policy: what agents may do without asking. Settings write it; a pull request that\n" +
	"# changes it waits for a person in the Inbox, and a change pushed any other way is put back.\n"

// Render is the file's text. The same policy always renders the same bytes.
func (f File) Render() []byte {
	y := yamlFile{Mode: Mode(f.Mode), Network: yamlNetwork{OnlyListedHosts: f.Network.ListedOnly, Blocked: f.Network.Blocked}}
	for _, r := range f.Rules {
		yr := yamlRule{Effect: r.Effect, Action: r.Action, Cmd: r.Cmd, Except: r.Except, Harness: r.Harness, Note: r.Note, ID: r.ID, By: r.CreatedBy}
		if r.ExpiresMs > 0 {
			yr.Expires = time.UnixMilli(r.ExpiresMs).UTC().Format(time.RFC3339)
		}
		y.Rules = append(y.Rules, yr)
	}
	b, _ := yaml.Marshal(y)
	return append([]byte(fileHead), b...)
}

// ParseFile reads a policy file. A file cannot mark a rule firm or always blocked, so the short list and the
// destructive commands stay as they are whatever it says.
func ParseFile(body []byte) (File, error) {
	var y yamlFile
	if err := yaml.Unmarshal(body, &y); err != nil {
		return File{}, err
	}
	f := File{Mode: Mode(y.Mode), Network: Network{ListedOnly: y.Network.OnlyListedHosts, Blocked: y.Network.Blocked}}
	for _, yr := range y.Rules {
		if !slices.Contains([]Effect{Allow, Ask, Deny}, yr.Effect) {
			return File{}, fmt.Errorf("rule effect %q is not allow, ask or deny", yr.Effect)
		}
		r := Rule{Effect: yr.Effect, Action: yr.Action, Cmd: yr.Cmd, Except: yr.Except, Harness: yr.Harness, Note: yr.Note, ID: yr.ID, CreatedBy: yr.By}
		if yr.Expires != "" {
			t, err := time.Parse(time.RFC3339, yr.Expires)
			if err != nil {
				return File{}, fmt.Errorf("rule expires: %w", err)
			}
			r.ExpiresMs = t.UnixMilli()
		}
		f.Rules = append(f.Rules, r)
	}
	return f, nil
}

// ForFile is the rules a policy file decides with, before the agents' own allowances.
func ForFile(f File) []Rule {
	return append(ForMode(f.Mode, f.Network), f.Rules...)
}
