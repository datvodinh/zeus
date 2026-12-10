package inbox

import (
	"context"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/common/who"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestHostOnlyLowercasesAndDropsThePort(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, in, want string }{
		{"plain", "example.com", "example.com"},
		{"upper case", "API.Example.COM", "api.example.com"},
		{"spaces around", "  example.com \n", "example.com"},
		{"with a port", "example.com:443", "example.com"},
		{"ipv4 with a port", "10.0.0.1:8080", "10.0.0.1"},
		{"ipv6 in brackets with a port", "[::1]:443", "::1"},
		{"ipv6 in brackets", "[2001:db8::1]", "2001:db8::1"},
		{"bare ipv6 is kept whole", "2001:db8::1", "2001:db8::1"},
		{"empty port keeps the colon", "example.com:", "example.com:"},
		{"empty", "", ""},
		{"only spaces", "   ", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := hostOnly(c.in); got != c.want {
				t.Errorf("hostOnly(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestNetworkOfCleansBlockedHostsAndSkipsEmptyOnes(t *testing.T) {
	t.Parallel()
	n := networkOf(&pb.Settings{Network: &pb.NetworkSettings{
		Blocked:         []string{"Evil.Example:443", "  ", "", "tracker.test"},
		OnlyListedHosts: true,
	}})
	if want := []string{"evil.example", "tracker.test"}; !slices.Equal(n.Blocked, want) {
		t.Errorf("Blocked = %q, want %q", n.Blocked, want)
	}
	if !n.ListedOnly {
		t.Error("ListedOnly is off, want it on")
	}
}

func TestNetworkOfNoSettingsBlocksNothing(t *testing.T) {
	t.Parallel()
	for _, st := range []*pb.Settings{nil, {}} {
		n := networkOf(st)
		if len(n.Blocked) != 0 || n.ListedOnly {
			t.Errorf("networkOf(%v) = %+v, want empty", st, n)
		}
	}
}

func TestWorktreeOfFindsTheThreadsFolder(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, cwd, thread, want string }{
		{"the folder itself", "/work/thr_1", "thr_1", "/work/thr_1"},
		{"a folder inside", "/work/thr_1/src/pkg", "thr_1", "/work/thr_1"},
		{"another thread's folder", "/work/thr_2/src", "thr_1", ""},
		{"a name that only starts the same", "/work/thr_10/src", "thr_1", ""},
		{"a name that only ends the same", "/work/xthr_1", "thr_1", ""},
		{"the first match wins", "/a/thr_1/b/thr_1/c", "thr_1", "/a/thr_1"},
		{"no cwd", "", "thr_1", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := worktreeOf(c.cwd, c.thread); got != c.want {
				t.Errorf("worktreeOf(%q, %q) = %q, want %q", c.cwd, c.thread, got, c.want)
			}
		})
	}
}

func TestReachedHostTellsTheThreadOnceAHost(t *testing.T) {
	t.Parallel()
	h := newHost()
	s := newService(h)
	ctx := context.Background()
	th := store.Thread{ID: "thr_1"}
	s.reachedHost(ctx, th, "example.com")
	s.reachedHost(ctx, th, "example.com")
	s.reachedHost(ctx, th, "other.test")
	s.reachedHost(ctx, store.Thread{ID: "thr_2"}, "example.com")

	evs := h.on(eventlog.ThreadStream("thr_1"))
	if len(evs) != 2 {
		t.Fatalf("thr_1 got %d lines, want 2 (one a host)", len(evs))
	}
	if evs[0].Id != "host:thr_1:example.com" || evs[0].Visibility != "details" || evs[0].GetQuietLine().GetText() != "Reached example.com" {
		t.Errorf("first line = %v", evs[0])
	}
	if len(h.on(eventlog.ThreadStream("thr_2"))) != 1 {
		t.Errorf("another thread reaching the same host gets its own line")
	}
	if got := h.called("audit"); len(got) != 3 || got[0].b != "network.first_contact" || got[0].a != "thread:thr_1" {
		t.Errorf("audit rows = %+v, want 3 first contacts", got)
	}
}

func TestReachedHostSaysNothingForUsualHostsAndSearches(t *testing.T) {
	t.Parallel()
	h := newHost()
	s := newService(h)
	for _, host := range []string{"", "search: weather", "github.com", "api.anthropic.com", "localhost"} {
		s.reachedHost(context.Background(), store.Thread{ID: "thr_1"}, host)
	}
	if len(h.events) != 0 || len(h.calls) != 0 {
		t.Errorf("events = %d, calls = %d, want none", len(h.events), len(h.calls))
	}
}

func TestRefuseUnattendedDeniesWithALineAndNoCard(t *testing.T) {
	t.Parallel()
	h := newHost()
	s := newService(h)
	d := s.RefuseUnattended(context.Background(), store.Thread{ID: "thr_1", ProjectID: "p1"}, "npm publish")
	if d.Decision != "deny" || !strings.HasPrefix(d.Reason, "npm publish needs your confirmation") {
		t.Errorf("decision = %v", d)
	}
	evs := h.on(eventlog.ThreadStream("thr_1"))
	if len(evs) != 1 || evs[0].GetQuietLine().GetText() != "Refused: "+d.Reason {
		t.Errorf("thread events = %v, want one refused line", evs)
	}
	if len(h.on(eventlog.InboxStream)) != 0 {
		t.Errorf("a scheduled run's refusal put a card in the Inbox")
	}
	if a := h.called("audit"); len(a) != 1 || a[0].b != "approval.unattended" {
		t.Errorf("audit = %+v", a)
	}
}

func TestEgressAllowlistIsTheDefaultsPlusTheSchedulesGrant(t *testing.T) {
	t.Parallel()
	h := newHost()
	h.egress = []string{"internal.example"}
	s := newService(h)
	got := s.egressAllowlist(context.Background(), store.Thread{ID: "thr_1"})
	if len(got) != len(defaultEgress)+1 || got[len(got)-1] != "internal.example" {
		t.Errorf("allowlist ends %q with %d hosts, want the defaults and the grant", got[len(got)-1], len(got))
	}
	if slices.Contains(defaultEgress, "internal.example") {
		t.Errorf("the grant leaked into the shared default list")
	}
	for _, must := range []string{"github.com", "api.anthropic.com", "registry.npmjs.org"} {
		if !slices.Contains(got, must) {
			t.Errorf("allowlist lacks %s", must)
		}
	}
}

func TestAwaitHandsTheDecisionToEveryWaiterOnOneCard(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	ch := s.waiter("ap_1")
	if s.waiter("ap_1") != ch {
		t.Fatal("two waiters on one card got different channels")
	}
	if s.waiter("ap_2") == ch {
		t.Fatal("two cards share a channel")
	}
	ch <- &pb.ApprovalDecision{Decision: "allow"}
	for i := range 3 {
		d, err := s.await(context.Background(), "", "", ch)
		if err != nil || d.Decision != "allow" {
			t.Fatalf("waiter %d got %v, %v", i, d, err)
		}
	}
}

func TestAwaitDeniesWhenTheComputerGoesAway(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d, err := s.await(ctx, "", "", s.waiter("ap_1"))
	if err != nil || d.Decision != "deny" || d.Reason == "" {
		t.Errorf("await = %v, %v, want a deny with a reason", d, err)
	}
}

func TestResolveRefusesADecisionThatIsNotAllowOrDeny(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	for _, decision := range []string{"", "ALLOW", "allowed", "maybe"} {
		err := s.Resolve(context.Background(), who.Identity{UserID: "u1"}, &pb.ApprovalResolve{Id: "ap_1", Decision: decision})
		wantCode(t, err, "bad_request")
	}
}

func TestPublishWithoutAThreadShowsOnlyInTheInbox(t *testing.T) {
	t.Parallel()
	h := newHost()
	s := newService(h)
	s.Publish(context.Background(), &pb.Approval{Id: "ap_1", Action: "pair"}, store.Thread{})
	if got := waitPush(t, h); got != "approval:ap_1" {
		t.Errorf("pushed %q", got)
	}
	if len(h.events) != 1 || h.events[0].stream != eventlog.InboxStream || h.events[0].ev.Kind != "approval.requested" {
		t.Errorf("events = %+v, want one approval.requested on the Inbox", h.events)
	}
	if len(h.called("wake"))+len(h.called("state")) != 0 {
		t.Errorf("a card with no thread woke a coordinator or moved a thread")
	}
}

func TestPublishForAThreadPointsFromThreadAndChatAndWakesTheCoordinator(t *testing.T) {
	t.Parallel()
	h := newHost()
	s := newService(h)
	th := store.Thread{ID: "thr_1", ProjectID: "p1", Title: "Ship it"}
	s.Publish(context.Background(), &pb.Approval{Id: "ap_1", Action: "shell", Detail: "rm -rf build"}, th)
	waitPush(t, h)
	for _, stream := range []string{eventlog.InboxStream, eventlog.ThreadStream("thr_1"), eventlog.ChatStream("p1")} {
		evs := h.on(stream)
		if len(evs) != 1 || evs[0].Id != "ap:ap_1" || evs[0].GetApprovalRequested().GetApproval().GetId() != "ap_1" {
			t.Errorf("%s: events = %v, want the card once", stream, evs)
		}
	}
	if st := h.called("state"); len(st) != 1 || st[0].a != "thr_1" || st[0].b != "needs_you" {
		t.Errorf("thread state = %+v, want needs_you", st)
	}
	w := h.called("wake")
	if len(w) != 1 || w[0].a != "p1" || w[0].b != "approval.requested" || !strings.Contains(w[0].c, "shell: rm -rf build") {
		t.Errorf("wake = %+v", w)
	}
}

func TestDefaultBranchesAreAskedOnlyForAPush(t *testing.T) {
	t.Parallel()
	h := newHost()
	h.defaultBranch = "trunk"
	s := newService(h)
	ctx := context.Background()
	if got := s.defaultBranches(ctx, "p1", "npm test"); got != nil {
		t.Errorf("a command that pushes nothing = %v, want none", got)
	}
	if len(h.called("default_branch")) != 0 {
		t.Error("asked for the default branch for a command that pushes nothing")
	}
	if got := s.defaultBranches(ctx, "p1", "git push origin trunk"); !slices.Equal(got, []string{"trunk"}) {
		t.Errorf("a push = %v, want [trunk]", got)
	}
	h.defaultBranch = ""
	if got := s.defaultBranches(ctx, "p1", "git push origin trunk"); got != nil {
		t.Errorf("with no default branch known = %v, want none", got)
	}
}
