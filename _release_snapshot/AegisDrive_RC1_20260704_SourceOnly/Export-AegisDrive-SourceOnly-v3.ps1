# Export-AegisDrive-SourceOnly-v3.ps1
# AegisDrive source-only audit pack exporter.
# Place this file in the AegisDrive project root and run:
#   powershell -NoProfile -ExecutionPolicy Bypass -File .\Export-AegisDrive-SourceOnly-v3.ps1
#
# v3 fixes:
# - avoids markdown backtick parsing issues
# - avoids "$rel:" PowerShell variable parsing issue
# - excludes previous _source_audit_staging_* output folders

param(
    [string]$Root = (Get-Location).Path,
    [string]$OutputDir = "",
    [int]$MaxFileMB = 5,
    [bool]$IncludeEnvFiles = $false
)

$ErrorActionPreference = "Stop"

function Write-Info([string]$msg) {
    Write-Host "[INFO] $msg" -ForegroundColor Cyan
}

function Write-WarnMsg([string]$msg) {
    Write-Host "[WARN] $msg" -ForegroundColor Yellow
}

function Get-RelativePathSafe([string]$BasePath, [string]$FullPath) {
    $base = [System.IO.Path]::GetFullPath($BasePath).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar
    $full = [System.IO.Path]::GetFullPath($FullPath)
    if ($full.StartsWith($base, [System.StringComparison]::OrdinalIgnoreCase)) {
        return $full.Substring($base.Length).Replace('\', '/')
    }
    return $full.Replace('\', '/')
}

function Test-PathSegmentExcluded([string]$RelativePath) {
    $segments = $RelativePath -split '[\\/]'

    $excludedDirNames = @(
        ".git", ".svn", ".hg",
        ".venv", ".venv314", "venv", "env",
        "node_modules",
        "__pycache__", ".pytest_cache", ".mypy_cache", ".ruff_cache", ".cache",
        "dist", "build", "out", "target", ".next", ".nuxt",
        "coverage", "htmlcov",
        ".idea", ".vscode",
        "logs", "log", "tmp", "temp",
        "data", "volumes", "volume", "mysql-data", "minio-data", "besu-data",
        "artifacts", "cache",
        "site-packages",
        ".gradle", ".mvn"
    )

    foreach ($seg in $segments) {
        if ($excludedDirNames -contains $seg) {
            return $true
        }
        if ($seg -like "_source_audit_staging_*") {
            return $true
        }
    }

    return $false
}

function Test-FileIncluded([System.IO.FileInfo]$File) {
    $rel = Get-RelativePathSafe -BasePath $RootFull -FullPath $File.FullName
    $name = $File.Name
    $ext = $File.Extension.ToLowerInvariant()

    if (Test-PathSegmentExcluded $rel) {
        return $false
    }

    if ($File.Length -gt ($MaxFileMB * 1024 * 1024)) {
        return $false
    }

    $excludedExtensions = @(
        ".zip", ".7z", ".rar", ".tar", ".gz", ".tgz", ".bz2", ".xz",
        ".iso", ".img", ".qcow2", ".vmdk",
        ".db", ".sqlite", ".sqlite3", ".mdb",
        ".log",
        ".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp", ".ico",
        ".mp4", ".mov", ".avi", ".mkv", ".mp3", ".wav",
        ".glb", ".gltf", ".fbx", ".blend", ".obj", ".mtl", ".stl",
        ".exe", ".dll", ".pdb", ".lib", ".o", ".a", ".so", ".dylib",
        ".class", ".jar", ".war",
        ".pyc", ".pyo",
        ".bin"
    )

    if ($excludedExtensions -contains $ext) {
        return $false
    }

    if (-not $IncludeEnvFiles) {
        if ($name -eq ".env" -or $name -like ".env.*") {
            if ($name -ne ".env.example" -and $name -notlike "*.example") {
                return $false
            }
        }
    }

    $includedExtensions = @(
        ".c", ".cc", ".cpp", ".cxx", ".h", ".hh", ".hpp", ".hxx",
        ".py", ".pyi",
        ".go", ".rs", ".java", ".kt", ".cs",
        ".js", ".jsx", ".ts", ".tsx", ".vue", ".mjs", ".cjs",
        ".html", ".css", ".scss", ".less",
        ".json", ".jsonc", ".yaml", ".yml", ".toml", ".ini", ".cfg", ".conf",
        ".md", ".txt", ".rst",
        ".sql", ".sol",
        ".ps1", ".bat", ".cmd", ".sh",
        ".dockerignore", ".gitignore", ".editorconfig"
    )

    $includedExactNames = @(
        "Dockerfile", "dockerfile",
        "CMakeLists.txt",
        "Makefile", "makefile",
        "package.json", "package-lock.json", "pnpm-lock.yaml", "pnpm-workspace.yaml",
        "yarn.lock",
        "pyproject.toml", "requirements.txt", "requirements-dev.txt",
        "go.mod", "go.sum",
        "tsconfig.json", "vite.config.ts", "vite.config.js",
        "README", "README.md",
        ".env.example",
        ".dockerignore", ".gitignore"
    )

    if ($includedExactNames -contains $name) {
        return $true
    }

    if ($includedExtensions -contains $ext) {
        return $true
    }

    return $false
}

$RootFull = [System.IO.Path]::GetFullPath($Root)
if (-not (Test-Path $RootFull -PathType Container)) {
    throw "Project root does not exist: $RootFull"
}

if ([string]::IsNullOrWhiteSpace($OutputDir)) {
    $OutputDir = $RootFull
}
$OutputFull = [System.IO.Path]::GetFullPath($OutputDir)
New-Item -ItemType Directory -Force -Path $OutputFull | Out-Null

$timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$packName = "AegisDrive_SourceOnly_AuditPack_$timestamp"
$staging = Join-Path $OutputFull "_source_audit_staging_$timestamp"
$zipPath = Join-Path $OutputFull "$packName.zip"

if (Test-Path $staging) {
    Remove-Item $staging -Recurse -Force
}
New-Item -ItemType Directory -Force -Path $staging | Out-Null

Write-Info "Project root: $RootFull"
Write-Info "Output dir: $OutputFull"
Write-Info "Max included single file size: $MaxFileMB MB"
Write-Info "Scanning source files..."

$files = Get-ChildItem -Path $RootFull -Recurse -File -Force -ErrorAction SilentlyContinue |
    Where-Object { Test-FileIncluded $_ } |
    Sort-Object FullName

Write-Info "Matched auditable files: $($files.Count)"

$manifest = New-Object System.Collections.Generic.List[object]
$treeLines = New-Object System.Collections.Generic.List[string]
$treeLines.Add("AegisDrive Source Audit Tree")
$treeLines.Add("GeneratedAt: $(Get-Date -Format o)")
$treeLines.Add("Root: $RootFull")
$treeLines.Add("")

$copied = 0
$totalBytes = 0

foreach ($file in $files) {
    $rel = Get-RelativePathSafe -BasePath $RootFull -FullPath $file.FullName
    $dest = Join-Path $staging ($rel -replace '/', [System.IO.Path]::DirectorySeparatorChar)
    $destDir = Split-Path $dest -Parent
    New-Item -ItemType Directory -Force -Path $destDir | Out-Null

    Copy-Item -LiteralPath $file.FullName -Destination $dest -Force

    $sha = (Get-FileHash -Algorithm SHA256 -LiteralPath $file.FullName).Hash.ToLowerInvariant()

    $manifest.Add([PSCustomObject]@{
        path = $rel
        size_bytes = $file.Length
        sha256 = $sha
        last_write_time = $file.LastWriteTime.ToString("o")
    })

    $treeLines.Add("[F] $rel`t$($file.Length) bytes")

    $copied++
    $totalBytes += $file.Length
}

$manifestPath = Join-Path $staging "SOURCE_AUDIT_MANIFEST.json"
$treePath = Join-Path $staging "SOURCE_AUDIT_TREE.txt"
$rulePath = Join-Path $staging "SOURCE_AUDIT_RULES.md"
$suspiciousPath = Join-Path $staging "SUSPICIOUS_PATTERNS_REPORT.md"

$manifest | ConvertTo-Json -Depth 6 | Set-Content -Path $manifestPath -Encoding UTF8
$treeLines | Set-Content -Path $treePath -Encoding UTF8

$rules = New-Object System.Collections.Generic.List[string]
$rules.Add("# AegisDrive Source Audit Pack Rules")
$rules.Add("")
$rules.Add("GeneratedAt: $(Get-Date -Format o)")
$rules.Add("")
$rules.Add("Included: source code, config, scripts, smart contracts, SQL, Docker/K8s files and Markdown documents.")
$rules.Add("")
$rules.Add("Excluded: dependency folders, VCS metadata, virtual environments, build outputs, caches, logs, database volumes, archives, 3D assets, media files and binaries.")
$rules.Add("")
$rules.Add("Security note: real .env files are excluded by default. Only .env.example is included unless IncludeEnvFiles is enabled.")
$rules.Add("")
$rules.Add("Source root: $RootFull")
$rules.Add("")
$rules.Add("File count: $copied")
$rules.Add("")
$rules.Add("Total source bytes: $totalBytes")
$rules | Set-Content -Path $rulePath -Encoding UTF8

Write-Info "Scanning suspicious implementation patterns..."

$patterns = @(
    @{ name = "hardcoded_success"; regex = "status\s*[:=]\s*['""]?(ok|success|pass|healthy|normal)['""]?" },
    @{ name = "fake_or_mock"; regex = "(fake|mock|stub|dummy|placeholder|hardcoded|hard-code|todo|fixme)" },
    @{ name = "fake_chain_fields"; regex = "(tx_hash|transactionHash|block_number|blockNumber|anchored)\s*[:=]\s*['""]?(0x[a-fA-F0-9]{4,}|true|1)" },
    @{ name = "silent_fallback"; regex = "(fallback|catch\s*\(|except\s+|return\s+true|return\s+False|return\s+None)" },
    @{ name = "forced_pass"; regex = "(PASS|PARTIAL|FAILED|SKIPPED|healthy\s*[:=]\s*true|anchored\s*[:=]\s*true)" },
    @{ name = "localhost_dependency"; regex = "(127\.0\.0\.1|localhost|8545|8000|8001|8200|8300)" }
)

$suspicious = New-Object System.Collections.Generic.List[string]
$suspicious.Add("# Suspicious Patterns Report")
$suspicious.Add("")
$suspicious.Add("GeneratedAt: $(Get-Date -Format o)")
$suspicious.Add("")
$suspicious.Add("This is only a keyword pre-scan, not a final audit conclusion.")
$suspicious.Add("It helps locate possible hardcoded success, fake chain status, mock fallback, shallow tests and static frontend data.")
$suspicious.Add("")

$scanableExt = @(".py", ".go", ".js", ".jsx", ".ts", ".tsx", ".vue", ".cpp", ".hpp", ".h", ".c", ".cc", ".java", ".sol", ".json", ".yaml", ".yml", ".md", ".ps1", ".sh", ".bat")

foreach ($file in Get-ChildItem -Path $staging -Recurse -File -Force) {
    if ($file.Name -in @("SOURCE_AUDIT_MANIFEST.json", "SOURCE_AUDIT_TREE.txt", "SOURCE_AUDIT_RULES.md", "SUSPICIOUS_PATTERNS_REPORT.md")) {
        continue
    }

    if ($scanableExt -notcontains $file.Extension.ToLowerInvariant()) {
        continue
    }

    $rel = Get-RelativePathSafe -BasePath $staging -FullPath $file.FullName

    try {
        $lines = Get-Content -LiteralPath $file.FullName -Encoding UTF8 -ErrorAction Stop
    } catch {
        try {
            $lines = Get-Content -LiteralPath $file.FullName -ErrorAction Stop
        } catch {
            continue
        }
    }

    for ($i = 0; $i -lt $lines.Count; $i++) {
        $line = [string]$lines[$i]
        foreach ($p in $patterns) {
            if ($line -match $p.regex) {
                $trimmed = $line.Trim()
                if ($trimmed.Length -gt 240) {
                    $trimmed = $trimmed.Substring(0, 240) + "..."
                }
                $entry = "- [{0}] {1}:{2}" -f $p.name, $rel, ($i + 1)
                $suspicious.Add($entry)
                $suspicious.Add("  > $trimmed")
                break
            }
        }
    }
}

$suspicious | Set-Content -Path $suspiciousPath -Encoding UTF8

if (Test-Path $zipPath) {
    Remove-Item $zipPath -Force
}

Write-Info "Creating zip..."
Compress-Archive -Path (Join-Path $staging "*") -DestinationPath $zipPath -Force

$zipSize = (Get-Item $zipPath).Length
Write-Info "Source audit pack created: $zipPath"
Write-Info "Zip size: $([Math]::Round($zipSize / 1MB, 2)) MB"
Write-Info "Included files: $copied"
Write-Info "Included source size: $([Math]::Round($totalBytes / 1MB, 2)) MB"

Write-Host ""
Write-Host "Next steps:" -ForegroundColor Green
Write-Host "1. Open the zip and confirm it does not contain .env secrets, node_modules, .venv314, .git, 3DFront, glb/fbx/blend, dist/build."
Write-Host "2. Send the zip or SUSPICIOUS_PATTERNS_REPORT.md for fake-implementation audit."
Write-Host "3. If the zip is still too large, run:"
Write-Host "   powershell -NoProfile -ExecutionPolicy Bypass -File .\Export-AegisDrive-SourceOnly-v3.ps1 -MaxFileMB 1"
