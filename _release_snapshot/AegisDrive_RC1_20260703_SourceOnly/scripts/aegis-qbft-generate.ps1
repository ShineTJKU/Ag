# AegisDrive QBFT Generate Script (PowerShell)
# Generates 4 validator + 1 rpc node QBFT config using Besu operator tool.
# Use -Force to overwrite existing config.

param([switch]$Force)

$ErrorActionPreference = "Stop"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AegisDrive QBFT Config Generator" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$outputDir = "infra\besu\qbft-final"
$besuImage = "hyperledger/besu:24.5.2"

# Check Docker
try { docker --version | Out-Null } catch { Write-Host "[FAIL] Docker not found" -ForegroundColor Red; exit 1 }

# Check if we have aegisdrive tag, else pull and tag
$localBesu = docker images -q aegisdrive/besu:24.5.2-qbft-final 2>$null
$localHyperledger = docker images -q $besuImage 2>$null
if (-not $localBesu -and -not $localHyperledger) {
    Write-Host "[INFO] Pulling $besuImage..." -ForegroundColor Cyan
    docker pull $besuImage
}
if (-not $localBesu) {
    docker tag $besuImage aegisdrive/besu:24.5.2-qbft-final
    Write-Host "[OK] Tagged aegisdrive/besu:24.5.2-qbft-final" -ForegroundColor Green
}

# Check if config already exists
if ((Test-Path "$outputDir\genesis.json") -and (Test-Path "$outputDir\static-nodes.json") -and -not $Force) {
    Write-Host "[SKIP] QBFT config already exists. Use -Force to regenerate." -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Existing validator nodekeys at: $outputDir\validator-{1..4}\nodekey" -ForegroundColor Cyan
    Write-Host "Existing rpc nodekey at: $outputDir\rpc-node\nodekey" -ForegroundColor Cyan
    exit 0
}

# Create temp work directory
$tempDir = "runtime\qbft-gen-temp-$(Get-Random)"
New-Item -ItemType Directory -Force -Path $tempDir | Out-Null

try {
    # Create Besu operator config JSON
    $operatorConfig = @{
        blockchain = @{
            blockperiodseconds = 2
            epochlength = 30000
            requesttimeoutseconds = 10
            emptyblockperiodseconds = 60
        }
        genesis = @{
            config = @{
                chainId = 20261209
                qbft = @{
                    blockperiodseconds = 2
                    epochlength = 30000
                }
                berlinBlock = 0
                londonBlock = 0
            }
            gasLimit = "0x1fffffffffffff"
            difficulty = "0x1"
            alloc = @{
                "627306090abaB3A6e1400e9345bC60c78a8BEf57" = @{ balance = "0x3635C9ADC5DEA00000" }
                "f17f52151EbEF6C7334FAD080c5704D77216b732" = @{ balance = "0x3635C9ADC5DEA00000" }
            }
        }
        nodes = @(
            @{ name = "validator-1" },
            @{ name = "validator-2" },
            @{ name = "validator-3" },
            @{ name = "validator-4" },
            @{ name = "rpc-node" }
        )
        nodeKeys = @(
            @{ file = "validator-1/nodekey" },
            @{ file = "validator-2/nodekey" },
            @{ file = "validator-3/nodekey" },
            @{ file = "validator-4/nodekey" },
            @{ file = "rpc-node/nodekey" }
        )
    }

    $configJson = $operatorConfig | ConvertTo-Json -Depth 10
    $configPath = "$tempDir\qbfConfig.json"
    $configJson | Set-Content -Path $configPath -Encoding UTF8

    Write-Host "[INFO] Running Besu operator generate-blockchain-config..." -ForegroundColor Cyan
    Write-Host "[INFO] This may take a moment..." -ForegroundColor Cyan

    docker run --rm -v "${pwd}\${tempDir}:/work" $besuImage operator generate-blockchain-config `
        --config-file=/work/qbfConfig.json --to=/work/output 2>&1

    # Copy generated files
    Write-Host "[INFO] Copying generated files to $outputDir..." -ForegroundColor Cyan

    # Create output directories
    foreach ($dir in @("$outputDir", "$outputDir\validator-1", "$outputDir\validator-2", "$outputDir\validator-3", "$outputDir\validator-4", "$outputDir\rpc-node")) {
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
    }

    # Copy genesis (there should be one in the output)
    $genSrc = Get-ChildItem -Path "$tempDir\output" -Recurse -Filter "genesis.json" | Select-Object -First 1
    if ($genSrc) {
        Copy-Item $genSrc.FullName "$outputDir\genesis.json" -Force
        Write-Host "  [OK] genesis.json" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] genesis.json not found in output" -ForegroundColor Red
    }

    # Copy nodekeys and static-nodes
    $keyDirs = Get-ChildItem -Path "$tempDir\output" -Directory
    foreach ($kd in $keyDirs) {
        $name = $kd.Name
        $destNodeDir = $null
        if ($name -match "validator-1|validator1") { $destNodeDir = "$outputDir\validator-1" }
        elseif ($name -match "validator-2|validator2") { $destNodeDir = "$outputDir\validator-2" }
        elseif ($name -match "validator-3|validator3") { $destNodeDir = "$outputDir\validator-3" }
        elseif ($name -match "validator-4|validator4") { $destNodeDir = "$outputDir\validator-4" }
        elseif ($name -match "rpc") { $destNodeDir = "$outputDir\rpc-node" }

        if ($destNodeDir) {
            $keyFile = Get-ChildItem -Path $kd.FullName -Filter "key*" | Select-Object -First 1
            if (-not $keyFile) { $keyFile = Get-ChildItem -Path $kd.FullName -Filter "nodekey*" | Select-Object -First 1 }
            if ($keyFile) {
                Copy-Item $keyFile.FullName "$destNodeDir\nodekey" -Force
                Write-Host "  [OK] $($destNodeDir.Split('\')[-1])/nodekey" -ForegroundColor Green
            }
            $pubFile = Get-ChildItem -Path $kd.FullName -Filter "key.pub" | Select-Object -First 1
            if ($pubFile) {
                $pubContent = Get-Content $pubFile.FullName -Raw
                Write-Host "    address: $($pubContent.Trim().Substring(0, [Math]::Min(42, $pubContent.Trim().Length)))" -ForegroundColor DarkGray
            }
        }
    }

    # Copy static-nodes
    $staticSrc = Get-ChildItem -Path "$tempDir\output" -Recurse -Filter "static-nodes.json" | Select-Object -First 1
    if ($staticSrc) {
        Copy-Item $staticSrc.FullName "$outputDir\static-nodes.json" -Force
        Write-Host "  [OK] static-nodes.json" -ForegroundColor Green
    }

    # Mark as LOCAL_DEMO_ONLY
    $readmeContent = @"
# LOCAL_DEMO_ONLY
# Generated by scripts/aegis-qbft-generate.ps1
# DO NOT use these keys in production.
# For production deployment, generate new keys per server.
"@
    Set-Content -Path "$outputDir\README.md" -Value $readmeContent

    Write-Host ""
    Write-Host "========================================" -ForegroundColor Green
    Write-Host " QBFT config generated!" -ForegroundColor Green
    Write-Host " Output: $outputDir\" -ForegroundColor Green
    Write-Host " Next: .\scripts\aegis-qbft-final-up.ps1" -ForegroundColor Green
    Write-Host "========================================" -ForegroundColor Green

} finally {
    # Clean up temp dir
    Remove-Item -Recurse -Force $tempDir -ErrorAction SilentlyContinue
}
