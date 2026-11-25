package broker

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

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
log="$HOME/.local/state/daemon.log"
sidecar_plist=""
sidecar_unit=""
if [ -n "${DAEMON_SIDECAR:-}" ]; then
  sidecar_plist="<key>DAEMON_SIDECAR</key><string>$DAEMON_SIDECAR</string>"
  sidecar_unit="Environment=\"DAEMON_SIDECAR=$DAEMON_SIDECAR\""
fi
if [ "$os" = darwin ]; then
  plist="$HOME/Library/LaunchAgents/daemon.agent.plist"
  mkdir -p "$HOME/Library/LaunchAgents"
  cat >"$plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>daemon.agent</string>
<key>ProgramArguments</key><array><string>$dir/daemon</string><string>run</string></array>
<key>EnvironmentVariables</key><dict><key>DAEMON_SERVICE</key><string>1</string><key>PATH</key><string>$PATH</string>$sidecar_plist</dict>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>StandardOutPath</key><string>$log</string>
<key>StandardErrorPath</key><string>$log</string>
</dict></plist>
PLIST
  launchctl bootout "gui/$(id -u)/daemon.agent" 2>/dev/null || true
  launchctl bootstrap "gui/$(id -u)" "$plist"
  echo "Daemon running (starts again at login)"
elif command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
  units="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
  mkdir -p "$units"
  cat >"$units/daemon.service" <<UNIT
[Unit]
Description=Agent daemon
After=network-online.target

[Service]
ExecStart=$dir/daemon run
Environment=DAEMON_SERVICE=1
Environment="PATH=$PATH"
$sidecar_unit
Restart=always
RestartSec=5
StandardOutput=append:$log
StandardError=append:$log

[Install]
WantedBy=default.target
UNIT
  systemctl --user daemon-reload
  systemctl --user enable --now daemon.service
  if loginctl enable-linger "$(id -un)" 2>/dev/null; then
    echo "Daemon running (starts again at boot)"
  else
    echo "Daemon running (starts again at login; to start it at boot, run: sudo loginctl enable-linger $(id -un))"
  fi
else
  nohup "$dir/daemon" run >"$log" 2>&1 &
  echo "Daemon running (no service manager found: after a reboot, start it with: $dir/daemon run)"
fi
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
$log = Join-Path $dir 'daemon.log'
$run = Join-Path $dir 'run.cmd'
Set-Content -Path $run -Encoding ASCII -Value ('@set DAEMON_SERVICE=1' + [Environment]::NewLine + '@"' + $exe + '" run >> "' + $log + '" 2>&1')
try {
  $action = New-ScheduledTaskAction -Execute 'cmd.exe' -Argument ('/c "' + $run + '"')
  $trigger = New-ScheduledTaskTrigger -AtLogOn -User ($env:USERDOMAIN + '\' + $env:USERNAME)
  $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1)
  Register-ScheduledTask -TaskName 'daemon' -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
} catch {
  Set-ItemProperty -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' -Name 'daemon' -Value ('cmd.exe /c "' + $run + '"')
}
$env:DAEMON_SERVICE = '1'
Start-Process -WindowStyle Hidden -FilePath $exe -ArgumentList 'run' -RedirectStandardError $log -RedirectStandardOutput (Join-Path $dir 'daemon.out.log')
Write-Output 'Daemon running (starts again at sign-in)'
`

var downloadName = regexp.MustCompile(`^daemon-[a-z]+-[a-z0-9]+(\.exe)?$`)

func (s *Server) installText(t string) string {
	return strings.NewReplacer("{{PUBLIC}}", strings.TrimRight(s.cfg.PublicURL, "/"), "{{DAEMON}}", strings.TrimRight(s.cfg.DaemonURL, "/")).Replace(t)
}

func (s *Server) installScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/x-shellscript")
	_, _ = w.Write([]byte(s.installText(installSh)))
}

func (s *Server) installPowerShell(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(s.installText(installPs1)))
}

func (s *Server) download(w http.ResponseWriter, r *http.Request) {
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

// pairCommands are the one-liners for a setup code, keyed by OS.
func (s *Server) pairCommands(code string) (unix, windows string) {
	pub := strings.TrimRight(s.cfg.PublicURL, "/")
	return "curl -fsSL " + pub + "/v1/install.sh | sh -s -- " + code,
		"$env:SETUP_CODE='" + code + "'; irm " + pub + "/v1/install.ps1 | iex"
}

// signedRelease reads the signed release in the downloads folder, as the release tool wrote it. The broker never checks
// or makes signatures: daemons check them against the key they pinned at install.
func (s *Server) signedRelease() (version string, manifest, sig []byte, at time.Time) {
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

// offerUpdate tells a daemon about the release when it runs another version; the daemon decides.
func (s *Server) offerUpdate(ctx context.Context, d *daemonSess, running string) {
	v, manifest, sig, _ := s.signedRelease()
	if v == "" || v == running {
		return
	}
	s.logger.Info("offering update", "machine", d.id, "from", running, "to", v)
	_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_DaemonUpdate{DaemonUpdate: &pb.DaemonUpdate{Manifest: manifest, Signature: sig}}})
}

// releaseTick offers a newly placed release to every connected daemon.
func (s *Server) releaseTick(ctx context.Context) {
	_, _, _, at := s.signedRelease()
	if at.IsZero() || !at.After(s.releaseAt) {
		return
	}
	first := s.releaseAt.IsZero()
	s.releaseAt = at
	if first {
		return
	}
	s.mu.Lock()
	var ds []*daemonSess
	for _, d := range s.daemons {
		ds = append(ds, d)
	}
	s.mu.Unlock()
	for _, d := range ds {
		if m, err := s.q.GetMachine(ctx, d.id); err == nil {
			s.offerUpdate(ctx, d, m.Version)
		}
	}
}
