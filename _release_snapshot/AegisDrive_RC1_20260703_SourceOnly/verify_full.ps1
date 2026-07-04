Write-Output "=== Test: Browser login flow ==="
$body = '{"username":"admin","password":"aegisdrive_admin_2025"}'
$r = Invoke-WebRequest -Uri http://127.0.0.1:5173/api/v1/auth/login -Method POST -ContentType "application/json" -Body $body -UseBasicParsing -TimeoutSec 10
$json = ConvertFrom-Json $r.Content
Write-Output "Status: $($r.StatusCode)"
Write-Output "success: $($json.success)"
Write-Output "username: $($json.data.user.username)"
Write-Output "token_len: $($json.data.access_token.Length)"
Write-Output ""
Write-Output "=== Cloud API health ==="
$h = Invoke-WebRequest -Uri http://127.0.0.1:8000/health -UseBasicParsing -TimeoutSec 5
Write-Output "Status: $($h.StatusCode)"
