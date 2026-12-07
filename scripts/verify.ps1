$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
  Write-Host '=== 1/4 Web Verify (guard + typecheck + test + build) ===' -ForegroundColor Cyan
  Push-Location (Join-Path $root 'web')
  try {
    npm run verify
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  } finally {
    Pop-Location
  }

  Write-Host '=== 2/4 Go Guardrails ===' -ForegroundColor Cyan
  node scripts/check-go-guardrails.mjs
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

  Write-Host '=== 3/4 Go Vet & Test ===' -ForegroundColor Cyan
  go vet ./...
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  go test ./...
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

  Write-Host '=== 4/4 Linux AMD64 Cross-Build Check ===' -ForegroundColor Cyan
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'linux'
  $env:GOARCH = 'amd64'
  New-Item -ItemType Directory -Force -Path (Join-Path $root 'dist') | Out-Null
  go build -o (Join-Path $root 'dist\netgate-linux-amd64') ./cmd/netgate
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

  Write-Host 'ALL NETGATE VERIFICATION GATES PASSED.' -ForegroundColor Green
} finally {
  Pop-Location
}
