#!/usr/bin/env pwsh

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Require-Command {
    param([Parameter(Mandatory = $true)][string]$Name)

    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "Required command not found: $Name"
    }
}

function Quote-Single {
    param([Parameter(Mandatory = $true)][string]$Value)

    return $Value.Replace("'", "''")
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$localBinary = Join-Path $repoRoot "bin/sqlite-mcp.exe"

Write-Host "sqlite-mcp interactive OpenCode installer" -ForegroundColor Cyan
Write-Host "Repo: $repoRoot"
Write-Host ""

Require-Command go
Require-Command opencode

$installChoice = Read-Host "Install mode: [1] local build (recommended), [2] go install [1]"
if ([string]::IsNullOrWhiteSpace($installChoice)) {
    $installChoice = "1"
}

switch ($installChoice) {
    "1" {
        New-Item -ItemType Directory -Path (Join-Path $repoRoot "bin") -Force | Out-Null
        Write-Host "Building local binary..."
        & go build -o $localBinary ./cmd/sqlite-mcp
        if ($LASTEXITCODE -ne 0) {
            throw "go build failed"
        }
        $binaryPath = $localBinary
    }
    "2" {
        Write-Host "Installing with go install..."
        & go install ./cmd/sqlite-mcp
        if ($LASTEXITCODE -ne 0) {
            throw "go install failed"
        }

        $gobin = (& go env GOBIN).Trim()
        if ([string]::IsNullOrWhiteSpace($gobin)) {
            $gopath = (& go env GOPATH).Trim()
            if ([string]::IsNullOrWhiteSpace($gopath)) {
                throw "Unable to determine GOBIN or GOPATH"
            }
            $gobin = Join-Path $gopath "bin"
        }

        $binaryPath = Join-Path $gobin "sqlite-mcp.exe"
        if (-not (Test-Path $binaryPath)) {
            throw "Installed binary not found at $binaryPath"
        }
    }
    default {
        throw "Invalid selection. Choose 1 or 2."
    }
}

$defaultRoot = Join-Path $repoRoot "db-root"
$dbRootInput = Read-Host "SQLite DB root absolute path [$defaultRoot]"
if ([string]::IsNullOrWhiteSpace($dbRootInput)) {
    $dbRootInput = $defaultRoot
}

if (-not (Test-Path $dbRootInput)) {
    $createChoice = Read-Host "Path does not exist. Create it now? [Y/n]"
    if ([string]::IsNullOrWhiteSpace($createChoice) -or $createChoice -match '^(y|yes)$') {
        New-Item -ItemType Directory -Path $dbRootInput -Force | Out-Null
    }
    else {
        throw "DB root must exist"
    }
}

$dbRoot = (Resolve-Path $dbRootInput).Path

$launcherPath = Join-Path $repoRoot "bin/sqlite-mcp-opencode.ps1"
$binaryQuoted = Quote-Single $binaryPath
$dbRootQuoted = Quote-Single $dbRoot

$launcher = @"
`$env:MCP_DB_ROOT = '$dbRootQuoted'
& '$binaryQuoted' `$args
exit `$LASTEXITCODE
"@
[System.IO.File]::WriteAllText($launcherPath, $launcher)

$serverName = Read-Host "OpenCode MCP server name [sqlite]"
if ([string]::IsNullOrWhiteSpace($serverName)) {
    $serverName = "sqlite"
}

$argsForOpenCode = "-NoProfile -ExecutionPolicy Bypass -File \"$launcherPath\""

Write-Host ""
Write-Host "Install complete." -ForegroundColor Green
Write-Host "Binary:   $binaryPath"
Write-Host "DB root:  $dbRoot"
Write-Host "Launcher: $launcherPath"
Write-Host ""
Write-Host "Next, register this server in OpenCode:" -ForegroundColor Yellow
Write-Host "1) Run: opencode mcp add"
Write-Host "2) Enter these values when prompted:"
Write-Host "   Name:    $serverName"
Write-Host "   Command: powershell"
Write-Host "   Args:    $argsForOpenCode"
Write-Host ""
Write-Host "Then verify with: opencode mcp list"

$runNow = Read-Host "Run 'opencode mcp add' now? [Y/n]"
if ([string]::IsNullOrWhiteSpace($runNow) -or $runNow -match '^(y|yes)$') {
    & opencode mcp add
}
