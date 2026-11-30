package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"github.com/golang-jwt/jwt/v5"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

type apnsPush struct {
	Token   string
	Header  http.Header
	Payload map[string]any
	Raw     string
}

// fakeAPNs stands in for api.push.apple.com: it checks the provider token and records each push.
type fakeAPNs struct {
	URL  string
	key  *ecdsa.PrivateKey
	File string
	mu   sync.Mutex
	got  []apnsPush
	gone map[string]bool
}

func startFakeAPNs(t *testing.T) *fakeAPNs {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(k)
	f := &fakeAPNs{key: k, File: filepath.Join(t.TempDir(), "AuthKey.p8"), gone: map[string]bool{}}
	if err := os.WriteFile(f.File, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.URL.Path, "/3/device/")
		bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "bearer ")
		parsed, err := jwt.Parse(bearer, func(_ *jwt.Token) (any, error) { return &k.PublicKey, nil }, jwt.WithValidMethods([]string{"ES256"}))
		if err != nil || parsed.Header["kid"] != "KEYID0001" || parsed.Claims.(jwt.MapClaims)["iss"] != "TEAMID00" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"reason":"InvalidProviderToken"}`))
			return
		}
		raw, _ := io.ReadAll(r.Body)
		var p map[string]any
		_ = json.Unmarshal(raw, &p)
		f.mu.Lock()
		f.got = append(f.got, apnsPush{Token: tok, Header: r.Header.Clone(), Payload: p, Raw: string(raw)})
		gone := f.gone[tok]
		f.mu.Unlock()
		if gone {
			w.WriteHeader(http.StatusGone)
			_, _ = w.Write([]byte(`{"reason":"Unregistered"}`))
		}
	}))
	t.Cleanup(s.Close)
	f.URL = s.URL
	return f
}

func (f *fakeAPNs) env() []string {
	return []string{
		"BROKER_APNS_KEY_FILE=" + f.File, "BROKER_APNS_KEY_ID=KEYID0001", "BROKER_APNS_TEAM_ID=TEAMID00", "BROKER_APNS_URL=" + f.URL,
		"BROKER_APPLE_APP_IDS=" + appID,
	}
}

func (f *fakeAPNs) pushes() []apnsPush {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]apnsPush(nil), f.got...)
}

func (f *fakeAPNs) waitFor(t *testing.T, approval string, n int) []apnsPush {
	t.Helper()
	var out []apnsPush
	stack.Eventually(t, 20*time.Second, "pushes for "+approval, func() bool {
		out = out[:0]
		for _, p := range f.pushes() {
			if p.Payload["approval"] == approval {
				out = append(out, p)
			}
		}
		return len(out) >= n
	})
	return out
}

func aps(p apnsPush) map[string]any {
	m, _ := p.Payload["aps"].(map[string]any)
	return m
}

func inboxCard(t *testing.T, app *stack.App, f func(*pb.Approval) bool) *pb.Approval {
	t.Helper()
	ev := app.Wait("inbox", 30*time.Second, "approval card", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && f(a.Approval)
	})
	return ev.GetApprovalRequested().Approval
}

// Approval pushes to the native apps: devices register per session, the payload carries only the approval id, the
// project and a short title, Allow and Deny ride along only where they may, quiet hours stay silent, a dead token is
// dropped, and signing out stops the pushes.
func TestApprovalPushes(t *testing.T) {
	apns := startFakeAPNs(t)
	b := stack.StartBroker(t, stack.Options{Env: apns.env()})
	owner, app := b.Owner()
	app.Subscribe("inbox", "fleet")

	// A staging install asks (staging set to ask for installs): the push may carry Allow and Deny, and names the thread, never the command.
	pr := kit.NewProject(t, app, "Shop")
	b.StartCoordinator(kit.CoordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "stg-box", Role: "code", Env: "staging", Scenario: kit.WorkerEnvs})
	kit.SaveSettings(app, func(s *pb.Settings) { s.EnvDefaults = map[string]string{"staging": "ask_installs"} })
	reg := func(a *stack.App, token, platform, topic string) error {
		_, err := a.Try(&pb.Request_DeviceRegister{DeviceRegister: &pb.DeviceRegister{Token: token, Platform: platform, Topic: topic, Sandbox: true}})
		return err
	}
	if err := reg(app, "phone-token", "ios", "com.other.app"); err == nil {
		t.Fatal("registered a device for an app this broker doesn't serve")
	}
	if err := reg(app, "phone-token", "android", appScheme); err == nil {
		t.Fatal("registered an unknown platform")
	}
	for _, tok := range []string{"phone-token", "mac-token", "dead-token"} {
		platform := "ios"
		if tok == "mac-token" {
			platform = "macos"
		}
		if err := reg(app, tok, platform, appScheme); err != nil {
			t.Fatalf("register %s: %v", tok, err)
		}
	}
	apns.mu.Lock()
	apns.gone["dead-token"] = true
	apns.mu.Unlock()

	th := kit.StartThread(t, app, pr.Id, "start: stg install")
	ap := kit.AskedFor(t, app, th)
	if ap == nil {
		t.Fatal("the staging install did not ask")
	}
	got := apns.waitFor(t, ap.Id, 3)
	tokens := map[string]bool{}
	for _, p := range got {
		tokens[p.Token] = true
		if p.Header.Get("Apns-Topic") != appScheme || p.Header.Get("Apns-Push-Type") != "alert" || p.Header.Get("Apns-Collapse-Id") != ap.Id {
			t.Fatalf("push headers %v", p.Header)
		}
		a := aps(p)
		alert, _ := a["alert"].(map[string]any)
		if a["category"] != "approval" || alert["title"] != "Shop" || !strings.Contains(alert["body"].(string), th.Title) || p.Payload["project"] != pr.Id {
			t.Fatalf("push payload %s", p.Raw)
		}
		if strings.Contains(p.Raw, "npm") || strings.Contains(p.Raw, "left-pad") || strings.Contains(p.Raw, "stg-box") {
			t.Fatalf("the push carried the command or machine: %s", p.Raw)
		}
	}
	if !tokens["phone-token"] || !tokens["mac-token"] || !tokens["dead-token"] {
		t.Fatalf("pushed to %v", tokens)
	}
	if err := kit.Resolve(app, ap.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}

	// A new machine is opened in the app (no quick actions); in quiet hours the push is passive and silent.
	kit.SaveSettings(app, func(s *pb.Settings) { s.QuietHours = "00:00-23:59"; s.TimeZone = "UTC" })
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "new-box", Role: "computer", Env: "dev"}}).GetSetupCode()
	b.PairPending(stack.MachineOpts{Name: "new-box"}, sc.Code)
	pair := inboxCard(t, app, func(a *pb.Approval) bool { return a.Action == "pair" && strings.Contains(a.Detail, "new-box") })
	got = apns.waitFor(t, pair.Id, 2)
	for _, p := range got {
		a := aps(p)
		if p.Token == "dead-token" {
			t.Fatal("pushed to a token APNs said is gone")
		}
		if a["category"] != "approval.open" || a["interruption-level"] != "passive" || a["sound"] != nil {
			t.Fatalf("quiet pairing push %s", p.Raw)
		}
		if strings.Contains(p.Raw, "new-box") {
			t.Fatalf("the push named the machine: %s", p.Raw)
		}
	}

	// Approvals on iPhone off: nothing is pushed.
	kit.SaveSettings(app, func(s *pb.Settings) { s.ApprovalsOnPhone = false })
	sc = app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "box-3", Role: "computer", Env: "dev"}}).GetSetupCode()
	b.PairPending(stack.MachineOpts{Name: "box-3"}, sc.Code)
	quiet := inboxCard(t, app, func(a *pb.Approval) bool { return a.Action == "pair" && strings.Contains(a.Detail, "box-3") })
	time.Sleep(2 * time.Second)
	for _, p := range apns.pushes() {
		if p.Payload["approval"] == quiet.Id {
			t.Fatal("pushed with approvals on iPhone off")
		}
	}
	kit.SaveSettings(app, func(s *pb.Settings) { s.ApprovalsOnPhone = true })

	// One device unregisters; signing out the session removes the rest.
	if _, err := app.Try(&pb.Request_DeviceUnregister{DeviceUnregister: &pb.DeviceUnregister{Token: "mac-token"}}); err != nil {
		t.Fatal(err)
	}
	if n := b.Strings(`SELECT token FROM devices`); len(n) != 1 || n[0] != "phone-token" {
		t.Fatalf("devices after unregister %v", n)
	}
	if st, _ := owner.Post("/v1/auth/logout", nil); st != 200 {
		t.Fatalf("logout %d", st)
	}
	if n := b.Strings(`SELECT token FROM devices`); len(n) != 0 {
		t.Fatalf("devices after sign-out %v", n)
	}
}
