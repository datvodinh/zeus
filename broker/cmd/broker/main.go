// Command broker is the broker: gateway, pairing, registry, event log, approvals, placement and scheduler.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"example.com/app/broker/internal/gateway/workspaces"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/fleet"
	"example.com/app/broker/pkg/githubapp"
	"example.com/app/broker/pkg/media"
	"example.com/app/shared/common"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// keysInFiles, when set at link time (-X main.keysInFiles=1), builds a broker that starts without OpenBao, as a
// release before did. Only an end-to-end test builds one, to make the data folder such a broker left.
var keysInFiles string

func main() {
	// The stack's media container runs the media process from this same image.
	if len(os.Args) > 1 && os.Args[1] == "media" {
		if err := media.Main(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "media:", err)
			os.Exit(1)
		}
		return
	}
	// Secrets an OpenBao Agent wrote out for this start; what the environment already sets wins.
	if err := loadEnvFile(os.Getenv("BROKER_ENV_FILE")); err != nil {
		fmt.Fprintln(os.Stderr, "broker:", err)
		os.Exit(1)
	}
	var cfg server.Config
	flag.StringVar(&cfg.DataDir, "data", env("BROKER_DATA_DIR", "./data"), "directory for keys and tokens")
	flag.StringVar(&cfg.DatabaseURL, "db", env("DATABASE_URL", "postgres://app:app-dev@127.0.0.1:54330/app?sslmode=disable"), "Postgres URL")
	flag.StringVar(&cfg.HTTPAddr, "http", env("BROKER_HTTP_ADDR", "127.0.0.1:8080"), "app, auth and coordinator listener")
	flag.StringVar(&cfg.DaemonAddr, "daemon", env("BROKER_DAEMON_ADDR", "127.0.0.1:8443"), "pairing and daemon TLS listener")
	flag.StringVar(&cfg.MetricsAddr, "metrics", env("BROKER_METRICS_ADDR", ""), "Prometheus metrics listener (host:port, off unless set): keep it off the public address")
	flag.StringVar(&cfg.PublicURL, "public-url", env("BROKER_PUBLIC_URL", "http://localhost:8080"), "app origin (passkey relying party)")
	flag.StringVar(&cfg.DaemonURL, "daemon-url", env("BROKER_DAEMON_URL", "https://localhost:8443"), "URL machines use to reach the daemon listener")
	flag.StringVar(&cfg.EditorURL, "editor-url", env("BROKER_EDITOR_URL", ""), "origin editors (VS Code on your computers) are shown on: another host name than public-url that reaches the same listener (off unless set)")
	flag.StringVar(&cfg.ContentURL, "content-url", env("BROKER_CONTENT_URL", ""), "origin artifacts' html pages run on: another host name than public-url that reaches the same listener (default: public-url's, under /c/)")
	flag.StringVar(&cfg.LibSource, "lib-source", env("BROKER_LIB_SOURCE", ""), "where the libraries artifacts' pages may load are fetched from, each file once and kept only when its bytes are the pinned ones (default: the npm registry's CDN)")
	flag.BoolVar(&cfg.TLS.On, "tls", os.Getenv("BROKER_TLS") == "1", "serve HTTPS itself, with certificates from Let's Encrypt for the public and editor host names")
	flag.StringVar(&cfg.TLS.HTTPSAddr, "https", env("BROKER_HTTPS_ADDR", ":443"), "HTTPS listener, with -tls")
	flag.StringVar(&cfg.TLS.ACMEAddr, "acme-http", env("BROKER_ACME_HTTP_ADDR", ":80"), "listener for the ACME HTTP-01 challenge and the redirect to HTTPS, with -tls")
	flag.StringVar(&cfg.TLS.Email, "acme-email", env("BROKER_ACME_EMAIL", ""), "contact for certificate expiry notices")
	flag.StringVar(&cfg.TLS.Directory, "acme-directory", env("BROKER_ACME_DIRECTORY", ""), "ACME server's directory URL (Let's Encrypt when empty)")
	flag.StringVar(&cfg.TLS.CAFile, "acme-ca", env("BROKER_ACME_CA_FILE", ""), "PEM bundle to trust for a private ACME server")
	flag.StringVar(&cfg.WebURL, "web-url", env("BROKER_WEB_URL", ""), "web server that serves the web app (http://host:port): everything outside /v1 is passed to it")
	flag.StringVar(&cfg.DownloadDir, "downloads", env("BROKER_DOWNLOAD_DIR", ""), "daemon binaries for the install scripts")
	releaseKey := flag.String("release-key", env("BROKER_RELEASE_KEY", common.ReleaseKey), "base64 ed25519 public key daemon releases are signed with: only a release it checks is served and offered")
	flag.StringVar(&cfg.ReleaseURL, "release-url", env("BROKER_RELEASE_URL", ""), "where the signed daemons of this broker's own version are fetched from, with {version} in it (default: the version's GitHub release, for the release key built in); off fetches none")
	flag.BoolVar(&cfg.UnsignedDownloads, "unsigned-downloads", os.Getenv("BROKER_UNSIGNED_DOWNLOADS") == "1", "serve daemon downloads that have no signed release; the install scripts check them against this broker only")
	trusted := flag.String("trusted-proxy", env("BROKER_TRUSTED_PROXY", ""), "comma-separated addresses or CIDRs of proxies in front of the broker, whose X-Forwarded-For names the address a sign-in came from")
	flag.BoolVar(&cfg.Migrate, "migrate", env("BROKER_MIGRATE", "1") == "1", "run migrations on start")
	flag.DurationVar(&cfg.HeartbeatEvery, "heartbeat", dur("BROKER_HEARTBEAT", 15*time.Second), "daemon heartbeat interval")
	flag.DurationVar(&cfg.MoveAfter, "move-after", dur("BROKER_MOVE_AFTER", time.Minute), "move runs off a machine offline this long")
	flag.StringVar(&cfg.Media.API, "media-api", env("BROKER_MEDIA_API", ""), "the remote desktop's media process: its internal API (empty: stills only)")
	flag.StringVar(&cfg.Media.Token, "media-token", env("BROKER_MEDIA_TOKEN", ""), "the media process's API token")
	flag.StringVar(&cfg.Media.Host, "media-host", env("BROKER_MEDIA_HOST", ""), "the host name computers and apps reach the media process on")
	flag.IntVar(&cfg.Media.ComputersPort, "media-computers-port", intEnv("BROKER_MEDIA_COMPUTERS_PORT", 4443), "the media process's UDP port for computers' QUIC links")
	flag.IntVar(&cfg.Media.TURNPort, "media-turn-port", intEnv("BROKER_MEDIA_TURN_PORT", 3478), "the media process's TURN port")
	flag.DurationVar(&cfg.HandBack, "hand-back", dur("BROKER_HAND_BACK", 120*time.Second), "hand a desktop back this long after the driving app goes to the background or quiet")
	flag.DurationVar(&cfg.Retention, "retention", dur("BROKER_RETENTION", 30*24*time.Hour), "keep raw deltas and terminal chunks this long")
	flag.BoolVar(&cfg.Workspaces, "workspaces", os.Getenv("BROKER_WORKSPACES") != "0", "serve the workspaces made with `broker workspace add` beside the first one")
	flag.DurationVar(&cfg.WorkspaceIdle, "workspace-idle", dur("BROKER_WORKSPACE_IDLE", 10*time.Minute), "close a workspace beside the first this long after its last app or computer left; it opens again on the next")
	flag.DurationVar(&cfg.StandbyEvery, "standby-every", dur("BROKER_STANDBY_EVERY", 30*time.Second), "copy a project that changed to its standby computer at most this often")
	flag.DurationVar(&cfg.StandbyAfter, "standby-after", dur("BROKER_STANDBY_AFTER", 2*time.Minute), "a project's standby computer takes it over once its own computer was away this long")
	flag.DurationVar(&cfg.BackupEvery, "backup-every", dur("BROKER_BACKUP_EVERY", 10*time.Minute), "back up a project that changed at most this often, once a backup key is set")
	flag.Int64Var(&cfg.BackupMaxBytes, "backup-max", num("BROKER_BACKUP_MAX_BYTES", 4<<30), "largest sealed project backup kept; a bigger one leaves the one before")
	flag.DurationVar(&cfg.RelayTimeout, "relay-timeout", dur("BROKER_RELAY_TIMEOUT", 15*time.Second), "how long a project's computer has to answer a relayed call")
	flag.DurationVar(&cfg.StuckAfter, "stuck-after", dur("BROKER_STUCK_AFTER", time.Minute), "start over once nothing every request needs has come for this long (0: never)")
	flag.DurationVar(&cfg.ApprovalTTL, "approval-ttl", dur("BROKER_APPROVAL_TTL", 30*time.Minute), "how long an approval waits")
	flag.DurationVar(&cfg.QuestionWait, "question-wait", dur("BROKER_QUESTION_WAIT", 2*time.Minute), "how long ask_user waits for a quick answer")
	flag.DurationVar(&cfg.ScheduleJitter, "schedule-jitter", dur("BROKER_SCHEDULE_JITTER", time.Minute), "random delay for schedules due on the hour")
	flag.DurationVar(&cfg.ScheduleRetryBackoff, "schedule-retry", dur("BROKER_SCHEDULE_RETRY", 30*time.Second), "delay before retrying a failed scheduled run")
	flag.DurationVar(&cfg.PullPoll, "pull-poll", dur("BROKER_PULL_POLL", time.Minute), "ask GitHub about an open pull request this often while an app shows a chat that names it")
	flag.DurationVar(&cfg.PullIdle, "pull-idle", dur("BROKER_PULL_IDLE", 10*time.Minute), "ask GitHub about an open pull request this often otherwise")
	flag.Int64Var(&cfg.CheckpointMaxBytes, "checkpoint-max", num("BROKER_CHECKPOINT_MAX_BYTES", 200<<20), "largest checkpoint a move carries; bigger asks to push a work branch")
	flag.DurationVar(&cfg.CheckpointKeep, "checkpoint-keep", dur("BROKER_CHECKPOINT_KEEP", 7*24*time.Hour), "keep a resolved thread's checkpoints this long")
	flag.StringVar(&cfg.VaultKeys.Addr, "bao", env("BROKER_BAO_ADDR", ""), "OpenBao address (required): connector values in its key-value store, the machine CA's key and the keys that seal the broker's key files in its Transit engine")
	flag.StringVar(&cfg.VaultKeys.TokenFile, "bao-token-file", env("BROKER_BAO_TOKEN_FILE", ""), "file holding the broker's OpenBao token")
	flag.StringVar(&cfg.VaultKeys.Mount, "bao-transit", env("BROKER_BAO_TRANSIT", "transit"), "where OpenBao's Transit engine is mounted")
	flag.StringVar(&cfg.VaultKeys.KV, "bao-kv", env("BROKER_BAO_KV", "secret"), "where OpenBao's key-value store (KV v2) is mounted: each workspace's connectors are kept under workspaces/<id>/")
	flag.StringVar(&cfg.Blobs.Endpoint, "s3", env("BROKER_S3_ENDPOINT", ""), "S3 server URL: keep sealed blobs in a bucket instead of the data folder")
	flag.StringVar(&cfg.Blobs.Bucket, "s3-bucket", env("BROKER_S3_BUCKET", ""), "the bucket for sealed blobs")
	flag.StringVar(&cfg.Blobs.Region, "s3-region", env("BROKER_S3_REGION", ""), "the bucket's region (us-east-1 when empty)")
	flag.StringVar(&cfg.Workers.Public, "s3-public", env("BROKER_S3_PUBLIC_ENDPOINT", ""), "the S3 server's URL as workers reach it, to mount the projects' assets (-s3 when empty)")
	flag.StringVar(&cfg.Workers.IAM, "s3-iam", env("BROKER_S3_IAM_ENDPOINT", ""), "the S3 server's IAM API, where the broker makes each worker's keys (-s3 when empty, as SeaweedFS serves it)")
	cfg.KeysInFiles = keysInFiles != ""
	cfg.Blobs.AccessKey = os.Getenv("BROKER_S3_ACCESS_KEY")
	cfg.Blobs.SecretKey = os.Getenv("BROKER_S3_SECRET_KEY")
	// A bucket with no IAM API: one key every worker mounts the assets with.
	cfg.Workers.Key.AccessKey = os.Getenv("BROKER_S3_WORKER_ACCESS_KEY")
	cfg.Workers.Key.SecretKey = os.Getenv("BROKER_S3_WORKER_SECRET_KEY")
	// Sign-in providers switch on when configured. Secrets come from the environment only.
	cfg.SMTPURL = os.Getenv("BROKER_SMTP_URL")
	cfg.MailFrom = env("BROKER_MAIL_FROM", "")
	flag.BoolVar(&cfg.MailOutbox, "mail-outbox", os.Getenv("BROKER_MAIL_OUTBOX") == "1", "without SMTP, turn email sign-in on and write its codes to mail-outbox.jsonl in the data folder; without either, email sign-in is off")
	cfg.GitHubClientID = os.Getenv("BROKER_GITHUB_CLIENT_ID")
	cfg.GitHubClientSecret = os.Getenv("BROKER_GITHUB_CLIENT_SECRET")
	cfg.GitHubWebURL = os.Getenv("BROKER_GITHUB_WEB_URL")
	cfg.GitHubAPIURL = os.Getenv("BROKER_GITHUB_API_URL")
	cfg.GitHubAppID = os.Getenv("BROKER_GITHUB_APP_ID")
	cfg.GitHubAppKeyFile = os.Getenv("BROKER_GITHUB_APP_KEY_FILE")
	cfg.GitHubAppKeyB64 = os.Getenv("BROKER_GITHUB_APP_KEY_B64")
	cfg.AppleClientID = os.Getenv("BROKER_APPLE_CLIENT_ID")
	cfg.AppleTeamID = os.Getenv("BROKER_APPLE_TEAM_ID")
	cfg.AppleKeyID = os.Getenv("BROKER_APPLE_KEY_ID")
	cfg.AppleKeyFile = os.Getenv("BROKER_APPLE_KEY_FILE")
	cfg.AppleURL = os.Getenv("BROKER_APPLE_URL")
	for id := range strings.SplitSeq(os.Getenv("BROKER_APPLE_APP_IDS"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			cfg.AppIDs = append(cfg.AppIDs, id)
		}
	}
	cfg.APNsKeyFile = os.Getenv("BROKER_APNS_KEY_FILE")
	cfg.APNsKeyID = os.Getenv("BROKER_APNS_KEY_ID")
	cfg.APNsTeamID = os.Getenv("BROKER_APNS_TEAM_ID")
	cfg.APNsURL = os.Getenv("BROKER_APNS_URL")
	version := flag.Bool("version", false, "print the version")
	command := flag.String("cmd", "", "run one operator command (setup-link, owner-link, firstrun, github-app, github-sign-in) and exit; a broker that does not know this flag exits too")
	ghOrg := flag.String("github-org", "", "with -cmd github-app: the organization the App is made in (your own account when empty)")
	ghName := flag.String("github-app-name", "", "with -cmd github-app and github-sign-in: the App's name (GitHub's page lets you change it)")
	ghLogin := flag.String("github-login", "", "with -cmd github-sign-in: the only GitHub account that may make the App and be linked to the owner")
	flag.Parse()
	if *version {
		fmt.Println("broker", common.Version)
		return
	}
	if flag.Arg(0) == "health" {
		// The container's health check: the image has no shell and no curl.
		check := health
		if flag.Arg(1) == "-end" {
			check = healthOrEnd
		}
		if err := check(cfg.HTTPAddr); err != nil {
			fmt.Fprintln(os.Stderr, "broker:", err)
			os.Exit(1)
		}
		return
	}
	if (cfg.Blobs.Endpoint == "") != (cfg.Blobs.Bucket == "") {
		fmt.Fprintln(os.Stderr, "broker: -s3 and -s3-bucket go together (BROKER_S3_ENDPOINT, BROKER_S3_BUCKET)")
		os.Exit(1)
	}
	if err := metricsApart(&cfg); err != nil {
		fmt.Fprintln(os.Stderr, "broker:", err)
		os.Exit(1)
	}
	if cfg.TLS.On && !strings.HasPrefix(cfg.PublicURL, "https://") {
		fmt.Fprintln(os.Stderr, "broker: -tls needs an https:// -public-url (BROKER_PUBLIC_URL): its host name is what the certificate is for")
		os.Exit(1)
	}
	if *releaseKey != "" {
		k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(*releaseKey))
		if err != nil || len(k) != ed25519.PublicKeySize {
			fmt.Fprintln(os.Stderr, "broker: -release-key (BROKER_RELEASE_KEY) is not a base64 ed25519 public key")
			os.Exit(1)
		}
		cfg.ReleaseKey = k
	}
	cfg.ReleaseURL = fleet.ReleaseURL(cfg.ReleaseURL, *releaseKey)
	cfg.FetchedDir = fleet.FetchedDir(cfg.DataDir, cfg.ReleaseURL, common.Version, cfg.ReleaseKey)
	var err error
	if cfg.TrustedProxies, err = proxies(*trusted); err != nil {
		fmt.Fprintln(os.Stderr, "broker: -trusted-proxy (BROKER_TRUSTED_PROXY):", err)
		os.Exit(1)
	}
	if cfg.VaultKeys.Addr != "" && cfg.VaultKeys.TokenFile == "" {
		fmt.Fprintln(os.Stderr, "broker: -bao needs -bao-token-file (BROKER_BAO_TOKEN_FILE)")
		os.Exit(1)
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cmd := flag.Arg(0)
	if *command != "" {
		cmd = *command
	}
	if cmd == "setup-link" || cmd == "owner-link" || cmd == "firstrun" {
		// The operator's first run: the claim link again, how far the first run got (doctor prints it), and a link
		// that lets the owner add a new passkey.
		run := workspaces.FirstRun
		switch cmd {
		case "setup-link":
			run = workspaces.SetupLink
		case "owner-link":
			run = workspaces.OwnerLink
		}
		out, err := run(ctx, cfg)
		stop()
		if err != nil {
			fmt.Fprintln(os.Stderr, "broker:", err)
			os.Exit(1)
		}
		fmt.Print(strings.TrimSuffix(out, "\n") + "\n")
		return
	}
	if cmd == "github-app" {
		// The broker's GitHub App from GitHub's manifest flow; the key goes to the data folder, never to stdout.
		err := githubapp.Run(ctx, githubapp.Config{
			DataDir: cfg.DataDir, PublicURL: cfg.PublicURL, WebURL: cfg.GitHubWebURL, APIURL: cfg.GitHubAPIURL,
			Configured: cfg.GitHubAppID != "",
		}, *ghOrg, *ghName, os.Stdout, os.Stderr)
		stop()
		if err != nil {
			fmt.Fprintln(os.Stderr, "broker:", err)
			os.Exit(1)
		}
		return
	}
	if cmd == "github-sign-in" {
		err := workspaces.GitHubSignIn(ctx, cfg, *ghLogin, *ghName, os.Stdout, os.Stderr)
		stop()
		if err != nil {
			fmt.Fprintln(os.Stderr, "broker:", err)
			os.Exit(1)
		}
		return
	}
	if flag.Arg(0) == "workspace" && flag.Arg(1) == "add" {
		// The operator makes a workspace: the link it prints claims it, once.
		link, err := workspaces.Add(ctx, cfg, flag.Arg(2))
		if err != nil {
			logger.Error("workspace add", "err", err)
			stop()
			os.Exit(1)
		}
		fmt.Println(link)
		return
	}
	if flag.Arg(0) == "workspace" && (flag.Arg(1) == "remove" || flag.Arg(1) == "list") {
		err := workspaceCommand(ctx, cfg, flag.Args()[1:], logger)
		stop()
		if err != nil {
			fmt.Fprintln(os.Stderr, "broker:", err)
			os.Exit(1)
		}
		return
	}
	if cmd != "" || flag.NArg() > 0 {
		// A command this broker does not know must not start a second broker beside the running one.
		name := *command
		if name == "" {
			name = strings.Join(flag.Args(), " ")
		}
		fmt.Fprintf(os.Stderr, "broker: unknown command %q (health, workspace add, workspace list, workspace remove, setup-link, owner-link, firstrun, github-app, github-sign-in)\n", name)
		stop()
		os.Exit(2)
	}
	s, err := workspaces.New(ctx, cfg, logger)
	if err != nil {
		logger.Error("start", "err", err)
		stop()
		os.Exit(1)
	}
	s.Restart = reexec
	s.Stuck = startOver
	if err := s.Run(ctx); err != nil {
		logger.Error("run", "err", err)
		os.Exit(1)
	}
}

func dur(k string, d time.Duration) time.Duration {
	if v, err := time.ParseDuration(os.Getenv(k)); err == nil {
		return v
	}
	return d
}

func num(k string, d int64) int64 {
	if v, err := strconv.ParseInt(os.Getenv(k), 10, 64); err == nil && v > 0 {
		return v
	}
	return d
}

func intEnv(k string, d int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return n
	}
	return d
}
