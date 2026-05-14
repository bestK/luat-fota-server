$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

function Get-EnvOrDefault {
    param(
        [string]$Name,
        [string]$DefaultValue
    )

    $Value = [Environment]::GetEnvironmentVariable($Name)
    if ([string]::IsNullOrEmpty($Value)) {
        return $DefaultValue
    }
    return $Value
}

$TargetOS = Get-EnvOrDefault 'TARGET_OS' 'linux'
$TargetArch = Get-EnvOrDefault 'TARGET_ARCH' 'amd64'
$SkipInstall = Get-EnvOrDefault 'SKIP_INSTALL' '0'
$SkipTest = Get-EnvOrDefault 'SKIP_TEST' '0'
$UseUPX = Get-EnvOrDefault 'UPX' '1'

$RootDir = $PSScriptRoot
$AdminDir = Join-Path $RootDir 'admin'
$DistDir = Join-Path $RootDir 'dist'
$OutputName = "fota-server-$TargetOS-$TargetArch"
if ($TargetOS -eq 'windows') {
    $OutputName += '.exe'
}
$OutputPath = Join-Path $DistDir $OutputName


function Require-Command {
    param([string]$Name)

    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "command not found: $Name"
    }
}

function Invoke-Native {
    param(
        [string]$Command,
        [string[]]$Arguments
    )

    & $Command @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Command failed with exit code $LASTEXITCODE"
    }
}

Require-Command 'pnpm'
Require-Command 'go'
if ($UseUPX -eq '1') {
    Require-Command 'upx'
}

if ($SkipTest -ne '1') {
    Write-Host '==> Run Go tests'
    Push-Location $RootDir
    try {
        Invoke-Native 'go' @('test', './...')
    } finally {
        Pop-Location
    }
}

Write-Host '==> Build fota-server admin panel'
Push-Location $AdminDir
try {
    if ($SkipInstall -ne '1') {
        Invoke-Native 'pnpm' @('install', '--frozen-lockfile')
    }
    Invoke-Native 'pnpm' @('run', 'build')
} finally {
    Pop-Location
}

Write-Host "==> Build fota-server binary ($TargetOS/$TargetArch)"
New-Item -ItemType Directory -Force $DistDir | Out-Null

$OldGOOS = $env:GOOS
$OldGOARCH = $env:GOARCH
$OldCGOEnabled = $env:CGO_ENABLED
try {
    $env:GOOS = $TargetOS
    $env:GOARCH = $TargetArch
    $env:CGO_ENABLED = '0'

    Push-Location $RootDir
    try {
        Invoke-Native 'go' @('build', '-trimpath', '-ldflags', '-s -w', '-o', $OutputPath, '.')
        if ($UseUPX -eq '1') {
            Write-Host "==> Compress with UPX: $OutputPath"
            Invoke-Native 'upx' @('--best', '--lzma', $OutputPath)
        }
    } finally {
        Pop-Location
    }
} finally {
    $env:GOOS = $OldGOOS
    $env:GOARCH = $OldGOARCH
    $env:CGO_ENABLED = $OldCGOEnabled
}

Write-Host "==> Build complete: $OutputPath"