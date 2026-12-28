package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// deviceKey is a native app's device key: P-256, as the Secure Enclave makes it.
type deviceKey struct{ key *ecdsa.PrivateKey }

func newDeviceKey() deviceKey {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	return deviceKey{k}
}

func (d deviceKey) public() string {
	b, _ := d.key.PublicKey.Bytes()
	return base64.RawURLEncoding.EncodeToString(b)
}

func (d deviceKey) sign(rpID, challenge string) string {
	digest := sha256.Sum256([]byte("app-stepup-v1\n" + rpID + "\n" + challenge))
	sig, _ := ecdsa.SignASN1(rand.Reader, d.key, digest[:])
	return base64.RawURLEncoding.EncodeToString(sig)
}

func deviceBegin(t *testing.T, br *stack.Browser) (rpID, challenge string) {
	t.Helper()
	st, body := br.Post("/v1/auth/device/begin", nil)
	var out struct {
		Challenge string `json:"challenge"`
		RPID      string `json:"rpId"`
	}
	if err := json.Unmarshal(body, &out); st != 200 || err != nil || out.Challenge == "" {
		t.Fatalf("device begin %d %s", st, body)
	}
	return out.RPID, out.Challenge
}

// A phone that signed in with a recovery code holds no passkey, so the passkey step-up has nothing to use. Its app
// enrolls a device key for the session and confirms with that: the real screen turns on, only for that session, and
// nobody holding a copy of the cookie can swap the key.
func TestDeviceKeyStepUp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br := b.NewBrowser()
	st, codes := br.Register("Dana", b.SetupToken())
	if st != 200 || len(codes) != 8 {
		t.Fatalf("owner sign-up %d, %d codes", st, len(codes))
	}
	app := br.Open()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", HostScreen: "true"})
	machine := app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().Machines[0].Id
	// Approving the computer stepped this session up; what follows is about confirming afresh.
	b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)

	phone := b.NewBrowser()
	if st, body := phone.Post("/v1/auth/recover", map[string]string{"code": codes[0]}); st != 200 {
		t.Fatalf("recovery sign-in %d %s", st, body)
	}
	phoneApp := phone.Open()
	on, off := true, false
	turnOn := func(a *stack.App, m *pb.MachineDecide) error {
		m.Machine, m.Decision = machine, "update"
		_, err := a.Try(&pb.Request_MachineDecide{MachineDecide: m})
		return err
	}
	needsPasskey := func(err error, what string) {
		t.Helper()
		var re *stack.RPCError
		if !errors.As(err, &re) || re.Reason != "passkey" {
			t.Fatalf("%s: %v", what, err)
		}
	}
	if err := turnOn(app, &pb.MachineDecide{HostScreen: &off}); err != nil {
		t.Fatalf("real screen off: %v", err)
	}
	needsPasskey(turnOn(phoneApp, &pb.MachineDecide{HostScreen: &on}), "real screen on without confirming")

	// No key yet: nothing to confirm with.
	if phone.State()["deviceKey"] != false {
		t.Fatalf("state before enrolling %v", phone.State())
	}
	if st, _ := phone.Post("/v1/auth/device/begin", nil); st != 409 {
		t.Fatalf("begin without a key: %d", st)
	}
	if st, _ := b.NewBrowser().Post("/v1/auth/device/enroll", map[string]string{"publicKey": newDeviceKey().public()}); st != 401 {
		t.Fatalf("enroll signed out: %d", st)
	}
	if st, _ := phone.Post("/v1/auth/device/enroll", map[string]string{"publicKey": "bm90IGEga2V5"}); st != 400 {
		t.Fatalf("enroll junk: %d", st)
	}

	// Enroll once. The same key again is fine; a copied cookie cannot put its own key in.
	key := newDeviceKey()
	for range 2 {
		if st, body := phone.Post("/v1/auth/device/enroll", map[string]string{"publicKey": key.public()}); st != 200 {
			t.Fatalf("enroll %d %s", st, body)
		}
	}
	thief := b.NewBrowser()
	thief.SetCookie(phone.Cookie())
	thiefKey := newDeviceKey()
	if st, _ := thief.Post("/v1/auth/device/enroll", map[string]string{"publicKey": thiefKey.public()}); st != 409 {
		t.Fatalf("a second key was enrolled: %d", st)
	}
	if phone.State()["deviceKey"] != true {
		t.Fatalf("state after enrolling %v", phone.State())
	}

	// A signature from another key is refused and uses the challenge up.
	rp, ch := deviceBegin(t, thief)
	if st, _ := thief.Post("/v1/auth/device/finish", map[string]string{"signature": thiefKey.sign(rp, ch)}); st != 401 {
		t.Fatalf("wrong key accepted: %d", st)
	}
	if st, _ := phone.Post("/v1/auth/device/finish", map[string]string{"signature": key.sign(rp, ch)}); st != 400 {
		t.Fatalf("a used challenge worked: %d", st)
	}
	// A signature for another broker is refused.
	_, ch = deviceBegin(t, phone)
	if st, _ := phone.Post("/v1/auth/device/finish", map[string]string{"signature": key.sign("elsewhere.example", ch)}); st != 401 {
		t.Fatalf("a signature for another host was accepted: %d", st)
	}
	needsPasskey(turnOn(phoneApp, &pb.MachineDecide{HostScreen: &on}), "real screen on after failed confirms")

	// The right key confirms: the real screen turns on from the phone.
	rp, ch = deviceBegin(t, phone)
	if st, body := phone.Post("/v1/auth/device/finish", map[string]string{"signature": key.sign(rp, ch)}); st != 200 {
		t.Fatalf("device finish %d %s", st, body)
	}
	if err := turnOn(phoneApp, &pb.MachineDecide{HostScreen: &on}); err != nil {
		t.Fatalf("real screen on after confirming: %v", err)
	}
	if sc := app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().Machines[0].GetScreen(); !sc.HostOn {
		t.Fatalf("screen %+v", sc)
	}
	// Only that session confirmed: the owner's other session still has to.
	needsPasskey(turnOn(app, &pb.MachineDecide{AgentsOnHost: &on}), "another session rode on the phone's confirm")
}
