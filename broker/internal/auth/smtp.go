package auth

import (
	"errors"
	"net"
	"net/smtp"
	"net/url"
	"strings"
)

// SMTPMailer sends sign-in codes through smtp://user:pass@host:port (STARTTLS when the server offers it).
// Empty url returns nil, and codes go to the outbox file instead.
func SMTPMailer(raw, from string) func(to, subject, body string) error {
	if raw == "" {
		return nil
	}
	return func(to, subject, body string) error {
		u, err := url.Parse(raw)
		if err != nil {
			return err
		}
		host := u.Hostname()
		addr := u.Host
		if u.Port() == "" {
			addr = net.JoinHostPort(host, "587")
		}
		var a smtp.Auth
		if u.User != nil {
			pw, _ := u.User.Password()
			a = smtp.PlainAuth("", u.User.Username(), pw, host)
		}
		sender := from
		if sender == "" && u.User != nil {
			sender = u.User.Username()
		}
		if strings.ContainsAny(to+subject, "\r\n") {
			return errors.New("bad header")
		}
		msg := "From: " + sender + "\r\nTo: " + to + "\r\nSubject: " + subject + "\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + body + "\r\n"
		return smtp.SendMail(addr, a, sender, []string{to}, []byte(msg))
	}
}
