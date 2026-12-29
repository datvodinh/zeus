// Package githubapp makes the broker's GitHub App with GitHub's manifest flow: the operator's command makes a one-use
// link, the broker's routes send the browser to GitHub and take its code back, and the command exchanges the code
// for the App's id and key, the key into the data folder. Nothing secret passes through a browser or a log.
package githubapp

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"example.com/app/shared/common/ids"
)

// The files in the data folder: the waiting link (its state's hash only), the code GitHub sent back, and the key.
const (
	linkFile = "github-app-link.json"
	codeFile = "github-app-code"
	// KeyFile is where the command writes the App's private key, in the data folder.
	KeyFile = "github-app.pem"
	// TTL is how long a link works, from the command until GitHub sends the browser back.
	TTL = 10 * time.Minute
)

var (
	// errRefused is a state that is not the waiting link's: wrong, used, or no link waiting.
	errRefused = errors.New("this is not the link the command printed, or it was used: run the command again")
	errExpired = errors.New("this link expired: run the command again")
	errWaiting = errors.New("another link is waiting: finish it, or wait 10 minutes")
)

// link is the waiting link: who the App is made for and until when.
type link struct {
	Hash    string    `json:"hash"`
	Expires time.Time `json:"expires"`
	Org     string    `json:"org,omitempty"`
	Name    string    `json:"name"`
	// Web is a link the owner asked for in the app: the broker itself finishes it, no command waits for the code.
	Web bool `json:"web,omitempty"`
	// SignIn is a link for the App that only signs people in, which a broker with an App for its repositories makes too.
	SignIn bool `json:"signIn,omitempty"`
}

func hashOf(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}

func readLink(dir string) (link, error) {
	var l link
	b, err := os.ReadFile(filepath.Join(dir, linkFile))
	if err != nil {
		return l, err
	}
	err = json.Unmarshal(b, &l)
	return l, err
}

// writeFile writes a file only its owner reads, whole or not at all.
func writeFile(path string, b []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// begin makes the link l asks for (an App's name, and the organization or the person's own account) and gives its state.
func begin(dir string, l link, now time.Time) (string, link, error) {
	if waits, err := readLink(dir); err == nil && now.Before(waits.Expires) {
		return "", link{}, errWaiting
	}
	if _, err := os.Stat(filepath.Join(dir, KeyFile)); err == nil && !l.SignIn {
		return "", link{}, errors.New("a GitHub App key from an earlier run is in the data folder (" + KeyFile + "): move it to the key files, or delete it and that App on GitHub")
	}
	_ = os.Remove(filepath.Join(dir, codeFile))
	state := ids.Token(32)
	l.Hash, l.Expires = hashOf(state), now.Add(TTL)
	b, err := json.Marshal(l)
	if err != nil {
		return "", link{}, err
	}
	return state, l, writeFile(filepath.Join(dir, linkFile), b)
}

// check is the waiting link the state belongs to.
func check(dir, state string, now time.Time) (link, error) {
	l, err := readLink(dir)
	if err != nil || state == "" || subtle.ConstantTimeCompare([]byte(l.Hash), []byte(hashOf(state))) != 1 {
		return link{}, errRefused
	}
	if !now.Before(l.Expires) {
		return link{}, errExpired
	}
	return l, nil
}

// claim uses the link up and hands GitHub's code to the waiting command.
func claim(dir, state, code string, now time.Time) error {
	if _, err := check(dir, state, now); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, codeFile), []byte(code)); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, linkFile)); err != nil {
		_ = os.Remove(filepath.Join(dir, codeFile))
		return err
	}
	return nil
}

// forget removes the link the command made, if it is still the one waiting.
func forget(dir, state string) {
	if l, err := readLink(dir); err == nil && l.Hash == hashOf(state) {
		_ = os.Remove(filepath.Join(dir, linkFile))
	}
}

// take is the code GitHub sent back, read once; "" while none came.
func take(dir string) string {
	path := filepath.Join(dir, codeFile)
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	_ = os.Remove(path)
	return string(b)
}
