package workspaces

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"example.com/app/broker/internal/server"

	"example.com/app/shared/common/ids"
)

// ownerLinkTTL is how long a link from `broker -cmd owner-link` works.
const ownerLinkTTL = 10 * time.Minute

// recoveryFile holds the one owner-link token there is: its SHA-256 and when it expires, one per line.
const recoveryFile = "owner-recovery"

// recoveryMu keeps a token from being used twice by two registrations at once.
var recoveryMu sync.Mutex

// OwnerLink makes the link that lets the first workspace's owner add a new passkey when they lost theirs. Whoever
// runs it controls the server already, the same trust as the setup link.
//
//nolint:gocritic // hugeParam: a command, called once
func OwnerLink(ctx context.Context, cfg server.Config) (string, error) {
	cfg.Migrate = false
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer pool.Close()
	home, err := homeWorkspace(ctx, q)
	if err != nil {
		return "", err
	}
	if id, err := q.WorkspaceOwner(ctx, home); err != nil || id == "" {
		return "", errors.New("this broker has no owner yet: claim it with the setup link (mise run setup-link)")
	}
	token := ids.Token(16)
	line := hashHex(token) + "\n" + time.Now().Add(ownerLinkTTL).UTC().Format(time.RFC3339) + "\n"
	path := filepath.Join(cfg.DataDir, recoveryFile)
	if err := os.WriteFile(path+".new", []byte(line), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(path+".new", path); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/#recover=%s\nThis link adds a new passkey for the owner. It works once, for 10 minutes.",
		strings.TrimRight(cfg.PublicURL, "/"), token), nil
}

// recoverOwner is the owner of the first workspace when token is the live owner-link token; use spends it.
func (h *Host) recoverOwner(ctx context.Context, token string, use bool) (string, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	recoveryMu.Lock()
	defer recoveryMu.Unlock()
	path := filepath.Join(h.cfg.DataDir, recoveryFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	hash, rest, _ := strings.Cut(string(raw), "\n")
	exp, err := time.Parse(time.RFC3339, strings.TrimSpace(rest))
	if err != nil || time.Now().After(exp) || subtle.ConstantTimeCompare([]byte(hash), []byte(hashHex(token))) != 1 {
		return "", false
	}
	owner, err := h.q.WorkspaceOwner(ctx, h.home)
	if err != nil || owner == "" {
		return "", false
	}
	if use && os.Remove(path) != nil {
		return "", false
	}
	return owner, true
}

func hashHex(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// mailOutbox is where sign-in codes are written without SMTP, "" unless the operator turned the outbox on.
//
//nolint:gocritic // hugeParam: read once at start
func mailOutbox(cfg server.Config) string {
	if !cfg.MailOutbox {
		return ""
	}
	return filepath.Join(cfg.DataDir, "mail-outbox.jsonl")
}
