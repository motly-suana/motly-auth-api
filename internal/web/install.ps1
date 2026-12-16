<#
.SYNOPSIS
  MotlySCL CLI Installer for Windows x64 (MSVC).
  Open-source GPL-3.0 (https://github.com/motly-suana/MotlySCL).
  Independent project — not affiliated with SoundCloud.
  Downloads official release assets from GitHub and verifies SHA-256 before installing.
#>
param(
  [string]$Tag = $env:MOTLY_VERSION
)

$ErrorActionPreference = 'Stop'

if (-not [Environment]::Is64BitOperatingSystem) {
  throw 'Prebuilt Windows binaries target 64-bit (x64) Windows.'
}

$RepoBase = 'https://github.com/motly-suana/MotlySCL'
if ($Tag) {
  if ($Tag -notmatch '^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$') {
    throw "Invalid version tag '$Tag' (expected vX.Y.Z or vX.Y.Z-rc.N)."
  }
  $DownloadBase = "$RepoBase/releases/download/$Tag"
} else {
  $DownloadBase = "$RepoBase/releases/latest/download"
}

try {
  [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12 -bor [Net.SecurityProtocolType]::Tls13
} catch {
  [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
}

$Asset = 'motly-scl.exe'
$InstallDir = if ($env:MOTLY_INSTALL_DIR) {
  $env:MOTLY_INSTALL_DIR
} else {
  Join-Path $env:LOCALAPPDATA 'Programs\MotlySCL'
}
$TargetExe = Join-Path $InstallDir $Asset

$TmpDir = Join-Path ([IO.Path]::GetTempPath()) ("motlyscl-install-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
  Write-Host 'MotlySCL — Pure Native Rust SoundCloud client (GPL-3.0, independent of SoundCloud)' -ForegroundColor Cyan
  Write-Host "==> Downloading $Asset and SHA256SUMS.txt..."

  $SumsPath = Join-Path $TmpDir 'SHA256SUMS.txt'
  $ExeTmp = Join-Path $TmpDir $Asset

  Invoke-WebRequest -Uri "$DownloadBase/SHA256SUMS.txt" -OutFile $SumsPath -UseBasicParsing
  Invoke-WebRequest -Uri "$DownloadBase/$Asset" -OutFile $ExeTmp -UseBasicParsing

  $Expected = $null
  foreach ($line in Get-Content -Path $SumsPath) {
    if ($line -match '^\s*([0-9a-fA-F]{64})\s+\*?([^\s]+)\s*$') {
      if ($Matches[2] -eq $Asset) {
        $Expected = $Matches[1].ToLowerInvariant()
        break
      }
    }
  }
  if (-not $Expected) {
    throw "$Asset entry not found in SHA256SUMS.txt."
  }

  $Actual = (Get-FileHash -Path $ExeTmp -Algorithm SHA256).Hash.ToLowerInvariant()
  if ($Actual -ne $Expected) {
    throw "SHA-256 mismatch for $Asset! Expected $Expected, got $Actual."
  }
  Write-Host "==> SHA-256 verified ($Actual)" -ForegroundColor Green

  New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
  Move-Item -Path $ExeTmp -Destination $TargetExe -Force

  $UserPath = [Environment]::GetEnvironmentVariable('Path', 'User')
  $PathParts = if ($UserPath) { $UserPath -split ';' | Where-Object { $_ -ne '' } } else { @() }
  if ($PathParts -notcontains $InstallDir) {
    $NewPath = if ($UserPath) { "$UserPath;$InstallDir" } else { $InstallDir }
    [Environment]::SetEnvironmentVariable('Path', $NewPath, 'User')
    if (($env:Path -split ';') -notcontains $InstallDir) {
      $env:Path = "$env:Path;$InstallDir"
    }
  }

  Write-Host "==> Installed to $TargetExe" -ForegroundColor Green
  Write-Host '==> Launch now with: motly-scl'
} finally {
  Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
