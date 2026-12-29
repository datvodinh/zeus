package githubapp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SecretFile is where the command writes the sign-in App's client secret, in the data folder.
const SecretFile = "github-sign-in.secret" //nolint:gosec // G101: a file name

// RunSignIn is the operator's command (`broker -cmd github-sign-in`): it prints a one-use link on msg, waits for
// GitHub, writes the App's client secret to SecretFile (0600) and prints client_id= on out. It returns whose account
// made the App; with login, an App made by another account is refused. It never prints the secret.
func RunSignIn(ctx context.Context, cfg Config, login, name string, out, msg io.Writer) (Account, error) {
	if cfg.Configured {
		return Account{}, errors.New("this broker signs people in with GitHub already (BROKER_GITHUB_CLIENT_ID)")
	}
	if login != "" && !orgRE.MatchString(login) {
		return Account{}, fmt.Errorf("%q is not a GitHub account name", login)
	}
	if name == "" {
		name = defaultName("sign-in", cfg.PublicURL)
	}
	if !nameRE.MatchString(name) {
		return Account{}, fmt.Errorf("%q is not a GitHub App name: letters, digits, spaces, dots, dashes; at most 34", name)
	}
	state, l, err := begin(cfg.DataDir, link{Name: name, SignIn: true}, time.Now())
	if err != nil {
		return Account{}, err
	}
	defer forget(cfg.DataDir, state)
	_, _ = fmt.Fprintf(msg, "Open this link in a browser signed in to GitHub, and press Create on GitHub's page.\n"+
		"It makes the GitHub App %q, which only signs people in. Your GitHub account then opens the owner's account here:\n\n  %s\n\n"+
		"(one use; expires in %d minutes; give it to nobody else)\nWaiting for GitHub…\n", name, address(cfg.PublicURL, state), int(TTL.Minutes()))
	code, err := wait(ctx, cfg.DataDir, l.Expires)
	if err != nil {
		return Account{}, err
	}
	app, err := convert(ctx, cfg.APIURL, code)
	if err != nil {
		return Account{}, err
	}
	undo := deleteLink(cfg.WebURL, "", app.Slug)
	if app.ClientID == "" || app.Secret == "" || app.Owner.ID <= 0 || app.Owner.Type != "User" {
		return Account{}, fmt.Errorf("GitHub's answer for the App has no client id, no secret or no person who owns it: delete the App (%s) and run the command again", undo)
	}
	if login != "" && !strings.EqualFold(login, app.Owner.Login) {
		return Account{}, fmt.Errorf("the GitHub account %s made the App, not %s: delete it (%s) and run the command again", app.Owner.Login, login, undo)
	}
	if err := writeFile(filepath.Join(cfg.DataDir, SecretFile), []byte(app.Secret)); err != nil {
		return Account{}, fmt.Errorf("writing the App's client secret: %w", err)
	}
	if _, err := fmt.Fprintf(out, "client_id=%s\n", app.ClientID); err != nil {
		_ = os.Remove(filepath.Join(cfg.DataDir, SecretFile))
		return Account{}, err
	}
	_, _ = fmt.Fprintf(msg, "✓ App %q created by %s\n", app.Slug, app.Owner.Login)
	return app.Owner, nil
}
