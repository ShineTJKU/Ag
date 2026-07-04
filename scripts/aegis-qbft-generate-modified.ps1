# AegisDrive QBFT Generate Script (Modified) - Adds deployer address to alloc
# Run this instead of aegis-qbft-generate.ps1

param([switch]$Force)

$ErrorActionPreference = "Stop"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  AegisDrive QBFT Config Generator (Modified)" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$outputDir = "infra\besu\qbft-final"
$besuImage = "hyperledger/besu:24.5.2"

# Check Docker
try { docker --version | Out-Null } catch { Write-Host "[FAIL] Docker not found" -ForegroundColor Red; exit 1 }

# Create temp work directory
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$projectDir = Split-Path -Parent $scriptDir
$tempDir = Join-Path $projectDir "runtime\qbft-gen-temp-$(Get-Random)"
New-Item -ItemType Directory -Force -Path $tempDir | Out-Null

try {
    # Create Besu operator config JSON (WITH DEPLOYER ADDRESS)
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
                # Pre-allocated accounts (from original)
                "627306090abaB3A6e1400e9345bC60c78a8BEf57" = @{ balance = "0x3635C9ADC5DEA00000" }
                "f17f52151EbEF6C7334FAD080c5704D77216b732" = @{ balance = "0x3635C9ADC5DEA00000" }
                "B415fAf4139fA65032DfF3482cfDA7cABc42e15F" = @{ balance = "0x3635C9ADC5DEA00000" }
                "068b8248b6Fe684875730C0a7d7d5c61A469A98e" = @{ balance = "0x3635C9ADC5DEA00000" }
                "Ba94B1A2e0BDa5029dC97e5635C40Cf6F75eFFC8" = @{ balance = "0x3635C9ADC5DEA00000" }
                "254501A4C5D61c547Bc2E8EEe0d26DBe7C03074f" = @{ balance = "0x3635C9ADC5DEA00000" }
                "9A35E3110cDD25776ADb0302047c5f7B22B586dA" = @{ balance = "0x3635C9ADC5DEA00000" }
                "57724c2390eCE5D8691C2bCB4021f116fC3f1050" = @{ balance = "0x3635C9ADC5DEA00000" }
                # ✅ ADDED: Deployer address (privkey: 0xcade...)
                "7e42dE45FB72d16e27B8B2F1f18427E85417813" = @{ balance = "0x3635C9ADC5DEA00000" }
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
    # ✅ Fix: Use UTF8 without BOM
    [System.IO.File]::WriteAllText($configPath, $configJson, [System.Text.Encoding]::UTF8)
    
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

    # Copy genesis
    $genSrc = Get-ChildItem -Path "$tempDir\output" -Recurse -Filter "genesis.json" | Select-Object -First 1
    if ($genSrc) {
        Copy-Item $genSrc.FullName "$outputDir\genesis.json" -Force
        Write-Host "  [OK] genesis.json (with deployer address)" -ForegroundColor Green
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
        }
    }

    # Copy static-nodes
    $staticSrc = Get-ChildItem -Path "$tempDir\output" -Recurse -Filter "static-nodes.json" | Select-Object -First 1
    if ($staticSrc) {
        Copy-Item $staticSrc.FullName "$outputDir\static-nodes.json" -Force
        Write-Host "  [OK] static-nodes.json" -ForegroundColor Green
    }

    Write-Host ""
    Write-Host "========================================" -ForegroundColor Green
    Write-Host " QBFT config generated (with deployer)!" -ForegroundColor Green
    Write-Host " Output: $outputDir\" -ForegroundColor Green
    Write-Host " Deployer address: 0x7e42dE45FB72d16e27B8B2F1f18427E85417813" -ForegroundColor Magenta
    Write-Host " Next: .\scripts\aegis-qbft-final-up.ps1" -ForegroundColor Green
    Write-Host "========================================" -ForegroundColor Green

} finally {
    # Clean up temp dir
    Remove-Item -Recurse -Force $tempDir -ErrorAction SilentlyContinue
}
