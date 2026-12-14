package connections

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/ssh"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	"example.com/app/shared/db"
	pb "example.com/app/shared/gen/protocolv1"
)

const oneKindRule = `{"rules":[
 {"match":["chat.message","start: ship"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","secrets":["deploy/token","box"]}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// oldBroker is a broker's data folder and database as a release before one kind left them: an env var, a secret, an
// SSH key and a login, each sealed under vault.key bound to kind/name.
func oldBroker(t *testing.T, creds map[[2]string]string) (dsn, dir string) {
	t.Helper()
	dsn, dir = stack.FreshDB(t), t.TempDir()
	if err := db.UpBrokerTo(dsn, 1); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	if err := os.WriteFile(filepath.Join(dir, "vault.key"), key, 0o600); err != nil {
		t.Fatal(err)
	}
	blk, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(blk)
	c, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(context.Background()) }()
	if _, err := c.Exec(context.Background(), `INSERT INTO workspaces (id, schema_name, dir) VALUES ('w_old', 'public', '')`); err != nil {
		t.Fatal(err)
	}
	for kn, v := range creds {
		nonce := make([]byte, aead.NonceSize())
		_, _ = rand.Read(nonce)
		sealed := aead.Seal(nonce, nonce, []byte(v), []byte(kn[0]+"/"+kn[1]))
		if _, err := c.Exec(context.Background(), `INSERT INTO credentials (kind, name, value_sealed, agents, lease_s) VALUES ($1, $2, $3, '{codex}', 600)`, kn[0], kn[1], sealed); err != nil {
			t.Fatal(err)
		}
	}
	return dsn, dir
}

// One kind: the env vars, secrets, SSH keys and logins a broker kept are plain connections after it starts again,
// each with one value under the variable its name spells, moved into OpenBao. A run of a thread that names them
// gets them (the SSH key through its agent), and no old kind can be added.
func TestOneKind(t *testing.T) {
	const token, password = "tok-e2e-one-kind-0123456789", "pw-e2e-one-kind"
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	block, _ := ssh.MarshalPrivateKey(priv, "")
	pub, _ := ssh.NewPublicKey(priv.Public())
	dsn, dir := oldBroker(t, map[[2]string]string{
		{"env_var", "deploy/token"}: token, {"secret", "stripe"}: "sk_test_one_kind", {"ssh_key", "box"}: string(pem.EncodeToMemory(block)),
		{"login", "shop"}: "admin\n" + password,
	})
	b := stack.StartBroker(t, stack.Options{DB: dsn, DataDir: dir})
	_, app := b.Owner()

	got := map[string]string{}
	for _, ci := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials() {
		var keys []string
		for _, k := range ci.Keys {
			keys = append(keys, k.Key)
		}
		got[ci.Kind+" "+ci.Name] = fmt.Sprintf("%v %s %s", ci.Plain, strings.Join(keys, ","), ci.Description)
	}
	for name, want := range map[string]string{
		"connection deploy/token": "true DEPLOY_TOKEN Moved from env var deploy/token: say what it is for and where it is used",
		"connection stripe":       "true STRIPE Moved from secret stripe: say what it is for and where it is used",
		"connection box":          "true BOX Moved from ssh key box: say what it is for and where it is used",
		"connection shop":         "true SHOP Moved from login shop: say what it is for and where it is used",
	} {
		if got[name] != want {
			t.Errorf("%s is listed as %q, want %q", name, got[name], want)
		}
	}
	if len(got) != 4 {
		t.Fatalf("listed %v", got)
	}
	if kinds := b.Strings(`SELECT DISTINCT kind FROM credentials`); len(kinds) != 1 || kinds[0] != "connection" {
		t.Fatalf("kinds left: %v", kinds)
	}
	if _, err := os.Stat(filepath.Join(dir, "vault.key")); !os.IsNotExist(err) {
		t.Fatalf("vault.key outlived the move into OpenBao: %v", err)
	}
	if !strings.Contains(b.Proc.Output(), "deleted vault.key") {
		t.Fatal("the broker does not say it deleted vault.key")
	}
	if _, err := app.Try(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "env_var", Name: "x", Value: "v"}}); err == nil || !strings.Contains(err.Error(), "Add it as a connection") {
		t.Fatalf("adding an env var: %v", err)
	}

	b.StartCoordinator(oneKindRule)
	pr := kit.NewProject(t, app, "Shop")
	cmd := func(c string) string {
		return fmt.Sprintf(`{"tool":"Bash","input":{"command":%q,"description":"look"}}`, c)
	}
	scenario := `{"rules":[{"match":["start: ship"],"steps":[` +
		cmd(kit.SourceWhenAllowed("DEPLOY_TOKEN")+`[ "$DEPLOY_TOKEN" = "`+token+`" ] && echo token-$((1+1))-matches`) + "," + cmd(`for i in $(seq 150); do set -a; . "$CONNECTORS_FILE"; set +a; ssh-add -L >/dev/null 2>&1 && break; sleep 0.2; done; ssh-add -L`) + `,{"text":"Shipped."}]}]}`
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: scenario})
	th := kit.StartThread(t, app, pr.Id, "start: ship")
	kit.AllowConnection(t, app, th.Id, "deploy/token")
	kit.AllowConnection(t, app, th.Id, "box")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	var shown strings.Builder
	for _, ev := range app.Events("thread:" + th.Id) {
		shown.WriteString(ev.String())
	}
	for _, want := range []string{"token-2-matches", strings.Fields(string(ssh.MarshalAuthorizedKey(pub)))[1]} {
		if !strings.Contains(shown.String(), want) {
			t.Fatalf("the run does not show %q: %.2000s", want, shown.String())
		}
	}
}
