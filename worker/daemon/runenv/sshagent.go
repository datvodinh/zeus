package runenv

import (
	"errors"
	"net"
	"os"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// PrivateKey is v as a private key an SSH agent can hold: OpenSSH or PEM, without a passphrase. A key with one
// stays a plain value: the run has no way to type it.
func PrivateKey(v string) (any, bool) {
	v = strings.TrimSpace(v)
	if !strings.HasPrefix(v, "-----BEGIN ") || !strings.Contains(v, "PRIVATE KEY-----") {
		return nil, false
	}
	k, err := ssh.ParseRawPrivateKey([]byte(v))
	return k, err == nil
}

// Agent is a run's own SSH agent on a unix socket only the daemon's user may open. It lists and signs with the
// keys it was started with; it never hands one out and takes none in.
type Agent struct {
	ln   net.Listener
	path string
	wg   sync.WaitGroup
	ring agent.Agent
}

// StartAgent serves keys, each named by the variable it came under, at path.
func StartAgent(path string, keys map[string]any) (*Agent, error) {
	ring := agent.NewKeyring()
	for name, k := range keys {
		if err := ring.Add(agent.AddedKey{PrivateKey: k, Comment: name}); err != nil {
			return nil, err
		}
	}
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = ln.Close()
		return nil, err
	}
	a := &Agent{ln: ln, path: path, ring: ring}
	a.wg.Go(func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = conn.Close() }()
				_ = agent.ServeAgent(readOnly{ring}, conn)
			}()
		}
	})
	return a, nil
}

// Put adds keys a run was allowed after its agent started: the daemon's to add, never a client's.
func (a *Agent) Put(keys map[string]any) error {
	for name, k := range keys {
		if err := a.ring.Add(agent.AddedKey{PrivateKey: k, Comment: name}); err != nil {
			return err
		}
	}
	return nil
}

// Close stops the agent and removes its socket; a connection still open ends with its next request.
func (a *Agent) Close() {
	_ = a.ln.Close()
	a.wg.Wait()
	_ = os.Remove(a.path)
}

var errReadOnly = errors.New("this agent's keys are the run's connectors: none is added or removed here")

// readOnly is a keyring the run can list and sign with, and nothing else.
type readOnly struct{ agent.Agent }

func (readOnly) Add(agent.AddedKey) error       { return errReadOnly }
func (readOnly) Remove(ssh.PublicKey) error     { return errReadOnly }
func (readOnly) RemoveAll() error               { return errReadOnly }
func (readOnly) Lock([]byte) error              { return errReadOnly }
func (readOnly) Unlock([]byte) error            { return errReadOnly }
func (readOnly) Signers() ([]ssh.Signer, error) { return nil, errReadOnly }
