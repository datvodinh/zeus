package fleet

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// InstallConfig is where the daemon is downloaded from and where it connects.
type InstallConfig struct {
	PublicURL, DaemonURL, DownloadDir string
}

// Installs serves the daemon install scripts and downloads, and offers the signed release to connected daemons.
type Installs struct {
	cfg    InstallConfig
	q      *store.Queries
	online *computers.Online
	logger *slog.Logger
	// releaseAt is when the signed release in the downloads folder last changed (housekeeping goroutine only).
	releaseAt time.Time
}

func NewInstalls(cfg InstallConfig, q *store.Queries, online *computers.Online, logger *slog.Logger) *Installs {
	return &Installs{cfg: cfg, q: q, online: online, logger: logger}
}

// The pairing screen shows one command per OS. It downloads the daemon from this broker (Config.DownloadDir holds
// daemon-<os>-<arch>[.exe]), pairs with the setup code, then starts the daemon.

const installSh = `#!/bin/sh
# curl -fsSL {{PUBLIC}}/v1/install.sh | sh -s -- <setup-code>
set -eu
code="${1:?setup code}"
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; esac
dir="${INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$dir" "$HOME/.local/state"
echo "Downloading the daemon for $os/$arch"
curl -fsSL "{{PUBLIC}}/v1/download/daemon-$os-$arch" -o "$dir/daemon.tmp"
chmod +x "$dir/daemon.tmp"
mv "$dir/daemon.tmp" "$dir/daemon"
"$dir/daemon" pair "{{DAEMON}}" "$code"
nohup "$dir/daemon" run >"$HOME/.local/state/daemon.log" 2>&1 &
echo "Daemon running"
`

const installPs1 = `# $env:SETUP_CODE='<setup-code>'; irm {{PUBLIC}}/v1/install.ps1 | iex
$ErrorActionPreference = 'Stop'
if (-not $env:SETUP_CODE) { throw 'Set $env:SETUP_CODE to the setup code first' }
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$dir = Join-Path $env:LOCALAPPDATA 'daemon'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$exe = Join-Path $dir 'daemon.exe'
Get-Process -Name daemon -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } | Stop-Process -Force
Write-Output "Downloading the daemon for windows/$arch"
Invoke-WebRequest -UseBasicParsing "{{PUBLIC}}/v1/download/daemon-windows-$arch.exe" -OutFile "$exe.tmp"
Move-Item -Force "$exe.tmp" $exe
& $exe pair "{{DAEMON}}" $env:SETUP_CODE
if ($LASTEXITCODE -ne 0) { throw 'Pairing did not finish' }
Start-Process -WindowStyle Hidden -FilePath $exe -ArgumentList 'run' -RedirectStandardError (Join-Path $dir 'daemon.log') -RedirectStandardOutput (Join-Path $dir 'daemon.out.log')
Write-Output 'Daemon running'
`

var downloadName = regexp.MustCompile(`^daemon-[a-z]+-[a-z0-9]+(\.exe)?$`)

func (s *Installs) text(t string) string {
	return strings.NewReplacer("{{PUBLIC}}", strings.TrimRight(s.cfg.PublicURL, "/"), "{{DAEMON}}", strings.TrimRight(s.cfg.DaemonURL, "/")).Replace(t)
}

func (s *Installs) Script(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/x-shellscript")
	_, _ = w.Write([]byte(s.text(installSh)))
}

func (s *Installs) PowerShell(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(s.text(installPs1)))
}

func (s *Installs) Download(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if s.cfg.DownloadDir == "" || !downloadName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	p := filepath.Join(s.cfg.DownloadDir, name)
	if _, err := os.Stat(p); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeFile(w, r, p)
}

// PairCommands are the one-liners for a setup code, keyed by OS.
func (s *Installs) PairCommands(code string) (unix, windows string) {
	pub := strings.TrimRight(s.cfg.PublicURL, "/")
	return "curl -fsSL " + pub + "/v1/install.sh | sh -s -- " + code,
		"$env:SETUP_CODE='" + code + "'; irm " + pub + "/v1/install.ps1 | iex"
}

// signedRelease reads the signed release in the downloads folder, as the release tool wrote it. The broker never checks
// or makes signatures: daemons check them against the key they pinned at install.
func (s *Installs) signedRelease() (version string, manifest, sig []byte, at time.Time) {
	if s.cfg.DownloadDir == "" {
		return
	}
	p := filepath.Join(s.cfg.DownloadDir, "release.json")
	fi, err := os.Stat(p)
	if err != nil {
		return
	}
	manifest, err = os.ReadFile(p)
	if err != nil {
		return
	}
	sig, err = os.ReadFile(p + ".sig")
	if err != nil {
		return "", nil, nil, time.Time{}
	}
	var r struct {
		Version string `json:"version"`
	}
	_ = json.Unmarshal(manifest, &r)
	return r.Version, manifest, sig, fi.ModTime()
}

// OfferUpdate tells a daemon about the release when it runs another version; the daemon decides.
func (s *Installs) OfferUpdate(ctx context.Context, d *computers.Machine, running string) {
	v, manifest, sig, _ := s.signedRelease()
	if v == "" || v == running {
		return
	}
	s.logger.Info("offering update", "machine", d.ID, "from", running, "to", v)
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DaemonUpdate{DaemonUpdate: &pb.DaemonUpdate{Manifest: manifest, Signature: sig}}})
}

// ReleaseTick offers a newly placed release to every connected daemon.
func (s *Installs) ReleaseTick(ctx context.Context) {
	_, _, _, at := s.signedRelease()
	if at.IsZero() || !at.After(s.releaseAt) {
		return
	}
	first := s.releaseAt.IsZero()
	s.releaseAt = at
	if first {
		return
	}
	for _, d := range s.online.All() {
		if m, err := s.q.GetMachine(ctx, d.ID); err == nil {
			s.OfferUpdate(ctx, d, m.Version)
		}
	}
}
