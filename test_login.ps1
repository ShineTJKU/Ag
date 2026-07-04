$body = Get-Content -Path login.json -Raw
try {
  $r = Invoke-RestMethod -Uri http://127.0.0.1:5173/api/v1/auth/login -Method POST -ContentType "application/json" -Body $body -TimeoutSec 10
  Write-Host "5173 Login: success=$($r.success), user=$($r.data.user.username)"
} catch {
  Write-Host "5173 Login FAILED: $_"
}

try {
  $r2 = Invoke-RestMethod -Uri http://127.0.0.1:8000/api/v1/auth/login -Method POST -ContentType "application/json" -Body $body -TimeoutSec 10
  Write-Host "8000 Login: success=$($r2.success)"
} catch {
  Write-Host "8000 Login FAILED: $_"
}
