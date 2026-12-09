package auth

import (
	"bufio"
	"encoding/base64"
	"net"
	"strings"
	"sync"
	"testing"
)

// fakeSMTP is a loopback server that speaks just enough SMTP to take one message at a time, without TLS or AUTH.
type fakeSMTP struct {
	addr string
	mu   sync.Mutex
	// from, to and data are what the last accepted message carried.
	from, to, data string
	// auth is the base64 answer of the last AUTH PLAIN.
	auth string
	// refuseRcpt makes the server turn the recipient down.
	refuseRcpt bool
}

func newFakeSMTP(t *testing.T) *fakeSMTP {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &fakeSMTP{addr: ln.Addr().String()}
	var wg sync.WaitGroup
	t.Cleanup(func() {
		_ = ln.Close()
		wg.Wait()
	})
	wg.Go(func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			wg.Go(func() { s.serve(conn) })
		}
	})
	return s
}

func (s *fakeSMTP) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	r := bufio.NewReader(conn)
	say := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }
	say("220 fake ESMTP")
	var from, to string
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.ToUpper(strings.TrimSpace(line))
		switch {
		case strings.HasPrefix(cmd, "EHLO"):
			say("250-fake")
			say("250 AUTH PLAIN")
		case strings.HasPrefix(cmd, "AUTH PLAIN "):
			s.mu.Lock()
			s.auth = strings.TrimSpace(line)[len("AUTH PLAIN "):]
			s.mu.Unlock()
			say("235 ok")
		case strings.HasPrefix(cmd, "MAIL FROM:"):
			from = strings.Trim(strings.TrimSpace(line)[len("MAIL FROM:"):], "<>")
			say("250 ok")
		case strings.HasPrefix(cmd, "RCPT TO:"):
			s.mu.Lock()
			refuse := s.refuseRcpt
			s.mu.Unlock()
			if refuse {
				say("550 no such user")
				continue
			}
			to = strings.Trim(strings.TrimSpace(line)[len("RCPT TO:"):], "<>")
			say("250 ok")
		case cmd == "DATA":
			say("354 go on")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				b.WriteString(l)
			}
			s.mu.Lock()
			s.from, s.to, s.data = from, to, b.String()
			s.mu.Unlock()
			say("250 queued")
		case cmd == "QUIT":
			say("221 bye")
			return
		default:
			say("502 not here")
		}
	}
}

func (s *fakeSMTP) last() (from, to, data string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.from, s.to, s.data
}

func TestSMTPMailerWithoutAURLIsNoMailer(t *testing.T) {
	t.Parallel()
	if SMTPMailer("", "noreply@example.com") != nil {
		t.Fatal("SMTPMailer(\"\") returned a mailer; the outbox would never be used")
	}
}

func TestSMTPMailerSendsAPlainTextMessage(t *testing.T) {
	t.Parallel()
	srv := newFakeSMTP(t)
	send := SMTPMailer("smtp://"+srv.addr, "noreply@example.com")
	if err := send("ada@example.com", "Your sign-in code", "Your sign-in code is 123456."); err != nil {
		t.Fatalf("send: %v", err)
	}
	from, to, data := srv.last()
	if from != "noreply@example.com" || to != "ada@example.com" {
		t.Fatalf("envelope = %q -> %q", from, to)
	}
	want := "From: noreply@example.com\r\nTo: ada@example.com\r\nSubject: Your sign-in code\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\nYour sign-in code is 123456.\r\n"
	if data != want {
		t.Fatalf("message = %q, want %q", data, want)
	}
}

func TestSMTPMailerSendsAsTheURLsUserWhenNoSenderIsGiven(t *testing.T) {
	t.Parallel()
	srv := newFakeSMTP(t)
	send := SMTPMailer("smtp://mailer%40example.com:secret@"+srv.addr, "")
	if err := send("ada@example.com", "S", "B"); err != nil {
		t.Fatalf("send: %v", err)
	}
	from, _, data := srv.last()
	if from != "mailer@example.com" || !strings.HasPrefix(data, "From: mailer@example.com\r\n") {
		t.Fatalf("sender = %q, message %q", from, data)
	}
	if strings.Contains(data, "secret") {
		t.Fatal("the password is in the message")
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	cred, err := base64.StdEncoding.DecodeString(srv.auth)
	if err != nil || string(cred) != "\x00mailer@example.com\x00secret" {
		t.Fatalf("AUTH PLAIN carried %q (%v), want the URL's user and password", cred, err)
	}
}

func TestSMTPMailerRefusesALineBreakInAHeader(t *testing.T) {
	t.Parallel()
	srv := newFakeSMTP(t)
	send := SMTPMailer("smtp://"+srv.addr, "noreply@example.com")
	for name, tc := range map[string][2]string{
		"recipient with CRLF": {"ada@example.com\r\nBcc: eve@example.com", "S"},
		"recipient with LF":   {"ada@example.com\nBcc: eve@example.com", "S"},
		"subject with CRLF":   {"ada@example.com", "S\r\nBcc: eve@example.com"},
		"subject with CR":     {"ada@example.com", "S\rX"},
	} {
		if err := send(tc[0], tc[1], "B"); err == nil || err.Error() != "bad header" {
			t.Errorf("%s: send = %v, want bad header", name, err)
		}
	}
	if _, to, _ := srv.last(); to != "" {
		t.Fatalf("a message reached the server for %q", to)
	}
}

func TestSMTPMailerFailures(t *testing.T) {
	t.Parallel()
	srv := newFakeSMTP(t)
	srv.refuseRcpt = true
	if err := SMTPMailer("smtp://"+srv.addr, "noreply@example.com")("ada@example.com", "S", "B"); err == nil || !strings.Contains(err.Error(), "550") {
		t.Fatalf("refused recipient: send = %v, want the server's 550", err)
	}
	if err := SMTPMailer("smtp://bad host:25", "noreply@example.com")("ada@example.com", "S", "B"); err == nil {
		t.Fatal("a URL that does not parse sent mail")
	}
	closed, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := closed.Addr().String()
	_ = closed.Close()
	if err := SMTPMailer("smtp://"+addr, "noreply@example.com")("ada@example.com", "S", "B"); err == nil {
		t.Fatal("no error from a server that is not listening")
	}
}
