package auth

import (
	"testing"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Owner sign-up with the setup token and a passkey, sign-in, recovery codes, sign-out, and who may claim the workspace.
func TestOwnerPasskeysAndRecovery(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	anon := b.NewBrowser()
	if st := anon.State(); st["setup"] != true || st["signedIn"] != false {
		t.Fatalf("fresh state %v", st)
	}
	if _, err := anon.TryOpen(); err == nil {
		t.Fatal("app socket opened without a session")
	}
	if st, _ := anon.Register("Mallory", "wrong-token"); st != 403 {
		t.Fatalf("wrong setup token: %d", st)
	}
	owner := b.NewBrowser()
	st, codes := owner.Register("Dana", b.SetupToken())
	if st != 200 || len(codes) != 8 {
		t.Fatalf("sign-up %d %v", st, codes)
	}
	if s := owner.State(); s["signedIn"] != true || s["name"] != "Dana" || s["setup"] != false {
		t.Fatalf("after sign-up %v", s)
	}
	app := owner.Open()
	app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})

	// Nobody else can claim the workspace, even with the token.
	if st, _ := b.NewBrowser().Register("Mallory", b.SetupToken()); st != 403 {
		t.Fatalf("second owner: %d", st)
	}
	// The same passkey signs in from another browser.
	other := b.NewBrowser()
	other.Passkey = owner.Passkey
	if st := other.SignIn(); st != 200 {
		t.Fatalf("sign in %d", st)
	}
	other.Open().Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})
	// A stranger's passkey does not.
	stranger := b.NewBrowser()
	_, _ = stranger.Passkey.Create([]byte(`{"publicKey":{"challenge":"AAAA","user":{"id":"dXNlcg"}}}`))
	if st := stranger.SignIn(); st == 200 {
		t.Fatal("unknown passkey signed in")
	}
	// A signed-in owner can add a second passkey (no new recovery codes).
	extra := owner.Passkey
	owner.Passkey = stack.NewPasskey("localhost", b.URL)
	if st, codes := owner.Register("", ""); st != 200 || len(codes) != 0 {
		t.Fatalf("add passkey %d %v", st, codes)
	}
	owner.Passkey = extra

	// Sign out ends the session.
	if st, _ := owner.Post("/v1/auth/logout", nil); st != 200 && st != 204 {
		t.Fatalf("logout %d", st)
	}
	if _, err := owner.TryOpen(); err == nil {
		t.Fatal("socket opened after sign-out")
	}
	// A recovery code signs in once.
	lost := b.NewBrowser()
	if st, _ := lost.Post("/v1/auth/recover", map[string]string{"code": codes0(codes)}); st != 200 {
		t.Fatalf("recover %d", st)
	}
	lost.Open().Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})
	if st, _ := b.NewBrowser().Post("/v1/auth/recover", map[string]string{"code": codes0(codes)}); st == 200 {
		t.Fatal("recovery code worked twice")
	}
	if st, _ := b.NewBrowser().Post("/v1/auth/recover", map[string]string{"code": "AAAA-BBBB-CCCC"}); st == 200 {
		t.Fatal("made-up recovery code worked")
	}
}

func codes0(c []string) string { return c[0] }
