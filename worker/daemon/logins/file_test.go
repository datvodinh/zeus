package logins

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestClaimsReadsAJWTPayloadAndNothingElse(t *testing.T) {
	t.Parallel()
	payload := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	cases := []struct {
		name, tok string
		wantEmail string
		wantNil   bool
	}{
		{name: "three parts", tok: "h." + payload(`{"email":"a@b.c"}`) + ".s", wantEmail: "a@b.c"},
		{name: "two parts", tok: "h." + payload(`{"email":"a@b.c"}`), wantEmail: "a@b.c"},
		{name: "padded payload", tok: "h." + base64.URLEncoding.EncodeToString([]byte(`{"email":"ab@b.c"}`)) + ".s", wantEmail: "ab@b.c"},
		{name: "empty", tok: "", wantNil: true},
		{name: "one part", tok: "opaque-api-key", wantNil: true},
		{name: "not base64", tok: "h.***.s", wantNil: true},
		{name: "not JSON", tok: "h." + payload("hello") + ".s", wantNil: true},
		{name: "a JSON list", tok: "h." + payload(`[1,2]`) + ".s", wantNil: true},
		{name: "truncated JSON", tok: "h." + payload(`{"email":"a@b`) + ".s", wantNil: true},
		{name: "oversized junk", tok: "h." + strings.Repeat("A", 4<<20) + ".s", wantNil: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := claims(c.tok)
			if c.wantNil {
				if got != nil {
					t.Fatalf("claims = %v, want none", got)
				}
				return
			}
			if str(got, "email") != c.wantEmail {
				t.Fatalf("email = %q, want %q", str(got, "email"), c.wantEmail)
			}
		})
	}
}

func TestExpOfReadsOnlyAPositiveNumber(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		c    map[string]any
		want time.Time
	}{
		{"a number", map[string]any{"exp": float64(1900000000)}, time.Unix(1900000000, 0)},
		{"zero", map[string]any{"exp": float64(0)}, time.Time{}},
		{"negative", map[string]any{"exp": float64(-5)}, time.Time{}},
		{"a string", map[string]any{"exp": "1900000000"}, time.Time{}},
		{"missing", map[string]any{}, time.Time{}},
		{"no claims", nil, time.Time{}},
	}
	for _, c := range cases {
		if got := expOf(c.c); !got.Equal(c.want) {
			t.Errorf("%s: expOf = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestReadLoginFileCodexTakesAccountPlanAndExpiryFromTheTokens(t *testing.T) {
	t.Parallel()
	id := jwt(t, map[string]any{"email": "dev@example.com", "https://api.openai.com/auth": map[string]any{"chatgpt_plan_type": "pro", "chatgpt_account_id": "acc-claim"}})
	access := jwt(t, map[string]any{"exp": 1900000000})
	file := func(accountID string) string {
		b, _ := json.Marshal(map[string]any{"tokens": map[string]any{"id_token": id, "access_token": access, "account_id": accountID}})
		return string(b)
	}
	li := readLoginFile("codex", file("acc-file"))
	if li.Account != "dev@example.com" || li.Plan != "pro" || li.Access != access || li.AccountID != "acc-file" || !li.Expires.Equal(time.Unix(1900000000, 0)) {
		t.Fatalf("read %+v", li)
	}
	if li := readLoginFile("codex", file("")); li.AccountID != "acc-claim" {
		t.Fatalf("with no account_id in the file the id token's is used, got %q", li.AccountID)
	}
}

func TestReadLoginFileCodexWithOpaqueTokensKeepsOnlyTheToken(t *testing.T) {
	t.Parallel()
	li := readLoginFile("codex", `{"tokens":{"id_token":"not-a-jwt","access_token":"opaque"}}`)
	if li.Access != "opaque" || li.Account != "" || li.Plan != "" || !li.Expires.IsZero() {
		t.Fatalf("read %+v", li)
	}
}

func TestReadLoginFileOpenCodeAndGrokReadTheProviderEntry(t *testing.T) {
	t.Parallel()
	tok := jwt(t, map[string]any{"email": "dev@example.com", "exp": 1900000000})
	cases := []struct {
		name, harness, file string
		want                loginInfo
	}{
		{
			name: "opencode: the entry's expires (ms) wins over the token's", harness: "opencode",
			file: `{"openai":{"type":"oauth","access":"` + tok + `","expires":1800000000000,"accountId":"acc-1"}}`,
			want: loginInfo{Account: "dev@example.com", Expires: time.UnixMilli(1800000000000), AccountID: "acc-1"},
		},
		{
			name: "grok: key is the token", harness: "grok-build",
			file: `{"xai":{"key":"` + tok + `","refresh_token":"r"}}`,
			want: loginInfo{Account: "dev@example.com", Expires: time.Unix(1900000000, 0)},
		},
		{
			name: "an opaque key: the entry's own email", harness: "grok-build",
			file: `{"xai":{"key":"xai-opaque","email":"me@example.com"}}`,
			want: loginInfo{Account: "me@example.com"},
		},
		{
			name: "access_token is read too", harness: "opencode",
			file: `{"p":{"access_token":"` + tok + `"}}`,
			want: loginInfo{Account: "dev@example.com", Expires: time.Unix(1900000000, 0)},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := readLoginFile(c.harness, c.file)
			if got.Account != c.want.Account || !got.Expires.Equal(c.want.Expires) || got.AccountID != c.want.AccountID || got.Plan != "" {
				t.Fatalf("read %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestReadLoginFileGivesNothingForAFileItCannotRead(t *testing.T) {
	t.Parallel()
	whole := `{"tokens":{"id_token":"a.b.c","access_token":"tok","account_id":"acc"}}`
	files := map[string]string{
		"empty":              "",
		"not JSON":           "hello",
		"truncated":          whole[:len(whole)/2],
		"a list":             `[1,2,3]`,
		"wrong types":        `{"tokens":"none"}`,
		"provider not a map": `{"openai":"oauth"}`,
		"oversized":          `{"tokens":{"access_token":"` + strings.Repeat("x", 8<<20),
	}
	for name, file := range files {
		for _, h := range []string{"codex", "opencode", "grok-build"} {
			if got := readLoginFile(h, file); got != (loginInfo{}) {
				t.Errorf("%s as %s: read %+v, want nothing", name, h, got)
			}
		}
	}
}

func TestReadLoginFileOfAnUnknownHarnessIsEmpty(t *testing.T) {
	t.Parallel()
	if got := readLoginFile("claude-code", `{"tokens":{"access_token":"tok"}}`); got != (loginInfo{}) {
		t.Fatalf("read %+v", got)
	}
}
