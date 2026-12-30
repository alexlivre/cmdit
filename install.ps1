# cmdit installer — Windows (PowerShell) — installs cmdit.exe + OpenTUI native DLL
param(
    [string]$Version = "latest",
    [string]$OpenTUIVersion = "v0.9.19"
)

$ErrorActionPreference = "Stop"
$repo = "alexlivre/cmdit"
$isArm = $env:PROCESSOR_ARCHITECTURE -eq "ARM64"
$arch = if ($isArm) { "arm64" } else { "amd64" }
$otArch = if ($isArm) { "arm64" } else { "x64" }
$binary = "cmdit-windows-$arch.exe"

if ($Version -eq "latest") {
    $url = "https://github.com/$repo/releases/latest/download/$binary"
} else {
    $url = "https://github.com/$repo/releases/download/$Version/$binary"
}

$installDir = "$env:LOCALAPPDATA\cmdit"
New-Item -ItemType Directory -Force -Path $installDir | Out-Null

Write-Host "→ Installing cmdit for Windows/$arch..." -ForegroundColor Cyan
$tmp = "$env:TEMP\cmdit.exe"
Invoke-WebRequest -Uri $url -OutFile $tmp
Move-Item -Force $tmp "$installDir\cmdit.exe"

# Install matching OpenTUI native runtime (opentui.dll)
$otUrl = "https://github.com/anomalyco/opentui/releases/download/$OpenTUIVersion/opentui-native-$OpenTUIVersion-windows-$otArch.zip"
$otZip = "$env:TEMP\opentui-native.zip"
$otExtract = "$env:TEMP\opentui-extract"
Write-Host "→ Installing OpenTUI $OpenTUIVersion runtime (opentui.dll)..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $otUrl -OutFile $otZip
if (Test-Path $otExtract) { Remove-Item -Recurse -Force $otExtract }
Expand-Archive -Path $otZip -DestinationPath $otExtract -Force
Copy-Item -Force "$otExtract\opentui.dll" "$installDir\opentui.dll"
Remove-Item -Force $otZip
Remove-Item -Recurse -Force $otExtract

# Add to PATH if not already there
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$installDir", "User")
    $env:Path += ";$installDir"
}

Write-Host "✅ cmdit installed to $installDir\cmdit.exe" -ForegroundColor Green
Write-Host "   OpenTUI runtime installed to $installDir\opentui.dll" -ForegroundColor Green
Write-Host "   Run: cmdit --check-runtime"
