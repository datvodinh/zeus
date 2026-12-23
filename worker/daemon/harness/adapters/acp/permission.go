package acp

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// request answers permission requests through the Inbox's rules; files and terminals stay on our side, so those
// requests are refused.
func (p *proc) request(id json.RawMessage, method string, params json.RawMessage) {
	if method != "session/request_permission" {
		p.c.Refuse(id, method+" is not supported here")
		return
	}
	var r struct {
		Tool    toolCall `json:"toolCall"`
		Options []struct {
			ID   string `json:"optionId"`
			Kind string `json:"kind"`
		} `json:"options"`
	}
	_ = json.Unmarshal(params, &r)
	pick := func(kinds ...string) map[string]any {
		for _, k := range kinds {
			for _, o := range r.Options {
				if o.Kind == k {
					return map[string]any{"outcome": map[string]any{"outcome": "selected", "optionId": o.ID}}
				}
			}
		}
		return map[string]any{"outcome": map[string]any{"outcome": "cancelled"}}
	}
	if p.noTools {
		p.c.Respond(id, pick("reject_once", "reject_always"))
		return
	}
	tc := p.m.merged(r.Tool)
	if tool, ok := agentTool(tc.Title); ok && strings.HasPrefix(tool, "computer_") {
		// The computer tools ask policy themselves when they act, with the label under the action read then.
		p.c.Respond(id, pick("allow_once", "allow_always"))
		return
	}
	allow := true
	if p.ask != nil {
		allow, _ = p.ask(context.Background(), approvalOf(tc))
	}
	if allow {
		p.c.Respond(id, pick("allow_once", "allow_always"))
	} else {
		p.c.Respond(id, pick("reject_once", "reject_always"))
	}
}

// approvalOf normalizes a tool call into an approval request.
func approvalOf(tc toolCall) *pb.Approval {
	in := map[string]any{}
	_ = json.Unmarshal(tc.RawInput, &in)
	str := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := in[k].(string); ok && v != "" {
				return v
			}
		}
		return ""
	}
	a := &pb.Approval{Why: tc.Title}
	switch tc.Kind {
	case "execute":
		a.Action, a.Detail = "shell", str("command", "cmd")
		a.Why = str("description")
		if a.Detail == "" {
			a.Detail = tc.Title
		}
	case "edit", "delete", "move":
		a.Action, a.Detail = "file_write", str("filePath", "file_path", "path")
		if a.Detail == "" && len(tc.Locations) > 0 {
			a.Detail = tc.Locations[0].Path
		}
	case "read", "search":
		a.Action, a.Detail = "file_read", str("filePath", "file_path", "path", "pattern")
	case "fetch":
		a.Action = "network"
		if u, err := url.Parse(str("url")); err == nil && u.Host != "" {
			a.Detail = u.Host
		} else {
			a.Detail = str("query")
		}
	default:
		a.Action, a.Detail = "capability", tc.Title+" "+string(tc.RawInput)
	}
	return a
}
