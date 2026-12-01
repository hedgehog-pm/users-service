$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$testUrl = $env:TEST_DATABASE_URL
if ([string]::IsNullOrWhiteSpace($testUrl)) { throw 'Set TEST_DATABASE_URL to a separate, existing test database.' }
if ($testUrl -notmatch '^postgres(ql)?://') { throw 'TEST_DATABASE_URL must start with postgres:// (no backslash).' }
$savedDatabaseUrl = $env:DATABASE_URL
$savedTestUrl = $env:TEST_DATABASE_URL
Push-Location $projectRoot
try {
    $env:TEST_DATABASE_URL = $testUrl
    $env:DATABASE_URL = $testUrl
    Write-Host 'Applying migrations to the test database...'
    go run ./cmd/migrate
    if ($LASTEXITCODE -ne 0) { throw 'Test database migration failed; tests were not started.' }
    Write-Host 'Running all tests...'
    go test -count=1 -v ./...
    if ($LASTEXITCODE -ne 0) { throw 'Tests failed.' }
} finally {
    $env:DATABASE_URL = $savedDatabaseUrl
    $env:TEST_DATABASE_URL = $savedTestUrl
    Pop-Location
}
