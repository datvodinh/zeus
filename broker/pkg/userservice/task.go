package userservice

import "strings"

// The task runs a small loop rather than the daemon itself: Task Scheduler restarts a task whose action fails to
// start, not one whose program exits, and the daemon exits with 75 to hand itself to a new version.
const ps1 = `function Stop-DaemonTask {
  if (Get-ScheduledTask -TaskName '{{TASK}}' -ErrorAction SilentlyContinue) { Stop-ScheduledTask -TaskName '{{TASK}}' -ErrorAction SilentlyContinue }
}
function Install-DaemonTask([string]$exe, [string]$dir) {
  if ($exe.Contains("'") -or $dir.Contains("'")) { throw '{{REFUSED}}' }
  $loop = Join-Path $dir 'daemon-service.ps1'
  $body = @'
$env:DAEMON_SERVICE = 'task'
while ($true) {
  if (Test-Path -LiteralPath '{log}') { Move-Item -Force -LiteralPath '{log}' '{log}.1' }
  Start-Process -Wait -WindowStyle Hidden -FilePath '{exe}' -ArgumentList 'run' -RedirectStandardError '{log}' -RedirectStandardOutput '{out}'
  Start-Sleep -Seconds 5
}
'@
  $body = $body.Replace('{exe}', $exe).Replace('{log}', (Join-Path $dir 'daemon.log')).Replace('{out}', (Join-Path $dir 'daemon.out.log'))
  Set-Content -Encoding UTF8 -LiteralPath $loop -Value $body
  $me = "$env:USERDOMAIN\$env:USERNAME"
  $action = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument ('-NoProfile -NonInteractive -WindowStyle Hidden -ExecutionPolicy Bypass -File "' + $loop + '"')
  $trigger = New-ScheduledTaskTrigger -AtLogOn -User $me
  $settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1) -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable
  $principal = New-ScheduledTaskPrincipal -UserId $me -LogonType Interactive -RunLevel Limited
  Register-ScheduledTask -TaskName '{{TASK}}' -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Force | Out-Null
  Start-ScheduledTask -TaskName '{{TASK}}'
}
`

// PowerShell defines Stop-DaemonTask and Install-DaemonTask EXE DIR for install.ps1; the second throws Refused for a
// path a quoted string in the loop cannot hold.
func PowerShell() string {
	return strings.NewReplacer("{{TASK}}", Task, "{{REFUSED}}", Refused).Replace(ps1)
}
