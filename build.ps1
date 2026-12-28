
$ErrorActionPreference = "Stop"

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "       FLUX CONTAINER BUILD       " -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan

# Detect empty Go files
Write-Host "`nScanning for empty Go files..." -ForegroundColor Cyan

$emptyFiles = Get-ChildItem -Path . -Recurse -Filter "*.go" |
    Where-Object { $_.Length -eq 0 }

$backupDir = Join-Path $env:TEMP "flux-container-empty-go"

New-Item -ItemType Directory -Force -Path $backupDir | Out-Null

$movedFiles = @()

try {
    # Temporarily exclude empty files
    foreach ($file in $emptyFiles) {
        $relativePath = $file.FullName.Substring(
            (Get-Location).Path.Length + 1
        )

        $backupPath = Join-Path $backupDir $relativePath

        New-Item -ItemType Directory -Force `
            -Path (Split-Path $backupPath -Parent) | Out-Null

        Move-Item $file.FullName $backupPath

        $movedFiles += [PSCustomObject]@{
            Original = $file.FullName
            Backup   = $backupPath
        }

        Write-Host "Excluded: $relativePath" -ForegroundColor Yellow
    }

    # Format Go files
    Write-Host "`nFormatting Go source..." -ForegroundColor Cyan

    gofmt -w cmd internal pkg adapters

    if ($LASTEXITCODE -ne 0) {
        throw "Gofmt failed"
    }

    # Create build directory
    $buildDir = Join-Path (Get-Location).Path "build"

    New-Item -ItemType Directory -Force -Path $buildDir | Out-Null

    # Build CLI
    Write-Host "`nBuilding FLUX CLI..." -ForegroundColor Cyan

    go build -o "$buildDir\flux.exe" ./cmd/flux

    if ($LASTEXITCODE -ne 0) {
        throw "FLUX CLI build failed"
    }

    Write-Host "flux.exe built successfully!" -ForegroundColor Green

    # Build daemon
    Write-Host "`nBuilding FLUX DAEMON..." -ForegroundColor Cyan

    go build -o "$buildDir\fluxd.exe" ./cmd/fluxd

    if ($LASTEXITCODE -ne 0) {
        throw "FLUX daemon build failed"
    }

    Write-Host "fluxd.exe built successfully!" -ForegroundColor Green

    Write-Host "`n==================================" -ForegroundColor Green
    Write-Host "       BUILD SUCCESSFUL          " -ForegroundColor Green
    Write-Host "==================================" -ForegroundColor Green

}
finally {
    # Restore empty files
    Write-Host "`nRestoring empty Go files..." -ForegroundColor Cyan

    foreach ($file in $movedFiles) {
        $parent = Split-Path $file.Original -Parent

        New-Item -ItemType Directory -Force -Path $parent | Out-Null

        Move-Item $file.Backup $file.Original
    }

    Write-Host "Restoration complete." -ForegroundColor Green
}
