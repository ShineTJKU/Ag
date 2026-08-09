$ErrorActionPreference = 'Stop'

function Assert-Contains([string]$Path, [string[]]$Patterns) {
    $content = Get-Content $Path -Raw
    foreach ($pattern in $Patterns) {
        if ($content -notmatch [regex]::Escape($pattern)) {
            throw "$Path missing pattern: $pattern"
        }
    }
}

$qtPath = Join-Path $PSScriptRoot '..\cockpit-runtime\qt-cockpit\qml\OtaProcessPanel.qml'
$consolePath = Join-Path $PSScriptRoot '..\apps\console-web\src\views\gateway\GatewayManagementView.vue'

Assert-Contains $qtPath @(
    'key_delivery_mode',
    'gateway_key_algorithm',
    'gateway_key_unwrap_status',
    'canonical_evidence_id',
    'wrapper_audit_status',
    'anchor_status'
)

Assert-Contains $consolePath @(
    'key_delivery_mode',
    'gateway_key_algorithm',
    'gateway_key_unwrap_status',
    'canonical_evidence_id',
    'wrapper_audit_status',
    'anchor_status'
)

[pscustomobject]@{
    qt = 'PASS'
    console = 'PASS'
} | ConvertTo-Json -Depth 2
