param(
    [Parameter(Mandatory = $true)]
    [string]$AospRoot,
    [string]$OutputDir = "evidence/current/TASK-049-AAOS-NATIVE-PRODUCT-BUILD/preflight"
)

$ErrorActionPreference = "Stop"
$resolvedRoot = (Resolve-Path -LiteralPath $AospRoot -ErrorAction Stop).Path
$resolvedOut = [IO.Path]::GetFullPath((Join-Path (Get-Location) $OutputDir))
New-Item -ItemType Directory -Force -Path $resolvedOut | Out-Null

$checks = [ordered]@{}
$checks.aosp_root = $resolvedRoot
$checks.envsetup = Test-Path -LiteralPath (Join-Path $resolvedRoot "build/envsetup.sh")
$checks.frameworks_base = Test-Path -LiteralPath (Join-Path $resolvedRoot "frameworks/base")
$checks.device_generic_car = Test-Path -LiteralPath (Join-Path $resolvedRoot "device/generic/car")
$checks.repo_manifest = Test-Path -LiteralPath (Join-Path $resolvedRoot ".repo/manifest.xml")
$checks.java = [bool](Get-Command java -ErrorAction SilentlyContinue)
$checks.git = [bool](Get-Command git -ErrorAction SilentlyContinue)
$checks.disk_free_bytes = (Get-PSDrive -Name ((Split-Path -Qualifier $resolvedRoot).TrimEnd(':'))).Free
$checks.required_product = Test-Path -LiteralPath (Join-Path $resolvedRoot "device/generic/car/sdk_car_x86_64.mk")

$checks | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $resolvedOut "preflight.json") -Encoding utf8
$checks.GetEnumerator() | ForEach-Object { "$($_.Key)=$($_.Value)" } |
    Set-Content -LiteralPath (Join-Path $resolvedOut "preflight.env") -Encoding utf8

$missing = @("envsetup", "frameworks_base", "device_generic_car", "repo_manifest", "required_product") |
    Where-Object { -not $checks[$_] }
if ($missing.Count -gt 0) {
    "BLOCKED_PRECONDITION: missing $($missing -join ', ')" |
        Set-Content -LiteralPath (Join-Path $resolvedOut "result.txt") -Encoding utf8
    exit 2
}

"PASS: AOSP product build prerequisites discovered" |
    Set-Content -LiteralPath (Join-Path $resolvedOut "result.txt") -Encoding utf8
exit 0
