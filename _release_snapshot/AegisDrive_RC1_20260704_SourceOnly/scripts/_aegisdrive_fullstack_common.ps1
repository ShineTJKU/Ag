$ErrorActionPreference = "Stop"

function Get-AegisRoot {
    return (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
}

function Get-AegisTimestamp {
    return (Get-Date -Format "yyyyMMdd_HHmmss")
}

function Ensure-AegisDir {
    param([string]$Path)
    if (-not (Test-Path $Path)) {
        New-Item -ItemType Directory -Path $Path -Force | Out-Null
    }
}

function Write-AegisLog {
    param(
        [string]$Path,
        [string]$Message
    )
    $line = "[{0}] {1}" -f (Get-Date -Format "yyyy-MM-dd HH:mm:ss"), $Message
    Write-Host $line
    Add-Content -Path $Path -Value $line
}

function Invoke-AegisJson {
    param(
        [ValidateSet("GET", "POST")]
        [string]$Method,
        [string]$Url,
        [object]$Body = $null,
        [hashtable]$Headers = @{},
        [int]$TimeoutSec = 15
    )

    try {
        $params = @{
            Uri         = $Url
            Method      = $Method
            TimeoutSec  = $TimeoutSec
            ErrorAction = "Stop"
        }
        if ($PSVersionTable.PSVersion.Major -lt 6) {
            $params.UseBasicParsing = $true
        }
        if ($Headers -and $Headers.Count -gt 0) {
            $params.Headers = $Headers
        }
        if ($Body -ne $null) {
            $params.ContentType = "application/json"
            $params.Body = if ($Body -is [string]) { $Body } else { $Body | ConvertTo-Json -Depth 20 }
        }
        $response = Invoke-WebRequest @params
        $text = $response.Content
        $json = $null
        if (-not [string]::IsNullOrWhiteSpace($text)) {
            try {
                if ($PSVersionTable.PSVersion.Major -lt 6) {
                    $json = $text | ConvertFrom-Json
                } else {
                    $json = $text | ConvertFrom-Json -Depth 20
                }
            } catch { }
        }
        return @{
            ok          = $true
            status_code = [int]$response.StatusCode
            body_text   = $text
            json        = $json
        }
    } catch {
        $statusCode = 0
        $bodyText = ""
        if ($_.Exception.Response) {
            $statusCode = [int]$_.Exception.Response.StatusCode
            try {
                $bodyText = $_.ErrorDetails.Message
            } catch { }
        }
        $json = $null
        if ($bodyText) {
            try {
                if ($PSVersionTable.PSVersion.Major -lt 6) {
                    $json = $bodyText | ConvertFrom-Json
                } else {
                    $json = $bodyText | ConvertFrom-Json -Depth 20
                }
            } catch { }
        }
        return @{
            ok          = $false
            status_code = $statusCode
            body_text   = $bodyText
            json        = $json
            error       = $_.Exception.Message
        }
    }
}

function Get-AegisAdminToken {
    param(
        [string]$BaseUrl = "http://127.0.0.1:8000",
        [string]$Username = "admin",
        [string]$Password = "",
        [int]$MaxAttempts = 10
    )
    $candidates = @()
    if (-not [string]::IsNullOrWhiteSpace($Password)) {
        $candidates += $Password
    }
    $candidates += @(
        $env:AEGIS_BOOTSTRAP_ADMIN_PASSWORD,
        $env:ADMIN_BOOTSTRAP_PASSWORD,
        "password",
        "admin123",
        "AegisDrive@123456",
        "aegisdrive_admin_2025"
    ) | Where-Object { -not [string]::IsNullOrWhiteSpace($_) } | Select-Object -Unique

    for ($attempt = 1; $attempt -le $MaxAttempts; $attempt++) {
        foreach ($candidate in $candidates) {
            $resp = Invoke-AegisJson -Method POST -Url "$BaseUrl/api/v1/auth/login" -Body @{
                username = $Username
                password = $candidate
            }
            if ($resp.ok -and $resp.json -and $resp.json.data.access_token) {
                return [string]$resp.json.data.access_token
            }
        }
        Start-Sleep -Seconds 2
    }
    throw "AUTH_FAILED"
}

function Get-AegisAuthHeaders {
    param([string]$Token)
    return @{
        Authorization = "Bearer $Token"
    }
}

function Get-ConsoleWebMode {
    $dockerUp = $false
    try {
        $dockerUp = [bool](docker ps --format "{{.Names}}" | Select-String "^docker-console-web-1$" -Quiet)
    } catch { }
    if ($dockerUp) { return "DOCKER" }

    try {
        $listen = Get-NetTCPConnection -LocalPort 5173 -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" } | Select-Object -First 1
        if ($listen) {
            $proc = Get-Process -Id $listen.OwningProcess -ErrorAction SilentlyContinue
            if ($proc -and $proc.ProcessName -match "node|vite") {
                return "VITE"
            }
            return "PORT_5173"
        }
    } catch { }
    return "OFFLINE"
}

function Test-QtSdkPresent {
    $scriptPath = Join-Path $PSScriptRoot "check_qt_environment.ps1"
    & powershell -ExecutionPolicy Bypass -File $scriptPath *> $null
    return $LASTEXITCODE -eq 0
}

function Get-LatestFile {
    param(
        [string]$Directory,
        [string]$Filter = "*"
    )
    if (-not (Test-Path $Directory)) { return $null }
    return Get-ChildItem -Path $Directory -Filter $Filter -File | Sort-Object LastWriteTime -Descending | Select-Object -First 1
}

function Assert-Aegis {
    param(
        [bool]$Condition,
        [string]$Message
    )
    if (-not $Condition) {
        throw "ASSERT_FAILED: $Message"
    }
}

function Wait-AegisEndpoint {
    param(
        [string]$Url,
        [int]$MaxAttempts = 15,
        [int]$SleepSeconds = 2
    )
    for ($attempt = 1; $attempt -le $MaxAttempts; $attempt++) {
        $resp = Invoke-AegisJson -Method GET -Url $Url -TimeoutSec 5
        if ($resp.ok) {
            return $resp
        }
        Start-Sleep -Seconds $SleepSeconds
    }
    throw "ENDPOINT_NOT_READY: $Url"
}
