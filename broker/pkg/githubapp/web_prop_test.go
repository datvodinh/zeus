package githubapp

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Whatever the owner types for the App's name and organization, the broker makes a link exactly when GitHub would
// take both, and a refused request leaves no link waiting.
func TestBeginMakesALinkExactlyForNamesGitHubTakes(t *testing.T) {
	a := newApp(t, "")
	a.serve()
	rapid.Check(t, func(rt *rapid.T) {
		_ = os.Remove(filepath.Join(a.cfg.DataDir, linkFile))
		org := rapid.OneOf(rapid.String(), rapid.StringMatching(`[A-Za-z0-9][A-Za-z0-9-]{0,38}`)).Draw(rt, "org")
		name := rapid.OneOf(rapid.String(), rapid.StringMatching(`[A-Za-z0-9][A-Za-z0-9 ._-]{0,33}`)).Draw(rt, "name")
		body, err := json.Marshal(map[string]string{"org": org, "name": name})
		if err != nil {
			rt.Skip()
		}
		rec := a.call("POST", BeginPath, string(body))
		org, name = strings.TrimSpace(org), strings.TrimSpace(name)
		valid := (org == "" || orgRE.MatchString(org)) && (name == "" || nameRE.MatchString(name))
		_, linkErr := readLink(a.cfg.DataDir)
		switch {
		case valid && (rec.Code != http.StatusOK || linkErr != nil):
			rt.Fatalf("org %q name %q refused: %d", org, name, rec.Code)
		case !valid && (rec.Code != http.StatusBadRequest || linkErr == nil):
			rt.Fatalf("org %q name %q: %d, link kept: %v", org, name, rec.Code, linkErr == nil)
		}
	})
}
