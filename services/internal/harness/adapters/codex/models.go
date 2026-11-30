package codex

import (
	"context"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/harness"
)

var _ harness.Lister = Adapter{}

// Models reads model/list from the app-server, signed in as a run is: the ChatGPT sign-in in HomeDir, or the
// leased API key. The list is the account's, so a signed-out home lists only what the CLI ships with.
func (a Adapter) Models(ctx context.Context, s harness.Spec) ([]*pb.ModelInfo, string, error) {
	var ua string
	srv, err := launchWith(ctx, s.Binary, s.HomeDir, s.Sandbox, s.Env, nil, nil, s.ChatGPT != nil)
	if err != nil {
		return nil, "", err
	}
	defer srv.kill()
	ua = srv.userAgent
	cctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if s.ChatGPT != nil {
		if err := srv.c.Call(cctx, "account/login/start", tokensLogin(s.ChatGPT), nil); err != nil {
			return nil, "", srv.why(err)
		}
	} else if key := s.Env[KeyEnv]; key != "" {
		if err := srv.c.Call(cctx, "account/login/start", map[string]any{"type": "apiKey", "apiKey": key}, nil); err != nil {
			return nil, "", srv.why(err)
		}
	}
	type effort struct {
		Effort string `json:"reasoningEffort"`
	}
	type model struct {
		ID            string   `json:"id"`
		Model         string   `json:"model"`
		DisplayName   string   `json:"displayName"`
		Description   string   `json:"description"`
		Hidden        bool     `json:"hidden"`
		IsDefault     bool     `json:"isDefault"`
		Efforts       []effort `json:"supportedReasoningEfforts"`
		DefaultEffort string   `json:"defaultReasoningEffort"`
	}
	var out []*pb.ModelInfo
	cursor := ""
	for range 20 {
		params := map[string]any{}
		if cursor != "" {
			params["cursor"] = cursor
		}
		var res struct {
			Data       []model `json:"data"`
			NextCursor *string `json:"nextCursor"`
		}
		if err := srv.c.Call(cctx, "model/list", params, &res); err != nil {
			return nil, "", srv.why(err)
		}
		for _, m := range res.Data {
			id := m.ID
			if id == "" {
				id = m.Model
			}
			if id == "" {
				continue
			}
			name := m.DisplayName
			if name == "" {
				name = id
			}
			info := &pb.ModelInfo{
				Id: id, Name: name, Description: m.Description, Provider: "OpenAI", IsDefault: m.IsDefault,
				Hidden: m.Hidden, DefaultEffort: m.DefaultEffort,
			}
			for _, e := range m.Efforts {
				if e.Effort != "" {
					info.Efforts = append(info.Efforts, e.Effort)
				}
			}
			out = append(out, info)
		}
		if res.NextCursor == nil || *res.NextCursor == "" {
			break
		}
		cursor = *res.NextCursor
	}
	return out, versionOf(ua), nil
}

// versionOf reads the CLI version from the app-server's user agent ("daemon/0.166.0 (Ubuntu …) …").
func versionOf(ua string) string {
	first, _, _ := strings.Cut(ua, " ")
	if _, v, ok := strings.Cut(first, "/"); ok {
		return v
	}
	return ""
}
