# Install soseek on Windows from a published release. No key or account is configured.
param([string]$Version = '', [string]$Prefix = "$env:LOCALAPPDATA\Programs\soseek")
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$repository = 'https://github.com/jstar0/soseek/releases'
if (-not $Version) {
    $latest = Invoke-RestMethod 'https://api.github.com/repos/jstar0/soseek/releases/latest'
    $Version = $latest.tag_name.TrimStart('v')
}
if ($Version -notmatch '^[A-Za-z0-9._-]+$') { throw 'Invalid version' }
$machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = if ($machine -eq 'ARM64') { 'arm64' } else { 'amd64' }
$name = "soseek_${Version}_windows_$arch.zip"
$work = Join-Path ([IO.Path]::GetTempPath()) "soseek-install-$([guid]::NewGuid())"
New-Item -ItemType Directory $work | Out-Null
try {
    Invoke-WebRequest -UseBasicParsing "$repository/download/v$Version/$name" -OutFile "$work\$name"
    Invoke-WebRequest -UseBasicParsing "$repository/download/v$Version/SHA256SUMS-$Version" -OutFile "$work\checksums"
    $line = @(Get-Content "$work\checksums" | Where-Object { ($_ -split '\s+')[1] -eq $name })
    if ($line.Count -ne 1) { throw 'Missing or ambiguous checksum' }
    if ((Get-FileHash "$work\$name" -Algorithm SHA256).Hash -ne ($line[0] -split '\s+')[0]) { throw 'Checksum verification failed' }
    Expand-Archive "$work\$name" "$work\files"
    New-Item -ItemType Directory -Force $Prefix | Out-Null
    Copy-Item "$work\files\soseek.exe" "$Prefix\soseek.exe" -Force
} finally {
    Remove-Item -Recurse -Force $work
}
$path = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($path -split ';') -notcontains $Prefix) {
    [Environment]::SetEnvironmentVariable('Path', "$path;$Prefix".TrimStart(';'), 'User')
    Write-Output "Added $Prefix to your PATH. Open a new terminal to use it."
}
Write-Output "Installed $Prefix\soseek.exe"
Write-Output ''
Write-Output 'Next:'
Write-Output '  soseek skill install   Tell your agent how to use soseek'
Write-Output '  soseek setup           Get ready to search; no key needed to start'
