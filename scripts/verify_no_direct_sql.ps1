<# =============================================================================
# verify_no_direct_sql.ps1
# -----------------------------------------------------------------------------
# AUD-01 CI scan rule: forbid direct SQL state-promotion in production /
# verification scripts.
#
# This scanner is PRODUCTION-SAFE: it only READS files and reports violations.
# It does not modify, delete, or execute anything.
#
# What it detects (case-insensitive, flexible whitespace, single or double
# quotes around the value):
#   * UPDATE vehicle_gateway_bindings SET status='ACTIVE'
#   * UPDATE gateway_identities      SET key_status='ACTIVE'
#   * UPDATE gateways                SET status='ACTIVE'
#
# Where it is ALLOWED:
#   * scripts/test_only/**
#   * scripts/deprecated/**
#
# Anywhere else under scripts/ these patterns are a CI failure (exit 1).
#
# Usage:
#   pwsh scripts/verify_no_direct_sql.ps1
#   # or
#   powershell -File scripts/verify_no_direct_sql.ps1
# ============================================================================= #>
[CmdletBinding()]
param(
    [string]$ScriptsRoot
)

$ErrorActionPreference = "Stop"

# Resolve the scripts root robustly. $PSScriptRoot works under `powershell -File`
# and pwsh; $MyInvocation.MyCommand.Path is a fallback for older hosts.
if (-not $ScriptsRoot) {
    if ($PSScriptRoot) {
        $ScriptsRoot = $PSScriptRoot
    } elseif ($MyInvocation.MyCommand.Path) {
        $ScriptsRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
    } else {
        $ScriptsRoot = (Get-Location).Path
    }
}
$ScriptsRoot = (Resolve-Path -LiteralPath $ScriptsRoot).Path

# ---------------------------------------------------------------------------
# Build the dangerous-SQL patterns. Patterns are stored as REGEX (using \s+
# and ['""]) rather than literal SQL, which also prevents the scanner from
# matching its own source lines.
#
# Tier 1 (AUD-01 state-promotion): direct SQL that promotes gateway/identity/
#   binding status to ACTIVE, bypassing governance outbox + chain.
# Tier 2 (high-risk direct DML/DDL): direct UPDATE / INSERT / DELETE / ALTER
#   on core business tables outside test_only/deprecated, bypassing the
#   application's migration and audit mechanisms.
# ---------------------------------------------------------------------------
$active = "ACTIVE"
$dangerousPatterns = @(
    # --- Tier 1: AUD-01 direct SQL state-promotion ---
    [pscustomobject]@{
        Name    = "vehicle_gateway_bindings.status -> ACTIVE"
        Regex   = "UPDATE\s+vehicle_gateway_bindings\s+SET\s+status\s*=\s*['""]$active['""]"
        Tier    = 1
    },
    [pscustomobject]@{
        Name    = "gateway_identities.key_status -> ACTIVE"
        Regex   = "UPDATE\s+gateway_identities\s+SET\s+key_status\s*=\s*['""]$active['""]"
        Tier    = 1
    },
    [pscustomobject]@{
        Name    = "gateways.status -> ACTIVE"
        Regex   = "UPDATE\s+gateways\s+SET\s+status\s*=\s*['""]$active['""]"
        Tier    = 1
    },
    # --- Tier 2: high-risk direct DML/DDL on core business tables ---
    # UPDATE / ALTER on operator_audit_logs (audit integrity table)
    [pscustomobject]@{
        Name    = "ALTER operator_audit_logs (audit table schema change)"
        Regex   = "ALTER\s+TABLE\s+operator_audit_logs"
        Tier    = 2
    },
    [pscustomobject]@{
        Name    = "UPDATE operator_audit_logs (direct DML on audit table)"
        Regex   = "UPDATE\s+operator_audit_logs\s+SET"
        Tier    = 2
    },
    # UPDATE / ALTER on firmware_releases (OTA core table)
    [pscustomobject]@{
        Name    = "ALTER firmware_releases (OTA core table schema change)"
        Regex   = "ALTER\s+TABLE\s+firmware_releases"
        Tier    = 2
    },
    [pscustomobject]@{
        Name    = "UPDATE firmware_releases (direct DML on OTA core table)"
        Regex   = "UPDATE\s+firmware_releases\s+SET"
        Tier    = 2
    },
    # UPDATE / ALTER on evidence_events / evidence_batches (chain-of-custody)
    [pscustomobject]@{
        Name    = "ALTER evidence_events (evidence chain-of-custody schema change)"
        Regex   = "ALTER\s+TABLE\s+evidence_events"
        Tier    = 2
    },
    [pscustomobject]@{
        Name    = "UPDATE evidence_events (direct DML on evidence table)"
        Regex   = "UPDATE\s+evidence_events\s+SET"
        Tier    = 2
    },
    [pscustomobject]@{
        Name    = "ALTER evidence_batches (evidence chain-of-custody schema change)"
        Regex   = "ALTER\s+TABLE\s+evidence_batches"
        Tier    = 2
    },
    [pscustomobject]@{
        Name    = "UPDATE evidence_batches (direct DML on evidence batch table)"
        Regex   = "UPDATE\s+evidence_batches\s+SET"
        Tier    = 2
    },
    # UPDATE / ALTER on vehicles / gateways core tables
    [pscustomobject]@{
        Name    = "ALTER vehicles (core fleet table schema change)"
        Regex   = "ALTER\s+TABLE\s+vehicles"
        Tier    = 2
    },
    [pscustomobject]@{
        Name    = "ALTER gateways (core fleet table schema change)"
        Regex   = "ALTER\s+TABLE\s+gateways"
        Tier    = 2
    }
)

# Allowed subdirectories (path segments) where direct SQL promotion is permitted.
$allowedSegments = @("test_only", "deprecated")

# This scanner file must never flag itself.
$selfName = "verify_no_direct_sql.ps1"

$tier1Count = ($dangerousPatterns | Where-Object { $_.Tier -eq 1 }).Count
$tier2Count = ($dangerousPatterns | Where-Object { $_.Tier -eq 2 }).Count

Write-Host "=============================================="
Write-Host " AUD-01: direct SQL risk scanner"
Write-Host "=============================================="
Write-Host "Scripts root : $ScriptsRoot"
Write-Host "Scan targets : *.ps1, *.py, *.sh"
Write-Host "Allowed paths: " + ($allowedSegments -join ", ")
Write-Host "Patterns     : Tier1(state-promotion)=$tier1Count  Tier2(high-risk DML/DDL)=$tier2Count"
Write-Host ""

# Gather candidate files.
$files = Get-ChildItem -Path $ScriptsRoot -Recurse -File `
    -Include *.ps1, *.py, *.sh | Where-Object { $_.Name -ne $selfName }

if (-not $files) {
    Write-Host "No .ps1/.py/.sh files found under $ScriptsRoot"
    exit 0
}

$violations = New-Object System.Collections.Generic.List[object]
$allowedHits = New-Object System.Collections.Generic.List[object]

foreach ($file in $files) {
    # Normalize path to forward slashes for segment matching.
    $relPath = $file.FullName.Substring($ScriptsRoot.Length).TrimStart('\', '/') -replace '\\', '/'
    $segments = $relPath -split '/'

    $isAllowed = $false
    foreach ($seg in $segments) {
        if ($allowedSegments -contains $seg) { $isAllowed = $true; break }
    }

    $lines = Get-Content -LiteralPath $file.FullName -ErrorAction SilentlyContinue
    if (-not $lines) { continue }

    for ($i = 0; $i -lt $lines.Count; $i++) {
        $line = $lines[$i]
        foreach ($p in $dangerousPatterns) {
            if ($line -match $p.Regex) {
                $hit = [pscustomobject]@{
                    File    = $file.FullName
                    RelPath = $relPath
                    LineNo  = ($i + 1)
                    Line    = $line.Trim()
                    Rule    = $p.Name
                    Tier    = $p.Tier
                    Allowed = $isAllowed
                }
                if ($isAllowed) {
                    $allowedHits.Add($hit)
                } else {
                    $violations.Add($hit)
                }
            }
        }
    }
}

# Report allowed hits (informational), grouped by tier.
if ($allowedHits.Count -gt 0) {
    $t1Allowed = ($allowedHits | Where-Object { $_.Tier -eq 1 }).Count
    $t2Allowed = ($allowedHits | Where-Object { $_.Tier -eq 2 }).Count
    Write-Host ("Allowed direct-SQL hits (in test_only/ or deprecated/): {0}  (Tier1={1}, Tier2={2})" -f $allowedHits.Count, $t1Allowed, $t2Allowed)
    foreach ($h in $allowedHits) {
        $tierLabel = "Tier$($h.Tier)"
        Write-Host ("  [ALLOWED] [{0}] {1}:{2}  ({3})" -f $tierLabel, $h.RelPath, $h.LineNo, $h.Rule)
    }
    Write-Host ""
}

# Report violations, grouped by tier.
if ($violations.Count -gt 0) {
    $t1Viol = ($violations | Where-Object { $_.Tier -eq 1 }).Count
    $t2Viol = ($violations | Where-Object { $_.Tier -eq 2 }).Count
    Write-Host ("FAIL: {0} direct-SQL violation(s) outside allowed paths  (Tier1={1}, Tier2={2}):" -f $violations.Count, $t1Viol, $t2Viol)
    foreach ($v in $violations) {
        $tierLabel = "Tier$($v.Tier)"
        Write-Host ("  [VIOLATION] [{0}] {1}:{2}" -f $tierLabel, $v.RelPath, $v.LineNo)
        Write-Host ("      rule : {0}" -f $v.Rule)
        Write-Host ("      line : {0}" -f $v.Line)
    }
    Write-Host ""
    Write-Host "Tier 1: Direct SQL state-promotion of gateway binding / identity /"
    Write-Host "        gateway status is forbidden outside scripts/test_only/ and"
    Write-Host "        scripts/deprecated/. Use governance outbox + on-chain path."
    Write-Host "Tier 2: Direct DML/DDL (UPDATE / ALTER) on core business tables"
    Write-Host "        (audit, evidence, OTA, fleet) outside allowed paths bypasses"
    Write-Host "        migration governance and audit trail."
    Write-Host "(AUD-01 extended scanner)"
    exit 1
}

Write-Host "PASS: no direct SQL violations outside allowed paths. (AUD-01 extended)"
exit 0
