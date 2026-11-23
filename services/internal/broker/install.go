package broker

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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
nohup "$dir/daemon" run >"$HOME/.local/state/daemon.log" 2>&1 &
echo "Daemon running"
`

const installPs1 = `# $env:SETUP_CODE='<setup-code>'; irm {{PUBLIC}}/v1/install.ps1 | iex
$ErrorActionPreference = 'Stop'
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$dir = Join-Path $env:LOCALAPPDATA 'daemon'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$exe = Join-Path $dir 'daemon.exe'
Invoke-WebRequest -UseBasicParsing "{{PUBLIC}}/v1/download/daemon-windows-$arch.exe" -OutFile $exe
& $exe pair "{{DAEMON}}" $env:SETUP_CODE
Start-Process -WindowStyle Hidden -FilePath $exe -ArgumentList 'run'
Write-Output 'Daemon running'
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
