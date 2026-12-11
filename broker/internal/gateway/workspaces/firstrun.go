package workspaces

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/fleet"

	"example.com/app/shared/db/gen/store"
)

// SetupLink is the link that claims the first workspace, read from the data folder, while nobody owns it. It never
// makes a token: the broker writes one on its first start.
//
//nolint:gocritic // hugeParam: a command, called once
func SetupLink(ctx context.Context, cfg server.Config) (string, error) {
	cfg.Migrate = false
	raw, err := os.ReadFile(filepath.Join(cfg.DataDir, "owner-setup-token"))
	if err != nil {
		return "", errors.New("no setup token in the data folder yet: start the broker once, then run this again")
	}
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer pool.Close()
	home, err := homeWorkspace(ctx, q)
	if err != nil {
		return "", err
	}
	if id, err := q.WorkspaceOwner(ctx, home); err == nil && id != "" {
		return "", fmt.Errorf("this broker already has an owner: sign in at %s", cfg.PublicURL)
	}
	return setupLink(cfg.PublicURL, strings.TrimSpace(string(raw))), nil
}

// FirstRun is the first-run list for the operator (`broker firstrun`, printed by doctor): the broker's own settings a
// first run needs, then how far the first workspace got. It reads and prints; it sends nothing anywhere.
//
//nolint:gocritic // hugeParam: a command, called once
func FirstRun(ctx context.Context, cfg server.Config) (string, error) {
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
	row, err := q.FirstRun(ctx, home)
	if err != nil {
		return "", err
	}
	r := firstRun{
		started: row.StartedAt.Time, passkeys: row.Passkeys, pairedName: row.PairedName,
		downloads: downloads(cfg.DownloadDir), release: fleet.CheckDownloads(cfg.DownloadDir, cfg.ReleaseKey, cfg.UnsignedDownloads), downloadDir: cfg.DownloadDir, mail: mailHost(cfg.SMTPURL),
		outbox: cfg.MailOutbox, githubApp: cfg.GitHubAppID != "",
	}
	if row.ClaimedAt.Valid {
		r.claimed = row.ClaimedAt.Time
	} else if raw, err := os.ReadFile(filepath.Join(cfg.DataDir, "owner-setup-token")); err == nil {
		r.setupLink = setupLink(cfg.PublicURL, strings.TrimSpace(string(raw)))
	}
	if row.PairedAt.Valid {
		r.paired = row.PairedAt.Time
	}
	if row.ProjectAt.Valid {
		r.project = row.ProjectAt.Time
	}
	return r.render(), nil
}

// homeWorkspace is the first workspace, without making it: a command must not write.
func homeWorkspace(ctx context.Context, q *store.Queries) (string, error) {
	all, err := q.ListWorkspaces(ctx)
	if err != nil {
		return "", err
	}
	for _, ws := range all {
		if ws.SchemaName == homeSchema {
			return ws.ID, nil
		}
	}
	return "", errors.New("this database has no workspace yet: start the broker once")
}

// downloads names the daemon builds in the downloads folder, as os-arch.
func downloads(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".exe")
		if rest, ok := strings.CutPrefix(name, "daemon-"); ok && !e.IsDir() && strings.Count(rest, "-") == 1 {
			out = append(out, rest)
		}
	}
	sort.Strings(out)
	return out
}

// mailHost is the SMTP server's host name, "" when mail is not set.
func mailHost(smtpURL string) string {
	if smtpURL == "" {
		return ""
	}
	if u, err := url.Parse(smtpURL); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return "set"
}

type firstRun struct {
	started, claimed, paired, project time.Time
	passkeys                          int64
	pairedName, setupLink             string
	downloads                         []string
	downloadDir, mail                 string
	githubApp, outbox                 bool
	release                           fleet.DownloadsCheck
}

type step struct {
	done          bool
	label, detail string
	todo, action  string
}

func (r *firstRun) render() string {
	var b strings.Builder
	b.WriteString("Broker\n")
	switch {
	case len(r.downloads) > 0 && r.release.Signed:
		fmt.Fprintf(&b, "  ✓ Daemon downloads: %s\n", strings.Join(r.downloads, ", "))
	case len(r.downloads) > 0 && r.release.Served:
		fmt.Fprintf(&b, "  ! Daemon downloads: %s, unsigned: installs are checked against this broker only, and computers paired now never update themselves.\n", strings.Join(r.downloads, ", "))
		b.WriteString("      Build them with RELEASE_KEY and sign them: docs/product/infrastructure/updates.md\n")
	case len(r.downloads) > 0:
		fmt.Fprintf(&b, "  ! Daemon downloads: %s, not served: %s, so pairing refuses.\n", strings.Join(r.downloads, ", "), r.release.Why)
		b.WriteString("      Sign them (docs/product/infrastructure/updates.md), or allow unsigned ones: -unsigned-downloads (BROKER_UNSIGNED_DOWNLOADS=1)\n")
	case r.downloadDir == "":
		b.WriteString("  ! No downloads folder (-downloads): computers cannot install the daemon\n")
	default:
		b.WriteString("  ! No daemon downloads: computers cannot install the daemon. Build them: mise run downloads\n")
	}
	switch {
	case r.mail != "":
		fmt.Fprintf(&b, "  ✓ Mail via %s\n", r.mail)
	case r.outbox:
		b.WriteString("  ! Mail: not set; sign-in codes go to mail-outbox.jsonl in the data folder (BROKER_MAIL_OUTBOX)\n")
	default:
		b.WriteString("  · Mail: not set, so email sign-in is off; people sign in with passkeys.\n")
		b.WriteString("      Turn it on: mise run configure --smtp\n")
	}
	if r.githubApp {
		b.WriteString("  ✓ GitHub App\n")
	}
	b.WriteString("\n")

	claimed := !r.claimed.IsZero()
	steps := []step{
		{done: true, label: "Stack up"},
		{
			done: claimed, label: "Claimed", detail: since(r.claimed, r.started, "after start"),
			todo: "Claim the broker: open this link and create a passkey", action: r.setupLink,
		},
		{done: r.passkeys > 0, label: "Passkey", detail: plural(r.passkeys, "registered"), todo: "Add a passkey in the app"},
		{
			done: !r.paired.IsZero(), label: "A computer paired", detail: joinDetail(r.pairedName, since(r.paired, r.claimed, "after the claim")),
			todo: "Pair a computer: Add a Machine in the app",
		},
		{done: r.githubApp, label: "GitHub App", todo: "Add the GitHub App", action: "mise run configure --github-app"},
		{done: !r.project.IsZero(), label: "First project", detail: since(r.project, r.claimed, "after the claim"), todo: "Create a project"},
	}
	done := 0
	for _, s := range steps {
		if s.done {
			done++
		}
	}
	if done == len(steps) {
		fmt.Fprintf(&b, "✓ First run done: first project %s\n", since(r.project, r.claimed, "after the claim"))
		return b.String()
	}
	fmt.Fprintf(&b, "%-52s%d of %d\n", "First run", done, len(steps))
	next := true
	for _, s := range steps {
		switch {
		case s.done:
			line := "  ✓ " + s.label
			if s.detail != "" {
				line = fmt.Sprintf("%-47s%s", line, s.detail)
			}
			b.WriteString(line + "\n")
		case next:
			next = false
			fmt.Fprintf(&b, "  → %s\n", s.todo)
			if s.action != "" {
				fmt.Fprintf(&b, "      %s\n", s.action)
			}
		default:
			line := "  · " + s.todo
			if s.action != "" && !strings.Contains(s.action, "#setup=") {
				line = fmt.Sprintf("%-28s%s", line, s.action)
			}
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

// since says how long after from a step was done, "" when either is unknown.
func since(at, from time.Time, what string) string {
	if at.IsZero() || from.IsZero() {
		return ""
	}
	d := max(at.Sub(from), 0)
	switch {
	case d < time.Minute:
		return "less than a minute " + what
	case d < time.Hour:
		return fmt.Sprintf("%d min %s", int(d.Minutes()), what)
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h %s", int(d.Hours()), what)
	}
	return fmt.Sprintf("%d days %s", int(d.Hours()/24), what)
}

func plural(n int64, what string) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d %s", n, what)
}

func joinDetail(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}
