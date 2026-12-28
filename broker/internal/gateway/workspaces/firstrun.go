package workspaces

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/fleet"
	"example.com/app/shared/common"
	"example.com/app/shared/db/gen/store"
)

// SetupLink is the link that claims the first workspace, read from the data folder, while nobody owns it. It never
// makes a token: the broker writes one on its first start.
//
//nolint:gocritic // hugeParam: a command, called once
func SetupLink(ctx context.Context, cfg server.Config) (string, error) {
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
	if id, err := q.WorkspaceOwner(ctx, home); err == nil && id != "" {
		return "", fmt.Errorf("this broker already has an owner: sign in at %s", cfg.PublicURL)
	}
	tok, err := readSetupToken(ctx, cfg.DataDir, tokenSealerFor(&cfg, home))
	if err != nil {
		return "", fmt.Errorf("no setup token in the data folder yet: start the broker once, then run this again (%w)", err)
	}
	return setupLink(cfg.PublicURL, tok), nil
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
	installs := cfg.Installs()
	r := firstRun{
		started: row.StartedAt.Time, passkeys: row.Passkeys, pairedName: row.PairedName,
		downloads: downloads(cfg.DownloadDir), release: fleet.CheckDownloads(&installs), downloadDir: cfg.DownloadDir, mail: mailHost(cfg.SMTPURL),
		version: common.Version, fetches: cfg.FetchedDir != "",
		outbox: cfg.MailOutbox, githubApp: cfg.GitHubAppID != "",
	}
	if row.ClaimedAt.Valid {
		r.claimed = row.ClaimedAt.Time
	} else if tok, err := readSetupToken(ctx, cfg.DataDir, tokenSealerFor(&cfg, home)); err == nil {
		r.setupLink = setupLink(cfg.PublicURL, tok)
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
	// version is the broker's own, and fetches that it gets the daemons of that version itself.
	version string
	fetches bool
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
	case r.release.Signed:
		fmt.Fprintf(&b, "  ✓ Daemon downloads: %s\n", strings.Join(r.release.Names, ", "))
	case len(r.downloads) > 0 && r.release.Served:
		fmt.Fprintf(&b, "  ! Daemon downloads: %s, unsigned: installs are checked against this broker only, and machines paired now never update themselves.\n", strings.Join(r.downloads, ", "))
		b.WriteString("      Build them with RELEASE_KEY and sign them: docs/product/infrastructure/updates.md\n")
	case len(r.downloads) > 0:
		fmt.Fprintf(&b, "  ! Daemon downloads: %s, not served: %s, so pairing refuses.\n", strings.Join(r.downloads, ", "), r.release.Why)
		b.WriteString("      Sign them (docs/product/infrastructure/updates.md), or allow unsigned ones: -unsigned-downloads (BROKER_UNSIGNED_DOWNLOADS=1)\n")
	case r.downloadDir == "":
		b.WriteString("  ! No downloads folder (-downloads): machines cannot install the daemon\n")
	default:
		b.WriteString("  ! No daemon downloads: machines cannot install the daemon. Build them: mise run downloads\n")
	}
	b.WriteString(r.behind())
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
			todo: "Set up your server: open this link and create a passkey", action: r.setupLink,
		},
		{done: r.passkeys > 0, label: "Passkey", detail: plural(r.passkeys, "registered"), todo: "Add a passkey in the app"},
		{
			done: !r.paired.IsZero(), label: "A machine paired", detail: joinDetail(r.pairedName, since(r.paired, r.claimed, "after the claim")),
			todo: "Pair a machine: Add a Machine in the app",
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

// behind says that the workers are not kept at the broker's version, and what that waits for.
func (r *firstRun) behind() string {
	if _, ok := common.ParseVersion(r.version); !ok || r.release.Signed && !common.NewerVersion(r.version, r.release.Version) {
		return ""
	}
	has := "no signed daemons"
	if r.release.Signed {
		has = "the daemons of " + r.release.Version
	}
	out := fmt.Sprintf("  ! Workers are not updated to this broker's version: it is %s and has %s.\n", r.version, has)
	if r.fetches {
		return out + "      It fetches them once that release is signed: docs/product/infrastructure/updates.md\n"
	}
	return out + "      Put the signed release in the downloads folder: docs/product/infrastructure/updates.md\n"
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
