package logins

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// loginInfo is what the broker reads from a login file a CLI wrote: who, which plan, when the access token ends, and
// for Codex the token itself (runs get only that part).
type loginInfo struct {
	Account, Plan string
	Expires       time.Time
	Access        string
	AccountID     string
}

// claims decodes a JWT's payload without checking it: the file came from the CLI over the machine's own socket.
func claims(tok string) map[string]any {
	parts := strings.Split(tok, ".")
	if len(parts) < 2 {
		return nil
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil
	}
	var c map[string]any
	if json.Unmarshal(b, &c) != nil {
		return nil
	}
	return c
}

func expOf(c map[string]any) time.Time {
	if f, ok := c["exp"].(float64); ok && f > 0 {
		return time.Unix(int64(f), 0)
	}
	return time.Time{}
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

// readLoginFile reads the file each CLI keeps its sign-in in: Codex auth.json (tokens with OpenAI's claims),
// OpenCode auth.json (per provider: access, expires, accountId), Grok auth.json (per provider: key, expires).
func readLoginFile(harness, file string) loginInfo {
	var li loginInfo
	switch harness {
	case "codex":
		var a struct {
			Tokens struct {
				ID        string `json:"id_token"`
				Access    string `json:"access_token"`
				AccountID string `json:"account_id"`
			} `json:"tokens"`
		}
		if json.Unmarshal([]byte(file), &a) != nil {
			return li
		}
		li.Access, li.AccountID = a.Tokens.Access, a.Tokens.AccountID
		id := claims(a.Tokens.ID)
		li.Account = str(id, "email")
		if auth, ok := id["https://api.openai.com/auth"].(map[string]any); ok {
			li.Plan = str(auth, "chatgpt_plan_type")
			if li.AccountID == "" {
				li.AccountID = str(auth, "chatgpt_account_id")
			}
		}
		li.Expires = expOf(claims(a.Tokens.Access))
	case "opencode", "grok-build":
		var a map[string]map[string]any
		if json.Unmarshal([]byte(file), &a) != nil {
			return li
		}
		for _, p := range a {
			for _, k := range []string{"access", "key", "access_token"} {
				if t := str(p, k); t != "" {
					if c := claims(t); c != nil {
						li.Expires = expOf(c)
						li.Account = str(c, "email")
					}
				}
			}
			if e, ok := p["expires"].(float64); ok && e > 0 {
				li.Expires = time.UnixMilli(int64(e))
			}
			if li.Account == "" {
				li.Account = str(p, "email")
			}
			if li.AccountID == "" {
				li.AccountID = str(p, "accountId")
			}
		}
	}
	return li
}
