$ErrorActionPreference = 'Stop'

function Assert-True($Condition, [string]$Message) {
    if (-not $Condition) {
        throw $Message
    }
}

$latestPath = Join-Path $PSScriptRoot '..\runtime\gateway\ota\latest_install.json'
if (-not (Test-Path $latestPath)) {
    throw "latest_install.json not found: $latestPath"
}

$latest = Get-Content $latestPath -Raw | ConvertFrom-Json

$canonicalEvidenceId = if ($latest.canonical_evidence_id) { [string]$latest.canonical_evidence_id } else { [string]$latest.evidence_id }
$canonicalEvidenceStatus = [string]$latest.canonical_evidence_status
$wrapperAuditStatus = [string]$latest.wrapper_audit_status
$anchorStatus = [string]$latest.anchor_status
$anchorTxHash = [string]$latest.anchor_tx_hash
$anchorBlockNumber = $latest.anchor_block_number

Assert-True (-not [string]::IsNullOrWhiteSpace($canonicalEvidenceId)) 'canonical_evidence_id/evidence_id missing'
Assert-True (-not [string]::IsNullOrWhiteSpace($canonicalEvidenceStatus)) 'canonical_evidence_status missing'
Assert-True ($latest.install_status -eq 'INSTALL_SUCCESS') 'install_status must remain INSTALL_SUCCESS'

if ($wrapperAuditStatus -eq 'FAILED') {
    Assert-True ($latest.install_status -eq 'INSTALL_SUCCESS') 'wrapper audit failure must not downgrade install_status'
}

if ($anchorStatus -eq 'ANCHORED') {
    Assert-True (-not [string]::IsNullOrWhiteSpace($anchorTxHash)) 'ANCHORED requires anchor_tx_hash'
    Assert-True ($null -ne $anchorBlockNumber -and [int64]$anchorBlockNumber -gt 0) 'ANCHORED requires anchor_block_number'
}

if ((-not [string]::IsNullOrWhiteSpace($anchorTxHash)) -and ($null -eq $anchorBlockNumber)) {
    Assert-True ($anchorStatus -in @('ANCHOR_PENDING', 'PENDING_RECEIPT', 'BATCHED')) 'tx_hash without block_number must not be ANCHORED'
}

[pscustomobject]@{
    release_id = $latest.release_id
    install_status = $latest.install_status
    canonical_evidence_id = $canonicalEvidenceId
    canonical_evidence_status = $canonicalEvidenceStatus
    wrapper_audit_status = if ([string]::IsNullOrWhiteSpace($wrapperAuditStatus)) { 'NOT_USED' } else { $wrapperAuditStatus }
    anchor_status = $anchorStatus
    anchor_tx_hash = $anchorTxHash
    anchor_block_number = $anchorBlockNumber
} | ConvertTo-Json -Depth 4
