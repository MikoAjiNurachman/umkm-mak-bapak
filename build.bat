@echo off
REM Build script for UMKM ERP (Windows)

echo 🚀 Building UMKM ERP for Windows...

REM Step 1: Build frontend
echo 📦 Building frontend...
cd frontend
call npm install
call npm run build
cd ..

REM Step 2: Copy static files to backend
echo 📁 Copying static files...
if not exist backend\embed\static mkdir backend\embed\static
xcopy /E /I /Y frontend\dist\* backend\embed\static\

REM Step 3: Build Go binary
echo 🔨 Building Go binary...
cd backend
go build -o umkm-erp.exe -ldflags="-s -w" main_embed.go seed.go

cd ..

echo.
echo ✅ Build complete: umkm-erp.exe
echo.
echo Files to distribute:
echo   - backend\umkm-erp.exe (executable)
echo   - .env (optional config)
echo.
echo Note: Database file (umkm-erp.db) will be created automatically on first run.
pause
