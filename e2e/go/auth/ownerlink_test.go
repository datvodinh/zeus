package auth

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// ownerLink runs `broker -cmd owner-link` and returns the token from the link it prints.
func ownerLink(t *testing.T, b *stack.Broker) string {
	t.Helper()
	out, err := brokerCmd(t, b, nil, "-cmd", "owner-link")
	if err != nil {
		t.Fatalf("owner-link: %v\n%s", err, out)
	}
	link, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	_, tok, ok := strings.Cut(link, b.URL+"/#recover=")
	if !ok || tok == "" || strings.ContainsAny(tok, " \n") {
		t.Fatalf("owner-link printed no link:\n%s", out)
	}
	return tok
}

// recoverPasskey registers b's passkey with an owner-link token, as the app's Add a New Passkey screen does.
func recoverPasskey(t *testing.T, br *stack.Browser, token string) (int, string) {
	t.Helper()
	st, opts := br.Post("/v1/auth/register/begin", map[string]string{"recoverToken": token})
	if st != http.StatusOK {
		return st, string(opts)
	}
	cred, err := br.Passkey.Create(opts)
	if err != nil {
		t.Fatal(err)
	}
	st, body := br.Post("/v1/auth/register/finish", json.RawMessage(cred))
	return st, string(body)
}

// An owner who lost their passkey, on a broker with no mail, gets back in with a link the operator prints on the
// server: one use, ten minutes, a new passkey on the same owner, never a second one.
func TestOwnerLink(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{NoMailOutbox: true})

	// Refused while nobody owns the broker: the setup link is the way in then.
	if out, err := brokerCmd(t, b, nil, "-cmd", "owner-link"); err == nil || !strings.Contains(out, "mise run setup-link") {
		t.Fatalf("owner-link while unclaimed: %v\n%s", err, out)
	}
	if st, _ := b.NewBrowser().Register("Dana", b.SetupToken()); st != http.StatusOK {
		t.Fatalf("claim: %d", st)
	}

	tok := ownerLink(t, b)
	info, err := os.Stat(filepath.Join(b.DataDir, "owner-recovery"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("owner-recovery file: %v %v", info, err)
	}
	if raw, _ := os.ReadFile(filepath.Join(b.DataDir, "owner-recovery")); strings.Contains(string(raw), tok) {
		t.Fatal("the owner-link token is stored in the clear")
	}
	if st, body := recoverPasskey(t, b.NewBrowser(), tok+"x"); st != http.StatusForbidden {
		t.Fatalf("a wrong token: %d %s", st, body)
	}

	lost := b.NewBrowser()
	if st, body := recoverPasskey(t, lost, tok); st != http.StatusOK {
		t.Fatalf("owner-link: %d %s", st, body)
	}
	s := lost.State()
	if s["signedIn"] != true || s["name"] != "Dana" || s["passkeys"] != float64(2) {
		t.Fatalf("after the owner-link: %v", s)
	}
	lost.Open().Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})
	if n := b.Strings("SELECT id FROM users"); len(n) != 1 {
		t.Fatalf("users after the owner-link: %v", n)
	}
	if st, body := recoverPasskey(t, b.NewBrowser(), tok); st != http.StatusForbidden {
		t.Fatalf("a used token: %d %s", st, body)
	}

	// The new passkey signs in on its own later.
	again := b.NewBrowser()
	again.Passkey = lost.Passkey
	if st := again.SignIn(); st != http.StatusOK {
		t.Fatalf("sign in with the new passkey: %d", st)
	}

	// A token past its ten minutes is refused, and each run replaces the last.
	first := ownerLink(t, b)
	second := ownerLink(t, b)
	if st, _ := recoverPasskey(t, b.NewBrowser(), first); st != http.StatusForbidden {
		t.Fatalf("a replaced token: %d", st)
	}
	path := filepath.Join(b.DataDir, "owner-recovery")
	raw, _ := os.ReadFile(path)
	hash, _, _ := strings.Cut(string(raw), "\n")
	stale := hash + "\n" + time.Now().Add(-time.Second).UTC().Format(time.RFC3339) + "\n"
	if err := os.WriteFile(path, []byte(stale), 0o600); err != nil {
		t.Fatal(err)
	}
	if st, _ := recoverPasskey(t, b.NewBrowser(), second); st != http.StatusForbidden {
		t.Fatalf("an expired token: %d", st)
	}
}
