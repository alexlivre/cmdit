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
    $baseUrl = "https://github.com/$repo/releases/latest/download"
} else {
    $baseUrl = "https://github.com/$repo/releases/download/$Version"
}

$installDir = "$env:LOCALAPPDATA\cmdit"
New-Item -ItemType Directory -Force -Path $installDir | Out-Null

$tmpDir = Join-Path $env:TEMP ("cmdit-install-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

try {
    $binTmp = Join-Path $tmpDir $binary
    Write-Host "→ Downloading cmdit ($Version) for Windows/$arch..." -ForegroundColor Cyan
    Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/$binary" -OutFile $binTmp

    # Verify SHA-256 checksum when checksums.txt is published in the release.
    $checksumsTmp = Join-Path $tmpDir "checksums.txt"
    try {
        Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/checksums.txt" -OutFile $checksumsTmp
        $expectedLine = Get-Content $checksumsTmp | Where-Object { $_ -match "\s+\*?$([regex]::Escape($binary))$" } | Select-Object -First 1
        if ($expectedLine) {
            $expected = ($expectedLine -split "\s+")[0].ToLowerInvariant()
            $actual = (Get-FileHash -Algorithm SHA256 -Path $binTmp).Hash.ToLowerInvariant()
            if ($actual -ne $expected) {
                throw "SHA-256 mismatch for $binary (expected $expected, got $actual)."
            }
            Write-Host "✓ Checksum verified for $binary" -ForegroundColor Green
        }
    } catch [System.Net.WebException] {
        Write-Warning "checksums.txt not available; skipping SHA-256 check."
    }

    Move-Item -Force $binTmp (Join-Path $installDir "cmdit.exe")

    # Install matching OpenTUI native runtime (opentui.dll).
    $otUrl = "https://github.com/anomalyco/opentui/releases/download/$OpenTUIVersion/opentui-native-$OpenTUIVersion-windows-$otArch.zip"
    $otZip = Join-Path $tmpDir "opentui-native.zip"
    $otExtract = Join-Path $tmpDir "opentui-extract"
    Write-Host "→ Downloading OpenTUI $OpenTUIVersion runtime (opentui.dll)..." -ForegroundColor Cyan
    Invoke-WebRequest -UseBasicParsing -Uri $otUrl -OutFile $otZip
    Expand-Archive -Path $otZip -DestinationPath $otExtract -Force

    $dllPath = Join-Path $otExtract "opentui.dll"
    if (-not (Test-Path $dllPath)) {
        throw "Failed to locate opentui.dll inside $otUrl."
    }
    Copy-Item -Force $dllPath (Join-Path $installDir "opentui.dll")
} finally {
    if (Test-Path $tmpDir) {
        Remove-Item -Recurse -Force $tmpDir
    }
}

# Add to user PATH cleanly if not already present.
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$entries = if ([string]::IsNullOrWhiteSpace($userPath)) { @() } else { $userPath -split ";" | Where-Object { $_ -ne "" } }
if ($entries -notcontains $installDir) {
    $newPath = (($entries + $installDir) -join ";")
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    $env:Path = "$env:Path;$installDir"
}

Write-Host "✅ cmdit installed to $installDir\cmdit.exe" -ForegroundColor Green
Write-Host "   OpenTUI runtime installed to $installDir\opentui.dll" -ForegroundColor Green
Write-Host "   Run: cmdit --check-runtime"
