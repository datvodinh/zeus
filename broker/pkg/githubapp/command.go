package githubapp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	orgRE  = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	nameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._-]{0,33}$`)
)

// poll is how often the command looks for GitHub's code.
const poll = 300 * time.Millisecond

// Run is the operator's command (`broker -cmd github-app`): it prints a one-use link on msg, waits for GitHub to
// send the browser back to the broker, exchanges the code for the App, writes the key to KeyFile in the data folder
// (0600) and prints id= and slug= on out for configure. It never prints the key.
func Run(ctx context.Context, cfg Config, org, name string, out, msg io.Writer) error {
	if cfg.Configured {
		return errors.New("this broker has a GitHub App already (BROKER_GITHUB_APP_ID): remove it from OpenBao's secret/broker first to make another")
	}
	if org != "" && !orgRE.MatchString(org) {
		return fmt.Errorf("%q is not a GitHub organization name", org)
	}
	if name == "" {
		name = defaultName("broker", cfg.PublicURL)
	}
	if !nameRE.MatchString(name) {
		return fmt.Errorf("%q is not a GitHub App name: letters, digits, spaces, dots, dashes; at most 34", name)
	}
	state, l, err := begin(cfg.DataDir, link{Org: org, Name: name}, time.Now())
	if err != nil {
		return err
	}
	defer forget(cfg.DataDir, state)
	where := "your GitHub account"
	if org != "" {
		where = "the organization " + org
	}
	open := address(cfg.PublicURL, state)
	_, _ = fmt.Fprintf(msg, "Open this link in a browser signed in to GitHub, and press Create on GitHub's page.\n"+
		"It makes the GitHub App %q in %s:\n\n  %s\n\n(one use; expires in %d minutes)\nWaiting for GitHub…\n",
		name, where, open, int(TTL.Minutes()))
	code, err := wait(ctx, cfg.DataDir, l.Expires)
	if err != nil {
		return err
	}
	app, err := convert(ctx, cfg.APIURL, code)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(cfg.DataDir, KeyFile), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("writing the App's key: %w", err)
	}
	if _, err := f.Write(app.PEM); err != nil {
		_ = f.Close()
		return fmt.Errorf("writing the App's key: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("writing the App's key: %w", err)
	}
	_, _ = fmt.Fprintf(msg, "✓ App %q created (id %d)\n\nInstall it on the repositories projects may use; choose \"Only select repositories\":\n  %s\n",
		app.Slug, app.ID, InstallLink(cfg.WebURL, app.Slug))
	_, err = fmt.Fprintf(out, "id=%d\nslug=%s\n", app.ID, app.Slug)
	return err
}

// wait is GitHub's code once the callback has it, until the link expires.
func wait(ctx context.Context, dir string, until time.Time) (string, error) {
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		if code := take(dir); code != "" {
			return code, nil
		}
		if l, err := readLink(dir); err == nil && l.Expires.Before(until) {
			until = l.Expires
		}
		if !time.Now().Before(until) {
			return "", errors.New("the link expired before GitHub sent the browser back: run the command again")
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-t.C:
		}
	}
}

// address is the link the operator opens for a state.
func address(publicURL, state string) string {
	return strings.TrimRight(publicURL, "/") + NewPath + "?" + url.Values{"state": {state}}.Encode()
}

// defaultName is an App name from the broker's host, as GitHub wants it unique: the operator can change it on
// GitHub's page.
func defaultName(kind, publicURL string) string {
	host := "broker"
	if u, err := url.Parse(publicURL); err == nil && u.Hostname() != "" {
		host = u.Hostname()
	}
	name := kind + " " + strings.ReplaceAll(host, ".", "-")
	if len(name) > 34 {
		name = strings.TrimRight(name[:34], "-")
	}
	return name
}
