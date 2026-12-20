# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

<#
.SYNOPSIS
Installs the NOCA CLI (noca.exe) on Windows x64 from a GitHub release.

.DESCRIPTION
Native PowerShell 5.1+ mirror of scripts/install.sh for windows/amd64. Resolves
the release version (latest, -Version, or $env:NOCA_VERSION), downloads
noca_<version>_windows_amd64.zip and checksums.txt over HTTPS (TLS 1.2+),
verifies the SHA-256 checksum before extracting (fail-closed on mismatch),
extracts with zip-slip containment, and installs noca.exe to -InstallDir
(default $env:LOCALAPPDATA\NOCA\bin).
The User PATH is appended to only when needed; the Machine PATH is never
modified. Use -NoModifyPath to leave PATH untouched.

.PARAMETER Version
CLI release version such as 0.0.20 or 0.0.20-dev-v1; defaults to $env:NOCA_VERSION
(or "latest" when unset).

.PARAMETER InstallDir
Directory that receives noca.exe; defaults to $env:NOCA_INSTALL_DIR or
$env:LOCALAPPDATA\NOCA\bin.

.PARAMETER BaseUrl
GitHub release base URL; defaults to $env:NOCA_INSTALL_BASE_URL or
https://github.com/NVIDIA/NOCA.

.PARAMETER NoModifyPath
Skip appending the install directory to the User PATH.

.EXAMPLE
.\install.ps1

.EXAMPLE
.\install.ps1 -Version 0.0.20 -NoModifyPath
#>

[CmdletBinding()]
param(
    [string]$Version,
    [string]$InstallDir,
    [string]$BaseUrl,
    [switch]$NoModifyPath
)

$ErrorActionPreference = 'Stop'

# PowerShell 5.1 does not negotiate TLS 1.2 by default; GitHub release
# downloads require TLS 1.2 or newer.
[Net.ServicePointManager]::SecurityProtocol =
    [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

function Invoke-NocaDownload {
    param([string]$Url, [string]$Output)
    $ProgressPreference = 'SilentlyContinue'
    Invoke-WebRequest -Uri $Url -OutFile $Output -UseBasicParsing
}

function Test-NocaPathSegment {
    param([string]$PathValue, [string]$Dir)
    if (-not $PathValue) { return $false }
    $needle = $Dir.TrimEnd('\').ToLowerInvariant()
    foreach ($segment in ($PathValue -split ';')) {
        $expanded = [Environment]::ExpandEnvironmentVariables($segment)
        if ($expanded -and $expanded.TrimEnd('\').ToLowerInvariant() -eq $needle) {
            return $true
        }
    }
    return $false
}

# Add-NocaUserPathSegment appends one directory to the Path value of an
# Environment registry key without expanding %VAR% references and without
# changing the value kind. Returns $true when the value was changed.
function Add-NocaUserPathSegment {
    param([Microsoft.Win32.RegistryKey]$Key, [string]$Dir)
    $raw = [string]$Key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
    if ($Key.GetValueNames() -contains 'Path') { $kind = $Key.GetValueKind('Path') }
    if (Test-NocaPathSegment $raw $Dir) { return $false }
    $new = $raw.TrimEnd(';')
    if ($new) { $new += ';' }
    $new += $Dir
    $Key.SetValue('Path', $new, $kind)
    return $true
}

# Expand-NocaArchive extracts a release ZIP with application-level zip-slip
# containment: every entry is validated (no rooted/absolute paths, no '..'
# segments, no drive or ADS ':' characters, no canonical destination outside
# the extract directory) BEFORE anything is written.
function Expand-NocaArchive {
    param([string]$ArchivePath, [string]$ExtractDir)
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::OpenRead($ArchivePath)
    try {
        $rootFull = [IO.Path]::GetFullPath($ExtractDir).TrimEnd('\') + '\'
        foreach ($entry in $zip.Entries) {
            $name = $entry.FullName
            if (-not $name -or [IO.Path]::IsPathRooted($name) -or $name.Contains(':')) {
                throw ("Archive entry has an absolute or drive-qualified path: " + $name)
            }
            foreach ($segment in ($name -split '[\\/]')) {
                if ($segment -eq '..') {
                    throw ("Archive entry escapes the extract directory: " + $name)
                }
            }
            $destFull = [IO.Path]::GetFullPath((Join-Path $ExtractDir $name))
            if (-not $destFull.StartsWith($rootFull, [StringComparison]::OrdinalIgnoreCase)) {
                throw ("Archive entry resolves outside the extract directory: " + $name)
            }
        }
        foreach ($entry in $zip.Entries) {
            $destFull = [IO.Path]::GetFullPath((Join-Path $ExtractDir $entry.FullName))
            if ($entry.FullName.EndsWith('\') -or $entry.FullName.EndsWith('/')) {
                New-Item -ItemType Directory -Path $destFull -Force | Out-Null
            } else {
                $parent = Split-Path -Path $destFull -Parent
                if (-not (Test-Path -LiteralPath $parent)) {
                    New-Item -ItemType Directory -Path $parent -Force | Out-Null
                }
                [System.IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $destFull, $true) | Out-Null
            }
        }
    }
    finally {
        $zip.Dispose()
    }
}

if (-not $BaseUrl) { $BaseUrl = $env:NOCA_INSTALL_BASE_URL }
if (-not $BaseUrl) { $BaseUrl = 'https://github.com/NVIDIA/NOCA' }
$BaseUrl = $BaseUrl.TrimEnd('/')
if (-not $BaseUrl.StartsWith('https://', [StringComparison]::OrdinalIgnoreCase)) {
    throw "NOCA install base URL must use HTTPS: $BaseUrl"
}

if (-not $Version) {
    if ($env:NOCA_VERSION) { $Version = $env:NOCA_VERSION }
    elseif ($env:NOCA_INSTALL_VERSION) { $Version = $env:NOCA_INSTALL_VERSION }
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

if (-not $InstallDir) {
    if ($env:NOCA_INSTALL_DIR) {
        $InstallDir = $env:NOCA_INSTALL_DIR
    } else {
        $LocalAppData = $env:LOCALAPPDATA
        if (-not $LocalAppData) { $LocalAppData = Join-Path $env:USERPROFILE 'AppData\Local' }
        $InstallDir = Join-Path $LocalAppData 'NOCA\bin'
    }
}
# PATH segments are ';'-separated, so a ';' inside the install directory
# would silently inject extra User PATH entries; control characters are
# rejected as well. Validate before normalizing.
if ($InstallDir -match '[\x00-\x1F;]') {
    throw ("Invalid install directory (contains ';' or control characters): " + $InstallDir)
}
$InstallDir = [IO.Path]::GetFullPath($InstallDir)

$Platform = 'windows_amd64'
$TmpDir = Join-Path ([IO.Path]::GetTempPath()) ('noca-install-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $TmpDir | Out-Null

try {
    Write-Host ("Downloading NOCA " + $Version + " for " + $Platform + "...")
    $ChecksumsPath = Join-Path $TmpDir 'checksums.txt'
    Invoke-NocaDownload ($ReleaseUrl + '/checksums.txt') $ChecksumsPath

    # goreleaser checksums.txt lines look like "<sha256>  <archive-name>".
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

    # goreleaser names Windows archives noca_<version>_windows_amd64.zip.
    if ($Version -eq 'latest') {
        $Candidates = @($Entries | Where-Object {
                $_.Name -match '^noca_[0-9]+\.[0-9]+\.[0-9]+(-dev-v[0-9]+)?_windows_amd64\.zip$'
            })
        if ($Candidates.Count -ne 1) {
            throw ("Release has no unique CLI archive for " + $Platform +
                "; set -Version (or NOCA_VERSION) to a CLI release version.")
        }
        $ArchiveName = $Candidates[0].Name
    } else {
        $ArchiveName = 'noca_' + $VersionNumber + '_windows_amd64.zip'
    }

    $Selected = @($Entries | Where-Object { $_.Name -eq $ArchiveName })
    if ($Selected.Count -ne 1) {
        throw ("Release checksum is missing or ambiguous for " + $ArchiveName + ".")
    }

    $ArchivePath = Join-Path $TmpDir $ArchiveName
    Invoke-NocaDownload ($ReleaseUrl + '/' + $ArchiveName) $ArchivePath

    # Verify SHA-256 strictly before extracting; any mismatch is fatal.
    $ActualHash = (Get-FileHash -LiteralPath $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualHash -ne $Selected[0].Hash) {
        throw ("Checksum mismatch for " + $ArchiveName +
            ": expected " + $Selected[0].Hash + ", got " + $ActualHash)
    }

    $ExtractDir = Join-Path $TmpDir 'extract'
    Expand-NocaArchive -ArchivePath $ArchivePath -ExtractDir $ExtractDir
    $BinaryPath = Join-Path $ExtractDir 'noca.exe'
    $BinaryFull = [IO.Path]::GetFullPath($BinaryPath)
    $ExtractFull = [IO.Path]::GetFullPath($ExtractDir).TrimEnd('\') + '\'
    if (-not $BinaryFull.StartsWith($ExtractFull, [StringComparison]::OrdinalIgnoreCase)) {
        throw ("Resolved noca.exe path is outside the extract directory: " + $BinaryFull)
    }
    if (-not (Test-Path -LiteralPath $BinaryPath -PathType Leaf)) {
        throw ("Archive " + $ArchiveName + " does not contain noca.exe.")
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $TargetPath = Join-Path $InstallDir 'noca.exe'
    Copy-Item -LiteralPath $BinaryPath -Destination $TargetPath -Force

    Write-Host ("Installed noca to " + $TargetPath)
} finally {
    Remove-Item -LiteralPath $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}

if (-not $NoModifyPath) {
    # Append to the User PATH only; the Machine PATH is never touched. The
    # Environment key is edited directly so %VAR% references and the value
    # kind survive the rewrite.
    $PathKey = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    try {
        $PathChanged = Add-NocaUserPathSegment -Key $PathKey -Dir $InstallDir
    } finally {
        $PathKey.Close()
    }
    if ($PathChanged) {
        # Setting a user variable through .NET sends WM_SETTINGCHANGE so new
        # processes see the PATH change; deleting NOCA_INSTALL_PATH_REFRESH,
        # which does not exist, changes nothing else.
        [Environment]::SetEnvironmentVariable('NOCA_INSTALL_PATH_REFRESH', $null, 'User')
        Write-Host ("Added " + $InstallDir + " to the User PATH.")
    } else {
        Write-Host ($InstallDir + " is already on the User PATH.")
    }
}

if (-not (Test-NocaPathSegment $env:Path $InstallDir)) {
    Write-Host ("Add " + $InstallDir + " to PATH before running noca.")
}