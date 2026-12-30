# Download the pinned OpenTUI native DLL for cmdit on Windows.
param(
    [string]$Version = "v0.9.19",
    [string]$OutRoot = ".opentui-cache"
)

$ErrorActionPreference = "Stop"
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "x64" }
$slug = "windows-$arch"
$archive = "opentui-native-$Version-$slug.zip"
$url = "https://github.com/anomalyco/opentui/releases/download/$Version/$archive"
$dest = Join-Path $OutRoot $slug

New-Item -ItemType Directory -Force -Path $dest | Out-Null
$tmpZip = Join-Path $env:TEMP $archive

Write-Host "→ Downloading OpenTUI $Version ($slug)..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $url -OutFile $tmpZip
Expand-Archive -Path $tmpZip -DestinationPath $dest -Force
Remove-Item -Force $tmpZip
Write-Host "✅ Installed OpenTUI native runtime in $dest" -ForegroundColor Green
