# Script untuk menghapus file TypeScript yang sudah dikonversi ke JavaScript

Write-Host "Menghapus file-file TypeScript..." -ForegroundColor Yellow

# Hapus file lib TypeScript
Remove-Item -Path "src\lib\api.ts" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "src\lib\auth.ts" -Force -ErrorAction SilentlyContinue

# Hapus file page TypeScript
Remove-Item -Path "src\app\page.tsx" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "src\app\layout.tsx" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "src\app\login\page.tsx" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "src\app\register\page.tsx" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "src\app\notes\new\page.tsx" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "src\app\notes\[id]\page.tsx" -Force -ErrorAction SilentlyContinue

# Hapus config TypeScript
Remove-Item -Path "tailwind.config.ts" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "next-env.d.ts" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "tsconfig.json" -Force -ErrorAction SilentlyContinue

Write-Host "Selesai! File TypeScript telah dihapus." -ForegroundColor Green
Write-Host ""
Write-Host "Langkah selanjutnya:" -ForegroundColor Cyan
Write-Host "1. Jalankan: npm install" -ForegroundColor White
Write-Host "2. Jalankan: npm run dev" -ForegroundColor White
Write-Host ""
