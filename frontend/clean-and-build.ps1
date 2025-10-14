# Script untuk membersihkan semua cache dan rebuild Docker

Write-Host "Membersihkan cache frontend..." -ForegroundColor Yellow

# Hapus semua build artifacts
Remove-Item -Path ".next" -Recurse -Force -ErrorAction SilentlyContinue
Remove-Item -Path "node_modules\.cache" -Recurse -Force -ErrorAction SilentlyContinue

# Hapus semua file TypeScript yang tersisa
Write-Host "Menghapus file TypeScript..." -ForegroundColor Yellow
Get-ChildItem -Path src -Recurse -Include *.tsx,*.ts -ErrorAction SilentlyContinue | Remove-Item -Force

# Verifikasi tidak ada file TypeScript
$tsFiles = Get-ChildItem -Path src -Recurse -Include *.tsx,*.ts -ErrorAction SilentlyContinue
if ($tsFiles.Count -eq 0) {
    Write-Host "✓ Tidak ada file TypeScript tersisa" -ForegroundColor Green
} else {
    Write-Host "✗ Masih ada file TypeScript:" -ForegroundColor Red
    $tsFiles | ForEach-Object { Write-Host "  - $($_.FullName)" -ForegroundColor Red }
}

Write-Host ""
Write-Host "Cache dibersihkan! Sekarang jalankan:" -ForegroundColor Cyan
Write-Host "cd .." -ForegroundColor White
Write-Host "docker-compose build --no-cache" -ForegroundColor White
Write-Host "docker-compose up" -ForegroundColor White
