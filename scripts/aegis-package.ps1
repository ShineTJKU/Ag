Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem
$root = Get-Location
$output = Join-Path $root "AegisDrive_SourceOnly.zip"
$excludePatterns = @(
  "^\\.env$",
  "\\.key$",
  "\\.pem$",
  "\\.p12$",
  "\\.venv\\",
  "node_modules\\",
  "__pycache__\\",
  "\\.pyc$",
  "\\.pyo$",
  "^runtime\\",
  "^reports\\test-runs\\",
  "^reports\\acceptance\\.+",
  "^infra\\besu\\data\\",
  "^AegisDrive_SourceOnly\\.zip$",
  "\\.log$",
  "\\dist\\",
  "\\build\\"
)
if (Test-Path $output) { Remove-Item $output -Force }
$zip = [System.IO.Compression.ZipFile]::Open($output, [System.IO.Compression.ZipArchiveMode]::Create)
try {
  Get-ChildItem -Recurse -File | Where-Object { $_.FullName -ne $output } | ForEach-Object {
    if (-not (Test-Path $_.FullName)) { return }
    $rootUri = New-Object System.Uri(($root.Path.TrimEnd('\') + '\'))
    $fileUri = New-Object System.Uri($_.FullName)
    $relative = [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($fileUri).ToString()) -replace '/', '\'
    $normalized = $relative -replace '/', '\'
    $skip = $false
    foreach ($pattern in $excludePatterns) {
      if ($normalized -match $pattern) {
        $skip = $true
        break
      }
    }
    if (-not $skip) {
      [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $_.FullName, $relative) | Out-Null
    }
  }
}
finally {
  $zip.Dispose()
}
Get-Item $output | Select-Object FullName, Length
