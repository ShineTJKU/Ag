param(
    [string]$CloudBaseUrl = "http://127.0.0.1:8000"
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$ts = Get-AegisTimestamp
$log = Join-Path $logsDir "evidence_anchor_$ts.log"
$summary = Join-Path $logsDir "evidence_anchor_$ts.md"

$token = Get-AegisAdminToken -BaseUrl $CloudBaseUrl
$auth = Get-AegisAuthHeaders -Token $token

Write-AegisLog $log "Triggering demo flow to generate evidence"
& powershell -ExecutionPolicy Bypass -File (Join-Path $root "scripts\demo_aegisdrive_full_flow.ps1") | Tee-Object -FilePath $log -Append | Out-Host

$statusBefore = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/evidence/status" -Headers $auth
$events = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/evidence/events" -Headers $auth
Assert-Aegis ($events.ok) "Failed to read evidence events"
$eventList = @($events.json)
Assert-Aegis ($eventList.Count -gt 0) "No evidence events found"
$latestEvent = $eventList[0]

$batch = Invoke-AegisJson -Method POST -Url "$CloudBaseUrl/api/v1/evidence/batch-anchor" -Headers $auth -Body @{}
Assert-Aegis ($batch.ok) "Batch anchor request failed"

$batches = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/evidence/batches" -Headers $auth
$latestBatch = if ($batches.ok -and @($batches.json).Count -gt 0) { @($batches.json)[0] } else { $null }

$receiptState = "UNKNOWN"
$chainTx = $null
if ($latestBatch -and $latestBatch.tx_hash) {
    $chainTx = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/chain/tx/$($latestBatch.tx_hash)" -Headers $auth
    if ($latestBatch.block_number) {
        $receiptState = "ANCHORED"
    } else {
        $receiptState = "PENDING_RECEIPT"
    }
} else {
    $receiptState = "PENDING_RECEIPT"
}

$statusAfter = Invoke-AegisJson -Method GET -Url "$CloudBaseUrl/api/v1/evidence/status" -Headers $auth

$finalLabel = if ($receiptState -eq "ANCHORED") {
    "PASS / ANCHORED"
} else {
    "PARTIAL / PENDING_RECEIPT"
}

$latestBatchText = if ($latestBatch) { $latestBatch | ConvertTo-Json -Depth 20 } else { "{}" }
$chainTxText = if ($chainTx) { $chainTx.body_text } else { "{}" }
$md = @(
    "# AegisDrive Evidence Anchor Integration Summary",
    "",
    "- Timestamp: $ts",
    "- Final: $finalLabel",
    "",
    "## Status Before",
    "",
    '```json',
    $statusBefore.body_text,
    '```',
    "",
    "## Latest Evidence Event",
    "",
    '```json',
    ($latestEvent | ConvertTo-Json -Depth 20),
    '```',
    "",
    "## Batch Anchor Response",
    "",
    '```json',
    $batch.body_text,
    '```',
    "",
    "## Latest Batch",
    "",
    '```json',
    $latestBatchText,
    '```',
    "",
    "## Chain Receipt",
    "",
    '```json',
    $chainTxText,
    '```',
    "",
    "## Status After",
    "",
    '```json',
    $statusAfter.body_text,
    '```'
) -join "`r`n"

$md | Out-File -FilePath $summary -Encoding utf8
Write-AegisLog $log "Summary written to $summary"

if ($receiptState -ne "ANCHORED") {
    throw "PARTIAL / PENDING_RECEIPT"
}
