$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$previousLocalTest = $env:HPA_LOCAL_TEST
Push-Location (Join-Path $root 'backend')
try {
    $env:HPA_LOCAL_TEST = '1'
    & go run . serve --http=127.0.0.1:8090 --dir (Join-Path $root 'backend/pb_data')
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    $env:HPA_LOCAL_TEST = $previousLocalTest
    Pop-Location
}
