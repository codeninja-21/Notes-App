Write-Host "Membersihkan cache..." -ForegroundColor Yellow

Remove-Item -Path ".next" -Recurse -Force -ErrorAction SilentlyContinue
Remove-Item -Path "node_modules\.cache" -Recurse -Force -ErrorAction SilentlyContinue

Write-Host "Menghapus file TypeScript..." -ForegroundColor Yellow
Get-ChildItem -Path src -Recurse -Include *.tsx,*.ts -ErrorAction SilentlyContinue | Remove-Item -Force

$tsCount = (Get-ChildItem -Path src -Recurse -Include *.tsx,*.ts -ErrorAction SilentlyContinue | Measure-Object).Count

if ($tsCount -eq 0) {
    Write-Host "OK - Tidak ada file TypeScript tersisa" -ForegroundColor Green
} else {
    Write-Host "ERROR - Masih ada $tsCount file TypeScript" -ForegroundColor Red
}

Write-Host "Selesai!" -ForegroundColor Green
