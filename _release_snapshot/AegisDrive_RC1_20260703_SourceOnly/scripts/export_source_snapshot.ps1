<#
.SYNOPSIS
    Exports AegisDrive source code as a timestamped zip archive.
.DESCRIPTION
    Creates a zip snapshot of the project root, excluding build artifacts,
    dependencies, Docker volumes, caches, logs, and temporary directories.
#>

$ErrorActionPreference = "Stop"

$projectRoot = Resolve-Path "$PSScriptRoot\.."
$timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$outputName = "AegisDrive_source_snapshot_$timestamp.zip"
$outputPath = Join-Path $projectRoot $outputName

Write-Host "Project root : $projectRoot"
Write-Host "Output       : $outputPath"

# Ensure we don't accidentally include a previous snapshot
if (Test-Path $outputPath) {
    Remove-Item $outputPath -Force
}

# Exclusion patterns
$excludes = @(
    "*node_modules*",
    "*dist*",
    "*build*",
    "*build-runtime*",
    "*__pycache__*",
    "*.pytest_cache*",
    "*.git*",
    "*Docker volumes*",
    "*.log",
    "*.tmp-chrome-screenshots*",
    "*.tmp-chrome-screenshots\*",
    # Also exclude known temp clone dirs and the output zip itself
    "*_temp_clone_*",
    "*_tmp_*",
    "AegisDrive_source_snapshot_*.zip"
)

Write-Host "Excluding patterns: $($excludes -join ', ')"

$includeCount = 0
$excludeCount = 0

# Helper: test whether a relative path matches any exclude pattern
function Test-Excluded {
    param([string]$relativePath)
    foreach ($pattern in $excludes) {
        if ($relativePath -like $pattern) {
            return $true
        }
    }
    return $false
}

try {
    $rootPath = $projectRoot.Path.TrimEnd('\')
    $items = Get-ChildItem -Path $projectRoot -Force -Recurse -File | Where-Object {
        $relative = $_.FullName.Substring($rootPath.Length).TrimStart('\', '/')
        # Skip Windows special device names
        if ($_.Name -in @('nul', 'CON', 'PRN', 'AUX', 'NUL', 'CONIN$', 'CONOUT$', 'LPT1', 'COM1')) {
            $script:excludeCount++
            return $false
        }
        $excluded = Test-Excluded $relative
        if (-not $excluded) {
            $script:includeCount++
        } else {
            $script:excludeCount++
        }
        -not $excluded
    } | ForEach-Object {
        [pscustomobject]@{
            FullName = $_.FullName
            Relative = $_.FullName.Substring($rootPath.Length).TrimStart('\', '/')
        }
    }

    if (-not $items) {
        Write-Error "No files to archive after filtering."
        exit 1
    }

    Add-Type -AssemblyName System.IO.Compression
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::Open($outputPath, [System.IO.Compression.ZipArchiveMode]::Create)
    try {
        foreach ($item in $items) {
            try {
                [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile(
                    $zip,
                    $item.FullName,
                    $item.Relative.Replace('\', '/'),
                    [System.IO.Compression.CompressionLevel]::Optimal
                ) | Out-Null
            } catch {
                $script:excludeCount++
                Write-Warning "Skipped locked/unreadable file: $($item.Relative)"
            }
        }
    } finally {
        $zip.Dispose()
    }
} catch {
    Write-Error "Source snapshot failed: $_"
    exit 1
}

$fileSize = (Get-Item $outputPath).Length
$fileSizeMB = [math]::Round($fileSize / 1MB, 2)

Write-Host ""
Write-Host "=== Source Snapshot Created ==="
Write-Host "  Path         : $outputPath"
Write-Host "  Size         : $fileSizeMB MB"
Write-Host "  Included     : $includeCount top-level entries"
Write-Host "  Excluded     : $excludeCount top-level entries"
Write-Host "=============================="
Write-Host $outputPath
