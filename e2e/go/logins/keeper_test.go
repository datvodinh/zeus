package logins

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hpke"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const coordKeeper = `{"rules":[
 {"match":["chat.message","start: grok"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"grok-build","model":"grok-4.6"}}]},
 {"match":["chat.message","start: openai"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"codex"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerKeeper = `{"rules":[
 {"match":["start: grok slow"],"steps":[{"text":"Working."},{"sleep_ms":6000},{"text":"Done slowly."}]},
 {"match":["start: grok"],"steps":[{"text":"Done on Grok."}]},
 {"match":["start: openai"],"steps":[{"text":"Done on Codex."}]},
 {"match":["start:"],"steps":[{"text":"Done on Claude."}]}
]}`

// signIn runs the app's Sign In for a harness and approves the device code on the computer that was picked.
func signIn(t *testing.T, app *stack.App, m *stack.Machine, harness, method, okFile string) {
	t.Helper()
	app.Do(&pb.Request_LoginStart{LoginStart: &pb.LoginStart{Harness: harness, Method: method}})
	app.Wait("fleet", 30*time.Second, "the code to confirm on "+m.Name, func(ev *pb.StreamEvent) bool {
		st := ev.GetLoginStep()
		return st != nil && st.Harness == harness && st.Kind == "confirm_code" && st.MachineName == m.Name
	})
	if err := os.WriteFile(filepath.Join(m.FakeDir, okFile), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	app.Wait("fleet", 30*time.Second, "signed in to "+harness, func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginChanged().GetLogin()
		return l != nil && l.Harness == harness && l.State == "ok" && l.Kind == "subscription"
	})
}

// keptFile is the sign-in a computer keeps for a harness: the CLI's login file or Claude's token, "" when none.
func keptFile(m *stack.Machine, harness string) string {
	b, _ := os.ReadFile(filepath.Join(m.State, "kept", harness+".json"))
	var k struct{ File, Token string }
	_ = json.Unmarshal(b, &k)
	return k.File + k.Token
}

// stored is every sign-in the broker's database holds: none, ever.
func stored(b *stack.Broker) []string {
	return b.Strings(`SELECT kind || '/' || name FROM credentials WHERE kind IN ('agent_login', 'claude_token', 'login')`)
}

// A subscription sign-in stays on the computer it was made on. The broker's database holds who keeps it and
// nothing of the sign-in; a run on another computer gets the login file sealed for it; a file the CLI renewed there
// goes back to the keeper, sealed; a pasted Claude token goes to the keeper too; and signing out deletes the copies.
func TestASignInStaysOnTheComputerThatKeepsIt(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Kept at home")
	co := b.StartCoordinator(coordKeeper)
	w := b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: workerKeeper, Idle: 2 * time.Second, ExtraEnv: []string{"FAKE_REQUIRE_TOKEN=1"}})

	signIn(t, app, co, "grok-build", "device", "grok-device-ok")
	kept := keptFile(co, "grok-build")
	if !strings.Contains(kept, "refresh_token") {
		t.Fatalf("the coordinator's computer keeps the login file: %q", kept)
	}
	if s := stored(b); len(s) != 0 {
		t.Fatalf("the broker stores a sign-in: %v", s)
	}
	if rows := b.Strings(`SELECT machine_id FROM shared_logins WHERE harness = 'grok-build' AND pending IS NULL`); len(rows) != 1 {
		t.Fatalf("the broker records who keeps it: %v", rows)
	}
	if keptFile(w, "grok-build") != "" {
		t.Fatal("the worker keeps nothing")
	}

	// A run on the worker gets the file, sealed for the worker by the keeper.
	th := kit.StartThread(t, app, pr.Id, "start: grok")
	kit.WaitFinished(t, app, th.Id, 1)
	shared := filepath.Join(w.State, "homes", "grok-build-shared", "auth.json")
	got, err := os.ReadFile(shared)
	if err != nil || string(got) != kept {
		t.Fatalf("the worker's run had the login file: %q %v", got, err)
	}
	if txt := app.Text("thread:" + th.Id); len(txt) == 0 || txt[len(txt)-1] != "Done on Grok." {
		t.Fatalf("the run was signed in: %q", txt)
	}

	// The CLI renews the file during a run on the worker: the new file is the only valid one and goes back.
	slow := kit.StartThread(t, app, pr.Id, "start: grok slow")
	app.Wait("thread:"+slow.Id, 30*time.Second, "the slow run is working", func(ev *pb.StreamEvent) bool {
		return strings.Contains(ev.String(), "Working.")
	})
	renewed := `{"https://auth.x.ai::b1a00492-073a-47ea-816f-4c329264a828":{"key":"renewed","refresh_token":"renewed","expires_at":4102444800}}`
	if err := os.WriteFile(shared, []byte(renewed), 0o600); err != nil {
		t.Fatal(err)
	}
	kit.WaitFinished(t, app, slow.Id, 1)
	stack.Eventually(t, 30*time.Second, "the keeper has the renewed file", func() bool {
		return keptFile(co, "grok-build") == renewed
	})
	stack.Eventually(t, 10*time.Second, "nothing waits at the broker", func() bool {
		return len(b.Strings(`SELECT harness FROM shared_logins WHERE harness = 'grok-build' AND pending IS NULL`)) == 1
	})

	// A pasted Claude token passes through to the keeper and is listed, never stored.
	const token = "sk-ant-oat01-kept-at-home-0123456789abcdefghij"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "claude_token", Value: token}})
	if keptFile(co, "claude-code") != token {
		t.Fatalf("the keeper has the Claude token: %q", keptFile(co, "claude-code"))
	}
	listed := false
	for _, c := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials() {
		listed = listed || c.Kind == "claude_token"
	}
	if s := stored(b); !listed || len(s) != 0 {
		t.Fatalf("the Claude subscription is listed (%v) and not stored: %v", listed, s)
	}
	cl := kit.StartThread(t, app, pr.Id, "start: claude")
	kit.WaitFinished(t, app, cl.Id, 1)
	if st := kit.Calls(w.Calls(), "start"); len(st) == 0 || st[len(st)-1]["has_oauth"] != true {
		t.Fatalf("the worker's Claude run had the token: %v", st)
	}

	// Signing out deletes the keeper's copy and what the worker wrote from it.
	app.Do(&pb.Request_LoginEnd{LoginEnd: &pb.LoginEnd{Id: "login:grok-build"}})
	stack.Eventually(t, 20*time.Second, "the copies are gone", func() bool {
		_, err := os.Stat(shared)
		return keptFile(co, "grok-build") == "" && os.IsNotExist(err)
	})
	if rows := b.Strings(`SELECT harness FROM shared_logins WHERE harness = 'grok-build'`); len(rows) != 0 {
		t.Fatalf("the record is gone: %v", rows)
	}
}

// While the computer that keeps a sign-in is off, a run elsewhere waits for it by name, and goes on when it is back.
func TestARunWaitsForTheComputerThatKeepsTheSignIn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	keeper := b.Pair(app, stack.MachineOpts{Name: "keeper", Role: "code", Scenario: workerKeeper, ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"}})
	signIn(t, app, keeper, "codex", "device", "codex-device-ok")
	b.StartCoordinator(coordKeeper)
	// The project is on the coordinator's computer, which stays on.
	pr := kit.NewProject(t, app, "Keeper away")
	keeper.Proc.Kill()
	app.Wait("fleet", 60*time.Second, "the sign-in says its computer is off", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginChanged().GetLogin()
		return l != nil && l.Harness == "codex" && l.State == "ok" && l.Hint == "keeper is off"
	})
	b.Pair(app, stack.MachineOpts{Name: "other", Role: "code", Scenario: workerKeeper, ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"}})
	th := kit.StartThread(t, app, pr.Id, "start: openai")
	app.Wait("chat:"+pr.Id, 60*time.Second, "the thread waits for the keeper", func(ev *pb.StreamEvent) bool {
		x := ev.GetThreadState().GetThread()
		return x.GetId() == th.Id && x.State == "needs_you" && x.SignIn == "login:codex" && x.Reason == "Waiting for keeper to come back"
	})
	keeper.Run()
	kit.WaitFinished(t, app, th.Id, 1)
	if txt := app.Text("thread:" + th.Id); len(txt) == 0 || txt[len(txt)-1] != "Done on Codex." {
		t.Fatalf("the thread ran once the keeper was back: %q", txt)
	}
}

// box is a computer's box key as the contract writes it (docs/product/security.md, Sealed sign-ins): an X25519 key, signed
// by a machine key that a certificate from the broker CA names.
type box struct {
	priv *ecdh.PrivateKey
	key  *pb.BoxKey
}

func newBox(t *testing.T, ca *x509.Certificate, caKey ed25519.PrivateKey, machine string) box {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 100))
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: n, Subject: pkix.Name{CommonName: machine}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}, ca, pub, caKey)
	if err != nil {
		t.Fatal(err)
	}
	k, _ := ecdh.X25519().GenerateKey(rand.Reader)
	sig := ed25519.Sign(priv, append([]byte("box-key-v1\n"), k.PublicKey().Bytes()...))
	return box{priv: k, key: &pb.BoxKey{Machine: machine, Cert: der, Key: k.PublicKey().Bytes(), Sig: sig}}
}

func (x box) open(t *testing.T, harness, ref string, sealed []byte) *pb.LoginGrant {
	t.Helper()
	sk, err := hpke.NewDHKEMPrivateKey(x.priv)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("login-grant-v1\n"+harness+"\n"+ref), sealed)
	if err != nil {
		t.Fatalf("the sealed sign-in does not open with the key it was sealed for: %v", err)
	}
	var g pb.LoginGrant
	if err := proto.Unmarshal(plain, &g); err != nil {
		t.Fatal(err)
	}
	return &g
}

// The computer that keeps a sign-in seals it only for a key that belongs to one of your paired computers, and only
// when the broker CA signed the request for exactly that key. What it seals opens with that key and no other.
func TestTheKeeperSealsOnlyForAPairedComputersKey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	kit.NewProject(t, app, "Sealed")
	co := b.StartCoordinator(coordKeeper)
	signIn(t, app, co, "codex", "device", "codex-device-ok")
	ca, caKey := b.CAKeys()
	keeper := b.Strings(`SELECT machine_id FROM shared_logins WHERE harness = 'codex'`)[0]

	si := b.StandIn()
	select {
	case <-si.Joined:
	case <-time.After(60 * time.Second):
		t.Fatal("the keeper did not reconnect to the stand-in")
	}
	n := 0
	ask := func(to *pb.BoxKey, signedFor *pb.BoxKey, key ed25519.PrivateKey, ref string) *pb.LoginSealed {
		n++
		id := "ls_test_" + string(rune('a'+n))
		call := []byte("login-seal\ncodex\n" + ref + "\n" + signedFor.Machine + "\n" + hex.EncodeToString(signedFor.Key))
		token := stack.SignRelay(key, stack.RelayClaims{ID: id, User: "broker", Machine: keeper, Sum: stack.RelaySum(call), ExpMs: time.Now().Add(time.Minute).UnixMilli()})
		return si.Seal(&pb.LoginSeal{Id: id, Harness: "codex", Ref: ref, To: to, Token: token})
	}
	mine := newBox(t, ca, caKey, "m_mine")

	// A paired computer's key, asked for by the broker: sealed, and it opens to the token only (never the file).
	good := ask(mine.key, mine.key, caKey, "run_1")
	if good.Error != "" || len(good.Sealed) == 0 {
		t.Fatalf("a good request was refused: %v", good)
	}
	g := mine.open(t, "codex", "run_1", good.Sealed)
	if g.GetToken().GetAccessToken() == "" || g.File != "" || g.GetToken().GetAccountId() != "acct-fake" {
		t.Fatalf("a Codex grant is the access token alone: %v", g)
	}
	other := newBox(t, ca, caKey, "m_other")
	if sk, err := hpke.NewDHKEMPrivateKey(other.priv); err == nil {
		if _, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("login-grant-v1\ncodex\nrun_1"), good.Sealed); err == nil {
			t.Fatal("another computer's key opened the sealed sign-in")
		}
	}

	refused := func(what string, r *pb.LoginSealed) {
		t.Helper()
		if r.Error == "" || len(r.Sealed) != 0 {
			t.Fatalf("%s: the keeper sealed the sign-in", what)
		}
	}
	// A key with a certificate from another CA: someone on the road made it up.
	_, strangerKey, _ := ed25519.GenerateKey(rand.Reader)
	strangerCA := *ca
	strangerCA.PublicKey = strangerKey.Public()
	forged := newBox(t, &strangerCA, strangerKey, "m_forged")
	refused("a key certified by another CA", ask(forged.key, forged.key, caKey, "run_2"))
	// A real certificate with someone else's box key under it.
	swapped := proto.Clone(mine.key).(*pb.BoxKey)
	swapped.Key = other.key.Key
	refused("a box key its computer did not sign", ask(swapped, swapped, caKey, "run_3"))
	// A certificate that names another computer than the request says.
	renamed := proto.Clone(mine.key).(*pb.BoxKey)
	renamed.Machine = "m_other"
	refused("a certificate for another computer", ask(renamed, renamed, caKey, "run_4"))
	// A token the broker CA signed for another key, and one it did not sign at all.
	refused("a token for another key", ask(mine.key, other.key, caKey, "run_5"))
	refused("a token the CA did not sign", ask(mine.key, mine.key, strangerKey, "run_6"))
}
