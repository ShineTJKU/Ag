# Extract COUNT SUMMARY + verdict lines from all audit matrices for final report backfill.
# Usage: pwsh -File _extract_counts.ps1
$dir = "C:\Users\29170\Desktop\AegisDrive\outputs\governance-freeze-survey-2026-08-15"
Get-ChildItem $dir -File -Filter "*.md" | Where-Object { $_.Name -ne "_AUDIT_PROTOCOL.md" } | Sort-Object Name | ForEach-Object {
    Write-Output "===== $($_.Name) ====="
    Select-String -Path $_.FullName -Pattern '^[A-Z][A-Z0-9_]*_COUNT\s*=\s*\S+', '^[A-Z][A-Z0-9_]*(READY|CLEAR|VERDICT|TOTAL|FROZEN|VIOLATION|GAP|CONFLICT|COLLISION|BYPASS|WRITER|OWNER|DECISION|DRIFT|MISSING|REQUIRED|COUNT)\s*=\s*\S+' | ForEach-Object { $_.Line }
}