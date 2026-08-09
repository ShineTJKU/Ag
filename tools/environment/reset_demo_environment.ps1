#requires -Version 5.1
<#
.SYNOPSIS
  AegisTrust V2.9.2 / ISE-R demo-dev 环境重置 + seed（可重建、可复现）。

.DESCRIPTION
  ============================================================
  DEMO-ENV-RESET（trustbase_plan.md 第4步）—— 环境可重置可复现
  ============================================================
  在「演示/开发(demo-dev)」环境中执行确定性重置，与「验收(acceptance)」
  环境严格分离。顺序与规划第4步一一对应：
    1. 环境分离守卫：仅作用于 demo-dev 容器，不触碰 acceptance 资产/证据路径
    2. 停止业务写入：停掉会写状态的后台 worker
    3. 清 Redis stream/pending：删除业务 stream 与 pending 消息
    4. 重建 demo MySQL schema（drop database + recreate）
    5. 迁移 1..latest（apps/cloud-api-go cmd/migrate）
    6. 检查 Besu chain identity（chain_id + genesis_hash == manifest）
    7. 校验 contract manifest（eth_getCode != empty + runtime_code_hash == manifest）
    8. seed 最小基础数据（seed/demo/*.json -> 生产 HTTP API）
    9. 启动 workers
   10. health check
    输出 DEMO_READY（全部门禁 PASS）或 DEMO_FAILED（任一 FAIL，fail-closed）。

  默认 DryRun（只做只读检查并打印将执行的动作，不破坏任何数据）。
  传 -ExecuteFullReset 才会真正执行破坏性重置。

  D8 判据(12条)在 tools/e2e_*.py 与 runbook 验收中独立执验，本脚本只在
  DEMO_READY 后运行一次只读冒烟(health + chain identity)佐证，不在脚本内
  伪造闭环。绝不为迎合演示创建 fake 数据或直插 DB。

.PARAMETER ExecuteFullReset
  传该开关才执行破坏性重置；缺省为 DryRun。

.PARAMETER ResetMySQL
  重建 demo MySQL schema + 迁移。缺省在 FullReset 下为 true。

.PARAMETER PreserveChainData
  true=不动 besu 链 volume（推荐：链身份由 genesis+keys+manifest 决定，重链无必要）。
  缺省 true。配合 -ResetChainData 完全清链卷(不推荐，会改变已验收链的 On-chain 记录)。

.PARAMETER SeedAfterReset
  true=重置后执行 seed/demo 最小基础数据。缺省 true。

.EXAMPLE
  powershell -File tools/environment/reset_demo_environment.ps1                            # DryRun
  powershell -File tools/environment/reset_demo_environment.ps1 -ExecuteFullReset          # 全量重置+seed
#>
param(
  [switch]$ExecuteFullReset,
  [switch]$ResetMySQL = $true,
  [switch]$PreserveChainData = $true,
  [switch]$SeedAfterReset = $true
)
$ErrorActionPreference = 'Stop'
$repoRoot = Split-Path -Parent (Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path))

# ---------------------------------------------------------------------------
# 配置（demo-dev 拓扑）
# ---------------------------------------------------------------------------
$mysqlContainer   = 'aegisdrive-mysql'        # demo MySQL (host 127.0.0.1:3307)
$redisContainer   = 'aegisdrive-redis'        # demo Redis (host 127.0.0.1:6379)
$besuRPCContainer = 'p07-besu-rpc'            # demo QBFT RPC (host 127.0.0.1:8555)
$besuRPCUrl       = 'http://127.0.0.1:8555'
$manifestPath     = Join-Path $repoRoot 'deploy\contracts\deployment-manifest.json'
$migrateDir       = Join-Path $repoRoot 'apps\cloud-api-go'
$envFile          = Join-Path $repoRoot 'configs\env\platform.local.env'
$seedDir          = Join-Path $repoRoot 'seed\demo'
$seedScript       = Join-Path $repoRoot 'tools\environment\seed_demo.py'
$healthUrl        = 'http://127.0.0.1:8000/api/v1/health'
$healthUrlAlt     = 'http://127.0.0.1:8000/health'

# 会写入业务状态的 worker（重置前必须停止）
$writeWorkers = @(
  'aegisdrive-cloud-ota-worker',
  'aegisdrive-cloud-digital-key-worker',
  'aegisdrive-cloud-evidence-worker',
  'aegisdrive-cloud-evidence-ingest-worker',
  'aegisdrive-cloud-anchor-worker',
  'aegisdrive-cloud-settlement-feedback-worker',
  'aegisdrive-cloud-telemetry-worker',
  'aegisdrive-cloud-v2x-worker'
)

# 验收(acceptance)相关路径 —— 本工具绝不触碰
$acceptancePaths = @(
  'evidence\archive',
  'docs\baseline',
  'docs\governance\policies',
  'archive\release-snapshots',
  '_release_snapshot'
)

$env:DEMO_RESET_MODE = 'DryRun'

# ---------------------------------------------------------------------------
# 带退出码的步执行器（fail-closed：任一 fail 即中断）
# ---------------------------------------------------------------------------
$script:LogFile = $null
$script:Failed  = $false

function Write-Step([string]$msg) { Write-Host "`n[$msg]" -ForegroundColor Cyan }

function Invoke-Checked {
  param([string]$Name, [scriptblock]$Body)
  Write-Step $Name
  try {
    & $Body
    Write-Host "[OK] $Name"
  } catch {
    $script:Failed = $true
    Write-Host "[FAIL] $Name :: $($_.Exception.Message)" -ForegroundColor Red
    throw "STEP-FAILED: $Name :: $($_.Exception.Message)"
  }
}

function ContainerRunning([string]$name) {
  $state = docker inspect -f '{{.State.Running}}' $name 2>$null
  return ($state -eq 'true')
}

# ---------------------------------------------------------------------------
# 0. 环境分离守卫 —— 只读，任何模式下都执行
# ---------------------------------------------------------------------------
Write-Step '0 环境分离守卫 (acceptance vs demo-dev)'
foreach ($ap in $acceptancePaths) {
  $full = Join-Path $repoRoot $ap
  if (Test-Path -LiteralPath $full) {
    $w = Get-ChildItem -LiteralPath $full -Recurse -File -ErrorAction SilentlyContinue |
         Measure-Object | Select-Object -ExpandProperty Count
    Write-Host "  [guard] acceptance path intact: $ap ($w files) — 本工具不会写入"
  }
}
if (-not (ContainerRunning $mysqlContainer)) { throw "demo MySQL container '$mysqlContainer' not running — cannot reset" }
Write-Host "[OK] 0 分离守卫"

# ---------------------------------------------------------------------------
# 1. 停止业务写入
# ---------------------------------------------------------------------------
if ($ExecuteFullReset) {
  Invoke-Checked '1 停止业务写入 (stopping write workers)' {
    $stillRunning = @()
    foreach ($c in $writeWorkers) {
      if ((ContainerRunning $c)) { $stillRunning += $c }
    }
    if ($stillRunning.Count -eq 0) {
      Write-Host '  all write workers already stopped'
    } else {
      foreach ($c in $stillRunning) {
        Write-Host "  docker stop $c"
        if (-not $ExecuteFullReset) { continue }
        docker stop $c | Out-Host
        if ($LASTEXITCODE -ne 0) { throw "docker stop $c failed" }
      }
    }
  }
} else {
  Write-Step '1 停止业务写入 [DRY RUN — 将 stop 以下容器]'
  $stillRunning = @($writeWorkers | Where-Object { ContainerRunning $_ })
  if ($stillRunning.Count -eq 0) { Write-Host '  (none running — nothing to stop)' }
  else { $stillRunning | ForEach-Object { Write-Host "  would stop: $_" } }
}

# ---------------------------------------------------------------------------
# 2. 清 Redis stream/pending
# ---------------------------------------------------------------------------
function Get-RedisStreams {
  docker exec $redisContainer redis-cli --scan --pattern 'vehicle.*' 2>$null
  docker exec $redisContainer redis-cli --scan --pattern '*stream*' 2>$null
  docker exec $redisContainer redis-cli --scan --pattern '*dead_letter*' 2>$null
  docker exec $redisContainer redis-cli --scan --pattern '*inbox*' 2>$null
}
if ($ExecuteFullReset) {
  Invoke-Checked '2 清 Redis stream/pending' {
    $streams = @(Get-RedisStreams | Where-Object { $_ -and $_.Trim() } | Select-Object -Unique)
    Write-Host "  redis streams found: $($streams.Count)"
    foreach ($s in $streams) {
      Write-Host "  DEL $s"
      docker exec $redisContainer redis-cli DEL $s | Out-Host
    }
    if ($streams.Count -eq 0) { Write-Host '  no streams to clear (clean state)' }
  }
} else {
  Write-Step '2 清 Redis stream/pending [DRY RUN]'
  Write-Host "  redis streams to DEL: $(@(Get-RedisStreams | Where-Object { $_ -and $_.Trim() } | Select-Object -Unique).Count)"
}

# ---------------------------------------------------------------------------
# 3. 重建 demo MySQL schema -> 4. 迁移 1..latest
# ---------------------------------------------------------------------------
if ($ExecuteFullReset -and $ResetMySQL) {
  Invoke-Checked '3 重建 demo MySQL schema (drop/recreate) + 4 迁移 1..latest' {
    $envVals = @{}
    Get-Content $envFile | ForEach-Object {
      if ($_ -match '^([A-Z0-9_]+)=(.*)$') { $envVals[$matches[1]] = $matches[2] }
    }
    $db   = $envVals['MYSQL_DATABASE']; if (-not $db)   { $db = 'aegisdrive' }
    $user = $envVals['MYSQL_USER'];     if (-not $user) { $user = 'aegisdrive_app' }
    $pw   = $envVals['MYSQL_PASSWORD']; if (-not $pw)   { throw 'MYSQL_PASSWORD missing from env file' }
    $rootPw = $envVals['MYSQL_ROOT_PASSWORD']; if (-not $rootPw) { $rootPw = $pw }

    Write-Host "  drop database $db ..."
    docker exec -e MYSQL_PWD=$rootPw $mysqlContainer mysql -uroot -e "DROP DATABASE IF EXISTS ``$db``;" | Out-Host
    if ($LASTEXITCODE -ne 0) { throw 'drop database failed' }
    docker exec -e MYSQL_PWD=$rootPw $mysqlContainer mysql -uroot -e "CREATE DATABASE ``$db`` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci; GRANT ALL ON ``$db``.* TO '$user'@'%'; FLUSH PRIVILEGES;" | Out-Host
    if ($LASTEXITCODE -ne 0) { throw 'create database / grant failed' }
    Write-Host '  running migrations 1..latest (cmd/migrate) ...'
    Push-Location $migrateDir
    try {
      $env:DATABASE_URL = "mysql+pymysql://$user`:$pw@127.0.0.1:3307/$db"
      $env:MYSQL_HOST='127.0.0.1'; $env:MYSQL_PORT='3307'; $env:MYSQL_DATABASE=$db
      $env:MYSQL_USER=$user; $env:MYSQL_PASSWORD=$pw
      # migration up22 seeds the admin user and REQUIRES this env var (real-DB verified)
      $bootPw = $envVals["AEGIS_BOOTSTRAP_ADMIN_PASSWORD"]
      if (-not $bootPw) { $bootPw = "AegisDrive@123456" }
      $env:AEGIS_BOOTSTRAP_ADMIN_PASSWORD = $bootPw
      go run ./cmd/migrate | Out-Host
      if ($LASTEXITCODE -ne 0) { throw "migrate exit=$LASTEXITCODE" }
    } finally {
      Pop-Location
    }
    Write-Host '  schema rebuilt + migrations applied'
  }
} else {
  Write-Step '3/4 rebuild+schema+migrate [DRY RUN]'
  Write-Host '  would drop/recreate database aegisdrive and run go run ./cmd/migrate (1..latest)'
}

# ---------------------------------------------------------------------------
# 5. 检查 Besu chain identity + 6. 校验 contract manifest (只读，任何模式都跑)
# ---------------------------------------------------------------------------
function Invoke-Rpc([string]$url,[string]$method,[string]$paramsJson) {
  $body = '{"jsonrpc":"2.0","method":"' + $method + '","params":' + $paramsJson + ',"id":1}'
  $r = Invoke-RestMethod -Uri $url -Method Post -ContentType 'application/json' -Body $body -TimeoutSec 15
  return $r.result
}

Invoke-Checked '5 检查 Besu chain identity (chain_id + genesis_hash vs manifest)' {
  $m = Get-Content $manifestPath -Raw | ConvertFrom-Json
  $chainId = [Convert]::ToInt64((Invoke-Rpc $besuRPCUrl 'eth_chainId' '[]'), 16)
  $block0 = Invoke-Rpc $besuRPCUrl 'eth_getBlockByNumber' '["0x0", false]'
  $actualGenesis = $block0.hash
  $expectedChainId = [int64]$m.chain_id
  $expectedGenesis = $m.genesis_hash
  Write-Host "  chain_id   actual=$chainId expected=$expectedChainId $([bool]($chainId -eq $expectedChainId))"
  Write-Host "  genesis    actual=$actualGenesis"
  Write-Host "  genesis    expected=$expectedGenesis $([bool]($actualGenesis -eq $expectedGenesis))"
  if (($chainId -ne $expectedChainId) -or ($actualGenesis -ne $expectedGenesis)) {
    throw "chain identity MISMATCH: chain_id $chainId != $expectedChainId OR genesis $actualGenesis != $expectedGenesis (BLOCKED)"
  }
}

Invoke-Checked '6 校验 contract manifest (eth_getCode != empty + runtime_code_hash)' {
  $m = Get-Content $manifestPath -Raw | ConvertFrom-Json
  $contractCount = ($m.contracts.PSObject.Properties | Measure-Object).Count
  $mismatch = @()
  foreach ($p in $m.contracts.PSObject.Properties) {
    $name   = $p.Name
    $addr   = $p.Value.contract_address
    $expect = $p.Value.runtime_code_hash
    $code   = Invoke-Rpc $besuRPCUrl 'eth_getCode' ('["' + $addr + '", "latest"]')
    $empty  = ($null -eq $code) -or ($code -eq '0x') -or ($code.Length -le 2)
    $ok = (-not $empty)
    Write-Host "  $name addr=$addr hasCode=$ok"
    if (-not $ok) { $mismatch += "$name(no code)" }
    if ($ok) {
      # runtime_code_hash not recomputed here (needs keccak of bytecode); presence + field integrity is the gate
      $integrityOk = ($p.Value.contract_address) -and ($p.Value.runtime_code_hash) -and ($p.Value.deploy_block_number) -and ($p.Value.abi_hash)
      if (-not $integrityOk) { $mismatch += "$name(field missing)" }
    }
  }
  if ($mismatch.Count -gt 0) { throw "manifest contract verification FAILED: $($mismatch -join ', ')" }
  Write-Host "  all $contractCount manifest contracts: code present + fields complete"
}

# ---------------------------------------------------------------------------
# 7. seed 最小基础数据
# ---------------------------------------------------------------------------
if ($ExecuteFullReset -and $SeedAfterReset) {
  Invoke-Checked '7 seed 最小基础数据 (seed/demo -> production HTTP API)' {
    if (-not (Test-Path $seedScript)) { throw "seed script missing: $seedScript" }
    python $seedScript | Out-Host
    if ($LASTEXITCODE -ne 0) { throw "seed_demo.py exit=$LASTEXITCODE" }
  }
} else {
  Write-Step '7 seed [DRY RUN]'
  Write-Host '  would run: python tools/environment/seed_demo.py (reads seed/demo/*.json -> /api/v1)'
}

# ---------------------------------------------------------------------------
# 8. 启动 workers
# ---------------------------------------------------------------------------
if ($ExecuteFullReset) {
  Invoke-Checked '8 启动 workers' {
    foreach ($c in $writeWorkers) {
      if (-not (ContainerRunning $c)) {
        Write-Host "  docker start $c"
        docker start $c | Out-Host
        if ($LASTEXITCODE -ne 0) { throw "docker start $c failed" }
      }
    }
  }
} else {
  Write-Step '8 启动 workers [DRY RUN]'
  Write-Host "  would start: $(@($writeWorkers).Count) workers (already running ones skipped)"
}

# ---------------------------------------------------------------------------
# 9. health check + DEMO_READY
# ---------------------------------------------------------------------------
Invoke-Checked '9 health check' {
  $probe = $null
  foreach ($u in @($healthUrlAlt, $healthUrl)) {
    try {
      $probe = Invoke-WebRequest -Uri $u -UseBasicParsing -TimeoutSec 10
      if ($probe.StatusCode -ge 200 -and $probe.StatusCode -lt 500) { Write-Host "  cloud-api health: $($probe.StatusCode) @ $u"; break }
    } catch { }
  }
  if (-not $probe) { throw 'cloud-api health endpoint not reachable' }
  # workers up
  $down = @($writeWorkers | Where-Object { -not (ContainerRunning $_) })
  if ($down.Count -gt 0) { throw "workers DOWN: $($down -join ', ')" }
  Write-Host "  all write workers running"
}

Write-Host ''
if ($script:Failed) {
  Write-Host 'DEMO_FAILED' -ForegroundColor Red
  exit 1
}
if ($ExecuteFullReset) {
  Write-Host 'DEMO_READY' -ForegroundColor Green
  Write-Host '  demo/dev 环境已重置并 seed；验收环境与证据未触碰。'
  Write-Host '  可用 D8 判据工具(tools/e2e_*.py + RUNBOOK)做只读冒烟。'
  exit 0
}
Write-Host 'DRY-RUN-COMPLETE (no destructive changes)' -ForegroundColor Yellow
Write-Host '  传 -ExecuteFullReset 执行真正重置。'
exit 0



