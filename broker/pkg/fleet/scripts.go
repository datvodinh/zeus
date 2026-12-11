package fleet

import (
	"fmt"
	"sort"
	"strings"

	"example.com/app/broker/pkg/userservice"
)

// The pairing screen shows one command per OS. It downloads the daemon, checks its sha256 against the release the
// broker checked, pairs it, then starts it as a user service. Nothing is made executable, moved or run before the
// check passes; the tools are the ones each OS ships (sha256sum or shasum, Get-FileHash).

const installSh = `#!/bin/sh
# curl -fsSL {{PUBLIC}}/v1/install.sh | sh -s -- <setup-code>, or -- --service on a computer that is paired
set -eu
code="${1:?setup code, or --service on a computer that is paired}"
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; esac
case "$os-$arch" in
{{SUMS}}  *) echo "This broker has no daemon for $os/$arch; nothing was installed" >&2; exit 1 ;;
esac
dir="${INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$dir" "$HOME/.local/state"
echo "Downloading the daemon for $os/$arch"
curl -fsSL "{{PUBLIC}}/v1/download/daemon-$os-$arch" -o "$dir/daemon.tmp"
if command -v sha256sum >/dev/null 2>&1; then got=$(sha256sum "$dir/daemon.tmp"); else got=$(shasum -a 256 "$dir/daemon.tmp"); fi
if [ "${got%% *}" != "$sum" ]; then
  rm -f "$dir/daemon.tmp"
  echo "{{MISMATCH}}" >&2
  exit 1
fi
{{NOTE}}chmod +x "$dir/daemon.tmp"
if [ "$code" = --service ] && ! "$dir/daemon.tmp" paired; then
  rm -f "$dir/daemon.tmp"
  exit 1
fi
{{SERVICE}}kind=$(svc_kind)
mv "$dir/daemon.tmp" "$dir/daemon"
if [ "$code" != --service ]; then "$dir/daemon" pair "{{DAEMON}}" "$code"; fi
svc_stop "$dir/daemon"
svc=
if [ "$kind" != none ]; then
  if svc_install "$kind" "$dir/daemon"; then
    svc=$kind
    if [ "$kind" = systemd ]; then svc_linger; fi
  else
    echo "The service did not start; the daemon runs without one" >&2
  fi
fi
if [ -n "$svc" ]; then
  echo "The daemon is running as a user service."
else
  nohup "$dir/daemon" run >"$HOME/.local/state/daemon.log" 2>&1 &
  echo "The daemon is running."
fi
DAEMON_SERVICE="$svc" "$dir/daemon" setup -install-url "{{PUBLIC}}" || true
`

const installPs1 = `# $env:SETUP_CODE='<setup-code>'; irm {{PUBLIC}}/v1/install.ps1 | iex
# On a computer that is paired: $env:INSTALL_SERVICE_ONLY=1; irm {{PUBLIC}}/v1/install.ps1 | iex
$ErrorActionPreference = 'Stop'
$only = [bool]$env:INSTALL_SERVICE_ONLY
if (-not $only -and -not $env:SETUP_CODE) { throw 'Set $env:SETUP_CODE to the setup code first' }
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$sums = @{ {{SUMS}} }
$sum = $sums[$arch]
if (-not $sum) { throw "This broker has no daemon for windows/$arch; nothing was installed" }
$dir = Join-Path $env:LOCALAPPDATA 'daemon'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$exe = Join-Path $dir 'daemon.exe'
$new = Join-Path $dir 'daemon.new.exe'
Write-Output "Downloading the daemon for windows/$arch"
Invoke-WebRequest -UseBasicParsing "{{PUBLIC}}/v1/download/daemon-windows-$arch.exe" -OutFile $new
if ((Get-FileHash -Algorithm SHA256 -LiteralPath $new).Hash.ToLowerInvariant() -ne $sum) {
  Remove-Item -Force -LiteralPath $new
  throw '{{MISMATCH}}'
}
{{NOTE}}if ($only) {
  & $new paired
  if ($LASTEXITCODE -ne 0) { Remove-Item -Force -LiteralPath $new; throw 'Nothing was installed' }
}
{{SERVICE}}Stop-DaemonTask
Get-Process -Name daemon -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } | Stop-Process -Force
Move-Item -Force $new $exe
if (-not $only) {
  & $exe pair "{{DAEMON}}" $env:SETUP_CODE
  if ($LASTEXITCODE -ne 0) { throw 'Pairing did not finish' }
}
$svc = ''
if ($env:INSTALL_SERVICE -ne 'none') {
  try { Install-DaemonTask $exe $dir; $svc = 'task' } catch { Write-Warning "The service did not start ($_); the daemon runs without one" }
}
if ($svc) {
  Write-Output 'The daemon is running as a user service.'
} else {
  Start-Process -WindowStyle Hidden -FilePath $exe -ArgumentList 'run' -RedirectStandardError (Join-Path $dir 'daemon.log') -RedirectStandardOutput (Join-Path $dir 'daemon.out.log')
  Write-Output 'The daemon is running.'
}
$env:DAEMON_SERVICE = $svc
& $exe setup -install-url '{{PUBLIC}}'
Remove-Item Env:DAEMON_SERVICE -ErrorAction SilentlyContinue
`

// The scripts a broker with nothing to serve hands out: they say why and install nothing. They are answered with
// 200, since "curl -f | sh" turns an error status into an empty script that succeeds.
const (
	refuseSh  = "#!/bin/sh\necho \"" + NoSignedRelease + "; nothing was installed\" >&2\nexit 1\n"
	refusePs1 = "throw '" + NoSignedRelease + "; nothing was installed'\n"
)

const (
	mismatchSigned   = "The download does not match the signed release; nothing was installed"
	mismatchUnsigned = "The download does not match what this broker serves; nothing was installed"
	unsignedNote     = "Not signed: checked against this broker only"
)

// scriptFor writes a script template with c's sums; a release with nothing to serve gets the refusal.
func (s *Installs) scriptFor(c checked, windows bool) string {
	if !c.usable() {
		if windows {
			return refusePs1
		}
		return refuseSh
	}
	names := make([]string, 0, len(c.files))
	for n := range c.files {
		names = append(names, n)
	}
	sort.Strings(names)
	var sums strings.Builder
	for _, n := range names {
		osArch, exe := strings.CutSuffix(strings.TrimPrefix(n, "daemon-"), ".exe")
		switch {
		case windows && exe && strings.HasPrefix(osArch, "windows-"):
			fmt.Fprintf(&sums, "'%s' = '%s'; ", strings.TrimPrefix(osArch, "windows-"), c.files[n])
		case !windows && !exe:
			fmt.Fprintf(&sums, "  %s) sum=%s ;;\n", osArch, c.files[n])
		}
	}
	t, mismatch, note, service := installSh, mismatchSigned, "", userservice.Sh()
	if windows {
		t, service = installPs1, userservice.PowerShell()
	}
	if !c.signed {
		mismatch = mismatchUnsigned
		note = "echo \"" + unsignedNote + "\"\n"
		if windows {
			note = "Write-Output '" + unsignedNote + "'\n"
		}
	}
	return strings.NewReplacer(
		"{{PUBLIC}}", strings.TrimRight(s.cfg.PublicURL, "/"), "{{DAEMON}}", strings.TrimRight(s.cfg.DaemonURL, "/"),
		"{{SUMS}}", strings.TrimSuffix(sums.String(), " "), "{{MISMATCH}}", mismatch, "{{NOTE}}", note, "{{SERVICE}}", service,
	).Replace(t)
}
