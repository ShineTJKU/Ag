$r = Invoke-WebRequest -Uri http://127.0.0.1:5173/login -UseBasicParsing -TimeoutSec 5
Write-Output "Status: $($r.StatusCode)"
Write-Output "Length: $($r.Content.Length)"
Write-Output "Contains app: $($r.Content.Contains('app'))"
