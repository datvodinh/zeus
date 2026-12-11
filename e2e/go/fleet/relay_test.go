package fleet

import (
	"crypto/ed25519"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func hostInfo(project string) *pb.Request_RelayCall {
	return &pb.Request_RelayCall{RelayCall: &pb.RelayCall{Project: project, Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}}}
}

func machineNamed(t *testing.T, app *stack.App, name string) string {
	t.Helper()
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == name {
			return mc.Id
		}
	}
	t.Fatalf("no machine %s", name)
	return ""
}

func refused(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want an error with %v, got none", want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Fatalf("want an error with %q, got: %v", w, err)
		}
	}
}

// An app reaches the computer that hosts a project through the broker's relay: the computer answers in
// its own words, a project with no computer and a computer that is off say so, and nothing is stored on the way.
func TestRelayReachesTheProjectsComputer(t *testing.T) {
	// Only a broker that keeps new projects itself has a project with no computer.
	held := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	_, happ := held.Owner()
	none := kit.NewProject(t, happ, "No computer yet")
	_, err := happ.Try(hostInfo(none.Id))
	refused(t, err, "unavailable", "no computer yet")
	_, err = happ.Try(hostInfo("p_missing"))
	refused(t, err, "not_found")
	_, err = happ.Try(&pb.Request_RelayCall{RelayCall: &pb.RelayCall{Project: none.Id}})
	refused(t, err, "bad_request")

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code"})
	id := machineNamed(t, app, "linux-1")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Billing", CoordinatorMachine: id}}).GetProject().GetProject()
	before := time.Now().UnixMilli()
	info := app.Do(hostInfo(pr.Id)).GetRelayResult().GetHostInfo()
	if info.GetMachine() != id || info.Version == "" || !slices.Contains(info.Harnesses, "claude-code") {
		t.Fatalf("the computer should answer for itself: %v", info)
	}
	if info.AtMs < before-5000 || info.Turns != 0 || info.HasHome {
		t.Fatalf("its clock, turns and home: %v", info)
	}

	// The computer goes off: the relay says it is away, at once.
	linux.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "linux-1 offline", func() bool {
		_, err := app.Try(hostInfo(pr.Id))
		return err != nil && strings.Contains(err.Error(), "offline")
	})
	// Back on, it answers again.
	linux.Run()
	stack.Eventually(t, 20*time.Second, "linux-1 answers again", func() bool {
		res, err := app.Try(hostInfo(pr.Id))
		return err == nil && res.GetRelayResult().GetHostInfo().GetMachine() == id
	})
}

// A relayed call carries a token the computer can check with the broker CA it pinned at pairing: it names who asks,
// this computer, the project and the call's exact bytes, and runs out in minutes. Only the computer that was asked
// can answer, and a computer that does not answer in time is reported, not waited for.
func TestARelayedCallCarriesATokenForOneComputerAndOneCall(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-relay-timeout", "3s"}})
	_, app := b.Owner()
	app.Subscribe("fleet")
	host := b.Pair(app, stack.MachineOpts{Name: "host", Role: "code"})
	other := b.Pair(app, stack.MachineOpts{Name: "other", Role: "code"})
	hostID := machineNamed(t, app, "host")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Billing", CoordinatorMachine: hostID}}).GetProject().GetProject()
	host.Proc.Stop()
	other.Proc.Stop()
	rawHost, rawOther := host.Raw(b), other.Raw(b)

	type answer struct {
		res *pb.Response
		err error
	}
	ask := func() chan answer {
		out := make(chan answer, 1)
		go func() {
			res, err := app.Try(hostInfo(pr.Id))
			out <- answer{res, err}
		}()
		return out
	}
	next := func() *pb.RelayRequest {
		t.Helper()
		select {
		case r := <-rawHost.Relays:
			return r
		case <-time.After(10 * time.Second):
			t.Fatal("the call did not reach the project's computer")
			return nil
		}
	}

	// The token: signed by the broker CA, for this computer, this project and these bytes, good for two minutes.
	waiting := ask()
	req := next()
	ca, _ := b.CAKeys()
	claims, err := stack.ReadRelay(ca.PublicKey.(ed25519.PublicKey), req.Token)
	if err != nil {
		t.Fatalf("the token should verify with the pinned CA: %v", err)
	}
	if claims.Machine != hostID || claims.Project != pr.Id || claims.User == "" || claims.ID != req.Id || claims.Sum != stack.RelaySum(req.Call) {
		t.Fatalf("claims %+v for request %s", claims, req.Id)
	}
	if left := time.Until(time.UnixMilli(claims.ExpMs)); left <= 0 || left > 2*time.Minute {
		t.Fatalf("the token should run out within two minutes, has %s", left)
	}
	var call pb.RelayCall
	if err := proto.Unmarshal(req.Call, &call); err != nil || call.Project != pr.Id || call.GetHostInfo() == nil {
		t.Fatalf("the call bytes: %v %v", &call, err)
	}
	strange, _, _ := ed25519.GenerateKey(nil)
	if _, err := stack.ReadRelay(strange, req.Token); err == nil {
		t.Fatal("the token verified with a key that is not the CA's")
	}

	// Another paired computer cannot answer the call; the one that was asked can.
	good := &pb.RelayResult{Result: &pb.RelayResult_HostInfo{HostInfo: &pb.HostInfo{Machine: hostID, Version: "raw"}}}
	_, err = rawOther.Try(&pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: req.Id, Result: &pb.RelayResult{Result: &pb.RelayResult_HostInfo{HostInfo: &pb.HostInfo{Machine: "forged"}}}}})
	refused(t, err, "forbidden")
	rawHost.Do(&pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: req.Id, Result: good}})
	got := <-waiting
	if got.err != nil || got.res.GetRelayResult().GetHostInfo().GetVersion() != "raw" {
		t.Fatalf("the app should get the computer's answer: %v %v", got.res, got.err)
	}
	// A second answer to the same call goes nowhere.
	rawHost.Do(&pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: req.Id, Result: good}})

	// The computer's refusal reaches the app as it said it.
	waiting = ask()
	req = next()
	rawHost.Do(&pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: req.Id, ErrorCode: "forbidden", ErrorMessage: "the relay token ran out"}})
	got = <-waiting
	refused(t, got.err, "forbidden", "ran out")

	// A computer that does not answer is reported after the relay's wait.
	waiting = ask()
	next()
	got = <-waiting
	refused(t, got.err, "unavailable", "did not answer")
}

// A computer trusts a relayed call only by its token: the test stands in for the broker, with the
// broker's own CA, and a real daemon refuses a token signed by another key, for another computer, for other bytes,
// for another project, past its time or lasting too long, and a token it has already answered.
func TestAComputerRefusesARelayedCallWithoutAGoodToken(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "host", Role: "code"})
	hostID := machineNamed(t, app, "host")
	in := b.StandIn()
	select {
	case <-in.Joined:
	case <-time.After(60 * time.Second):
		t.Fatal("the daemon did not come back to the stand-in broker")
	}

	call, _ := proto.Marshal(&pb.RelayCall{Project: "p_1", Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
	n := 0
	claims := func(f func(*stack.RelayClaims)) stack.RelayClaims {
		n++
		c := stack.RelayClaims{ID: "rl_" + strings.Repeat("x", n), User: "u_owner", Machine: hostID, Project: "p_1", Sum: stack.RelaySum(call), ExpMs: time.Now().Add(time.Minute).UnixMilli()}
		if f != nil {
			f(&c)
		}
		return c
	}
	send := func(c stack.RelayClaims, key ed25519.PrivateKey, body []byte) *pb.RelayReply {
		return in.Relay(&pb.RelayRequest{Id: c.ID, Token: stack.SignRelay(key, c), Call: body})
	}
	no := func(what string, r *pb.RelayReply, want string) {
		t.Helper()
		if r.Result != nil || r.ErrorCode == "" || !strings.Contains(r.ErrorMessage, want) {
			t.Fatalf("%s: want a refusal with %q, got %v", what, want, r)
		}
	}

	// A good token is answered, by the computer itself.
	okClaims := claims(nil)
	r := send(okClaims, in.Key(), call)
	if r.ErrorCode != "" || r.GetResult().GetHostInfo().GetMachine() != hostID {
		t.Fatalf("a good token should be answered: %v", r)
	}
	// The same token again is refused.
	no("a token used twice", send(okClaims, in.Key(), call), "used before")

	_, strange, _ := ed25519.GenerateKey(nil)
	no("a token signed by another key", send(claims(nil), strange, call), "signature")
	no("a token for another computer", send(claims(func(c *stack.RelayClaims) { c.Machine = "m_other" }), in.Key(), call), "another computer")
	other, _ := proto.Marshal(&pb.RelayCall{Project: "p_2", Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
	no("a token for other bytes", send(claims(nil), in.Key(), other), "another call")
	no("a token for another project", send(claims(func(c *stack.RelayClaims) { c.Project = "p_9" }), in.Key(), call), "another project")
	no("a token past its time", send(claims(func(c *stack.RelayClaims) { c.ExpMs = time.Now().Add(-time.Second).UnixMilli() }), in.Key(), call), "ran out")
	no("a token that lasts a day", send(claims(func(c *stack.RelayClaims) { c.ExpMs = time.Now().Add(24 * time.Hour).UnixMilli() }), in.Key(), call), "too long")
	no("a token that names no one", send(claims(func(c *stack.RelayClaims) { c.User = "" }), in.Key(), call), "no one")
	no("no token", in.Relay(&pb.RelayRequest{Id: "rl_none", Call: call}), "not a relay token")
	empty, _ := proto.Marshal(&pb.RelayCall{Project: "p_1"})
	no("a call this computer does not know", send(claims(func(c *stack.RelayClaims) { c.Sum = stack.RelaySum(empty) }), in.Key(), empty), "does not know")
}
