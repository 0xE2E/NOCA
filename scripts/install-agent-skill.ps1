# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

<#
.SYNOPSIS
Installs the published NOCA CLI agent skill on Windows.

.DESCRIPTION
Native PowerShell 5.1+ mirror of scripts/install-agent-skill.sh. Downloads the
published skill archive (<skill>.tar.gz) and checksums.txt from a GitHub
release over HTTPS (TLS 1.2+), verifies the SHA-256 checksum before unpacking
(fail-closed on mismatch), and extracts the skill into the agent skill
directories. Defaults to every supported agent (codex, claude, and agents);
select one with -Agent. Use -Uninstall to remove the skill directories.

.PARAMETER Agent
Target agent: all, codex, claude, or agents; defaults to
$env:NOCA_AGENT_SKILL_AGENT (or "all" when unset).

.PARAMETER Version
CLI release version such as 0.0.20 or 0.0.20-dev-v1; defaults to
$env:NOCA_AGENT_SKILL_VERSION (or "latest" when unset).

.PARAMETER SkillName
Published skill archive name without extension; defaults to
$env:NOCA_AGENT_SKILL_NAME (or "noca-cli" when unset).

.PARAMETER BaseUrl
GitHub release base URL; defaults to $env:NOCA_AGENT_SKILL_BASE_URL or
https://github.com/NVIDIA/NOCA.

.PARAMETER Uninstall
Remove the skill directories for the selected agent(s).

.EXAMPLE
.\install-agent-skill.ps1

.EXAMPLE
.\install-agent-skill.ps1 -Agent codex

.EXAMPLE
.\install-agent-skill.ps1 -Uninstall
#>

[CmdletBinding()]
param(
    [string]$Agent,
    [string]$Version,
    [string]$SkillName,
    [string]$BaseUrl,
    [switch]$Uninstall,
    [switch]$Help
)

$ErrorActionPreference = 'Stop'

if ($Help) {
    Write-Host 'Usage: install-agent-skill.ps1 [-Agent all|codex|claude|agents] [-Version <version>] [-SkillName <name>] [-Uninstall]'
    return
}

# PowerShell 5.1 does not negotiate TLS 1.2 by default; GitHub release
# downloads require TLS 1.2 or newer.
[Net.ServicePointManager]::SecurityProtocol =
    [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

function Invoke-NocaDownload {
    param([string]$Url, [string]$Output)
    $ProgressPreference = 'SilentlyContinue'
    Invoke-WebRequest -Uri $Url -OutFile $Output -UseBasicParsing
}

if (-not $BaseUrl) { $BaseUrl = $env:NOCA_AGENT_SKILL_BASE_URL }
if (-not $BaseUrl) { $BaseUrl = 'https://github.com/NVIDIA/NOCA' }
$BaseUrl = $BaseUrl.TrimEnd('/')
if (-not $BaseUrl.StartsWith('https://', [StringComparison]::OrdinalIgnoreCase)) {
    throw "NOCA agent-skill base URL must use HTTPS: $BaseUrl"
}

if (-not $SkillName) { $SkillName = $env:NOCA_AGENT_SKILL_NAME }
if (-not $SkillName) { $SkillName = 'noca-cli' }

# Mirror scripts/install-agent-skill.sh: reject empty, dotted, or path-like names.
if (-not $SkillName.Trim() -or $SkillName -eq '.' -or $SkillName -eq '..' -or
    $SkillName.Contains('..') -or $SkillName.Contains('/') -or $SkillName.Contains('\')) {
    throw ("Invalid skill name: " + $SkillName)
}

if (-not $Agent) { $Agent = $env:NOCA_AGENT_SKILL_AGENT }
if (-not $Agent) { $Agent = 'all' }

$SkillRoots = @{
    all    = @('.codex\skills', '.claude\skills', '.agents\skills')
    codex  = @('.codex\skills')
    claude = @('.claude\skills')
    agents = @('.agents\skills')
}
if (-not $SkillRoots.ContainsKey($Agent)) {
    throw ("Unknown agent: " + $Agent + ". Expected all, codex, claude, or agents.")
}

$UserRoot = $env:HOME
if (-not $UserRoot) { $UserRoot = $env:USERPROFILE }
$Targets = @($SkillRoots[$Agent] | ForEach-Object { Join-Path (Join-Path $UserRoot $_) $SkillName })

if ($Uninstall) {
    foreach ($Target in $Targets) {
        if (Test-Path -LiteralPath $Target) {
            Remove-Item -LiteralPath $Target -Recurse -Force
        }
        Write-Host ("Uninstalled Skill at " + $Target)
    }
    return
}

if (-not $Version) {
    if ($env:NOCA_AGENT_SKILL_VERSION) { $Version = $env:NOCA_AGENT_SKILL_VERSION }
}
if (-not $Version -or -not $Version.Trim()) { $Version = 'latest' }
$Version = $Version.Trim()

if ($Version -eq 'latest') {
    $ReleaseUrl = $BaseUrl + '/releases/latest/download'
} else {
    if ($Version.StartsWith('v')) { $VersionNumber = $Version.Substring(1) }
    else { $VersionNumber = $Version }
    $Tag = 'v' + $VersionNumber
    if ($Tag -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+(-dev-v[0-9]+)?$') {
        throw "Invalid CLI release version: $Version"
    }
    $ReleaseUrl = $BaseUrl + '/releases/download/' + $Tag
}

$ArchiveName = $SkillName + '.tar.gz'
$TmpDir = Join-Path ([IO.Path]::GetTempPath()) ('noca-agent-skill-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $TmpDir | Out-Null

try {
    $ArchivePath = Join-Path $TmpDir $ArchiveName
    $ChecksumsPath = Join-Path $TmpDir 'checksums.txt'
    Invoke-NocaDownload ($ReleaseUrl + '/' + $ArchiveName) $ArchivePath
    Invoke-NocaDownload ($ReleaseUrl + '/checksums.txt') $ChecksumsPath

    # goreleaser-style checksums.txt lines look like "<sha256>  <archive-name>".
    $Entries = @(
        Get-Content -LiteralPath $ChecksumsPath |
            Where-Object { $_.Trim() -ne '' } |
            ForEach-Object {
                if ($_ -match '^\s*([0-9a-fA-F]{64})\s+(\S.*?)\s*$') {
                    [pscustomobject]@{
                        Hash = $Matches[1].ToLowerInvariant()
                        Name = $Matches[2]
                    }
                }
            }
    )
    $Selected = @($Entries | Where-Object { $_.Name -eq $ArchiveName })
    if ($Selected.Count -ne 1) {
        throw ("Release checksum is missing or ambiguous for " + $ArchiveName + ".")
    }

    # Verify SHA-256 strictly before unpacking; any mismatch is fatal.
    $ActualHash = (Get-FileHash -LiteralPath $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualHash -ne $Selected[0].Hash) {
        throw ("Checksum mismatch for " + $ArchiveName +
            ": expected " + $Selected[0].Hash + ", got " + $ActualHash)
    }

    # The inbox bsdtar refuses '..' and absolute entries and does not write through symlinks by default;
    # a tar.exe found through PATH (for example GNU tar from Git) gives neither that guarantee nor Windows drive-letter path handling.
    $TarPath = Join-Path $env:SystemRoot 'System32\tar.exe'
    if (-not (Test-Path -LiteralPath $TarPath -PathType Leaf)) {
        throw ("The Windows inbox tar.exe was not found at " + $TarPath +
            "; it ships with Windows 10 1803 and later.")
    }

    foreach ($Target in $Targets) {
        $Parent = Split-Path -Parent $Target
        New-Item -ItemType Directory -Path $Parent -Force | Out-Null
        if (Test-Path -LiteralPath $Target) {
            Remove-Item -LiteralPath $Target -Recurse -Force
        }
        New-Item -ItemType Directory -Path $Target -Force | Out-Null
        & $TarPath -xzf $ArchivePath -C $Target
        if ($LASTEXITCODE -ne 0) {
            throw ("tar failed to unpack " + $ArchiveName + " (exit " + $LASTEXITCODE + ").")
        }
        Write-Host ("Installed Skill at " + $Target)
    }
} finally {
    Remove-Item -LiteralPath $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}