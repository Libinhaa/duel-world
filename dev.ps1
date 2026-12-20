param(
    [ValidateSet("run", "test", "status", "check-js")]
    [string]$Action = "run"
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path

# Add installed portable toolchains to PATH for this session
$Tools = @(
    "C:\Users\galax\AppData\Local\Programs\go\bin",
    "C:\Users\galax\AppData\Local\Programs\nodejs",
    "C:\Users\galax\AppData\Local\Programs\Git\cmd"
)
foreach ($t in $Tools) {
    if ((Test-Path $t) -and ($env:PATH -notlike "*$t*")) {
        $env:PATH = "$t;$env:PATH"
    }
}

switch ($Action) {
    "run" {
        Write-Host "==> Starting Duel World server locally..." -ForegroundColor Cyan
        Set-Location (Join-Path $RepoRoot "backend")
        go run ./cmd/server
    }
    "check-js" {
        Write-Host "==> Checking JavaScript syntax in web/..." -ForegroundColor Cyan
        Set-Location $RepoRoot
        Get-ChildItem -Path "web" -Filter "*.js" | ForEach-Object {
            node --check $_.FullName
            if ($LASTEXITCODE -ne 0) { throw "Syntax error in $($_.Name)" }
            Write-Host "  OK: $($_.Name)" -ForegroundColor Green
        }
    }
    "test" {
        Write-Host "==> Checking JavaScript syntax..." -ForegroundColor Cyan
        Set-Location $RepoRoot
        Get-ChildItem -Path "web" -Filter "*.js" | ForEach-Object {
            node --check $_.FullName
            if ($LASTEXITCODE -ne 0) { throw "Syntax error in $($_.Name)" }
        }
        Write-Host "  ALL JS OK" -ForegroundColor Green

        Write-Host "==> Running Go vet and tests..." -ForegroundColor Cyan
        Set-Location (Join-Path $RepoRoot "backend")
        go vet ./...
        if ($LASTEXITCODE -ne 0) { throw "go vet failed" }
        go test ./...
        if ($LASTEXITCODE -ne 0) { throw "go test failed" }
        Write-Host "==> All checks passed!" -ForegroundColor Green
    }
    "status" {
        Set-Location $RepoRoot
        git status
        Write-Host "`nRecent commits:" -ForegroundColor Cyan
        git log -n 5 --oneline
    }
}
