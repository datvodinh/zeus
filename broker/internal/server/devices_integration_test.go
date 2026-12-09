//go:build integration

package server

import (
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func wantBad(t *testing.T, err error, message string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "bad_request" || we.Message != message {
		t.Fatalf("error = %v, want bad_request %q", err, message)
	}
}

// signedIn is a person with one session, as the devices table needs them.
func signedIn(t *testing.T, pool *pgxpool.Pool) auth.Identity {
	t.Helper()
	hash := sha256.Sum256([]byte(t.Name()))
	if _, err := pool.Exec(t.Context(), `INSERT INTO users (id, name) VALUES ('u1', 'Ada')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO web_sessions (token_hash, user_id, expires_at) VALUES ($1, 'u1', now() + interval '1 hour')`, hash[:]); err != nil {
		t.Fatal(err)
	}
	return auth.Identity{UserID: "u1", Session: hash[:]}
}

func devices(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT token || ' ' || platform || ' ' || topic || ' ' || sandbox FROM devices ORDER BY token`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func TestRegisterDeviceKeepsOneRowADeviceToken(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	who := signedIn(t, pool)
	reg := &pb.DeviceRegister{Token: "  tok-1\n", Platform: "ios", Topic: "com.example.app", Sandbox: true}
	if err := s.registerDevice(t.Context(), who, reg); err != nil {
		t.Fatalf("registerDevice: %v", err)
	}
	reg.Sandbox = false
	if err := s.registerDevice(t.Context(), who, reg); err != nil {
		t.Fatalf("registerDevice again: %v", err)
	}
	if got := devices(t, pool); len(got) != 1 || got[0] != "tok-1 ios com.example.app false" {
		t.Fatalf("devices = %v, want the trimmed token once with its newest row", got)
	}
}

func register(t *testing.T, s *Server, who auth.Identity, tokens ...string) {
	t.Helper()
	for _, tok := range tokens {
		if err := s.registerDevice(t.Context(), who, &pb.DeviceRegister{Token: tok, Platform: "ios", Topic: "com.example.app"}); err != nil {
			t.Fatalf("register %s: %v", tok, err)
		}
	}
}

func TestPushApprovalSendsAShortNoticeAndDropsATokenAppleForgot(t *testing.T) {
	t.Parallel()
	a := newApple(t)
	s, pool := open(t, opts{apns: a.client(t)})
	register(t, s, signedIn(t, pool), "tok-live", "tok-gone")
	a.mu.Lock()
	a.gone["tok-gone"] = true
	a.mu.Unlock()
	if err := s.saveSettings(t.Context(), &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "claude-code"}}, ApprovalsOnPhone: true, QuietHours: ""}); err != nil {
		t.Fatal(err)
	}

	s.pushApproval(&pb.Approval{Id: "ap1", Project: "p1", ProjectName: "Alpha", ThreadTitle: "Fix the build", Action: "shell", Env: "dev", Detail: "rm -rf /tmp/secret-thing", Cwd: "/srv/secret-thing"})

	payload, header := a.got("tok-live")
	if payload == nil {
		t.Fatal("nothing was sent to the live device")
	}
	if payload["approval"] != "ap1" || payload["project"] != "p1" {
		t.Fatalf("payload = %v, want the approval and the project", payload)
	}
	aps := payload["aps"].(map[string]any)
	alert := aps["alert"].(map[string]any)
	if alert["title"] != "Alpha" || alert["body"] != "Run a command · Fix the build" {
		t.Fatalf("alert = %v", alert)
	}
	if aps["category"] != "approval" || aps["thread-id"] != "p1" || aps["interruption-level"] != "time-sensitive" || aps["sound"] != "default" {
		t.Fatalf("aps = %v", aps)
	}
	if strings.Contains(asText(payload), "secret-thing") {
		t.Fatal("the push carries the command or its folder")
	}
	if header.Get("Apns-Topic") != "com.example.app" || header.Get("Apns-Collapse-Id") != "ap1" {
		t.Fatalf("headers = %v", header)
	}
	if got, _ := a.got("tok-gone"); got == nil {
		t.Fatal("the other device was not tried")
	}
	if got := devices(t, pool); len(got) != 1 || !strings.HasPrefix(got[0], "tok-live ") {
		t.Fatalf("devices = %v, want the token Apple forgot dropped", got)
	}
}

func asText(v any) string {
	switch x := v.(type) {
	case map[string]any:
		var b strings.Builder
		for k, v := range x {
			b.WriteString(k + " " + asText(v) + " ")
		}
		return b.String()
	case string:
		return x
	}
	return ""
}

func TestPushApprovalIsOpenOnlyAndPassiveWhereAQuickAnswerIsNotAllowedOrItIsQuiet(t *testing.T) {
	t.Parallel()
	a := newApple(t)
	s, pool := open(t, opts{apns: a.client(t)})
	register(t, s, signedIn(t, pool), "tok")
	if err := s.saveSettings(t.Context(), &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "claude-code"}}, ApprovalsOnPhone: true, QuietHours: "00:00-23:59", TimeZone: "UTC"}); err != nil {
		t.Fatal(err)
	}
	if now := time.Now().UTC(); now.Hour() == 23 && now.Minute() == 59 {
		t.Skip("the one minute of the day outside the quiet hours this test sets")
	}

	s.pushApproval(&pb.Approval{Id: "ap2", Project: "p1", Action: "peer_message", FromTitle: "Research"})

	payload, _ := a.got("tok")
	if payload == nil {
		t.Fatal("nothing was sent")
	}
	aps := payload["aps"].(map[string]any)
	alert := aps["alert"].(map[string]any)
	if alert["title"] != "Inbox" || alert["body"] != "Message from Research" {
		t.Fatalf("alert = %v", alert)
	}
	if aps["category"] != "approval.open" {
		t.Fatalf("category = %v, want one with no Allow and Deny", aps["category"])
	}
	if _, has := aps["sound"]; has || aps["interruption-level"] != "passive" {
		t.Fatalf("aps = %v, want a passive push with no sound in quiet hours", aps)
	}
}

func TestNoPushIsSentWhenApprovalsOnThePhoneAreOff(t *testing.T) {
	t.Parallel()
	a := newApple(t)
	s, pool := open(t, opts{apns: a.client(t)})
	register(t, s, signedIn(t, pool), "tok")
	if err := s.saveSettings(t.Context(), &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "claude-code"}}, ApprovalsOnPhone: false}); err != nil {
		t.Fatal(err)
	}
	s.pushApproval(&pb.Approval{Id: "ap1", Project: "p1", Action: "shell"})
	s.pushQuestion(&pb.Question{Id: "q1", Project: "p1"})
	if got, _ := a.got("tok"); got != nil {
		t.Fatalf("sent %v though pushes are off", got)
	}
}

func TestPushQuestionNamesTheProjectAndThreadAndNeverTheQuestion(t *testing.T) {
	t.Parallel()
	a := newApple(t)
	s, pool := open(t, opts{apns: a.client(t)})
	register(t, s, signedIn(t, pool), "tok")
	if err := s.saveSettings(t.Context(), &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "claude-code"}}, ApprovalsOnPhone: true}); err != nil {
		t.Fatal(err)
	}

	s.pushQuestion(&pb.Question{Id: "q1", Project: "p1", ProjectName: "Alpha", ThreadTitle: "Fix the build", Text: "which-database-password", Detail: "which-database-password"})

	payload, header := a.got("tok")
	if payload == nil {
		t.Fatal("nothing was sent")
	}
	if payload["question"] != "q1" || payload["project"] != "p1" {
		t.Fatalf("payload = %v", payload)
	}
	aps := payload["aps"].(map[string]any)
	if alert := aps["alert"].(map[string]any); alert["title"] != "Alpha" || alert["body"] != "Question · Fix the build" {
		t.Fatalf("alert = %v", alert)
	}
	if aps["category"] != "question" || header.Get("Apns-Collapse-Id") != "q1" {
		t.Fatalf("aps = %v, headers = %v", aps, header)
	}
	if strings.Contains(asText(payload), "which-database-password") {
		t.Fatal("the push carries the question's words")
	}
}
