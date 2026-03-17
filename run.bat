@echo off
REM UMKM-ERP Runner Script for Windows
REM Usage: run.bat          -> Run both backend and frontend
REM        run.bat backend  -> Run backend only
REM        run.bat frontend -> Run frontend only
REM        run.bat stop     -> Stop all services

setlocal enabledelayedexpansion

set BACKEND_DIR=backend
set FRONTEND_DIR=frontend
set BACKEND_PORT=8080
set FRONTEND_PORT=3000

:: Colors (Windows 10+)
set GREEN=[92m
set YELLOW=[93m
set RED=[91m
set NC=[0m

if "%~1"=="" goto :run_all
if /I "%~1"=="backend" goto :run_backend_only
if /I "%~1"=="frontend" goto :run_frontend_only
if /I "%~1"=="stop" goto :stop_all
if /I "%~1"=="all" goto :run_all
goto :usage

:usage
echo Usage: run.bat [command]
echo   all       - Run both backend and frontend (default)
echo   backend   - Run backend only
echo   frontend  - Run frontend only
echo   stop      - Stop all services
exit /b 1

:print_status
echo %GREEN%[INFO]%NC% %~1
exit /b

:print_warning
echo %YELLOW%[WARN]%NC% %~1
exit /b

:print_error
echo %RED%[ERROR]%NC% %~1
exit /b

:kill_port
for /f "tokens=5" %%a in ('netstat -ano ^| findstr :%~1') do (
    taskkill /F /PID %%a >nul 2>&1
    call :print_status "Killed process on port %~1 (PID: %%a)"
)
exit /b

:run_backend
call :print_status "Starting Backend (Go) on port %BACKEND_PORT%..."
cd %BACKEND_DIR%
start "UMKM-ERP Backend" cmd /c "go run main.go seed.go"
cd ..
call :print_status "Backend started"
exit /b

:run_frontend
call :print_status "Starting Frontend (Next.js) on port %FRONTEND_PORT%..."
cd %FRONTEND_DIR%
start "UMKM-ERP Frontend" cmd /c "npm run dev"
cd ..
call :print_status "Frontend started"
exit /b

:stop_all
call :print_status "Stopping all services..."
call :kill_port %BACKEND_PORT%
call :kill_port %FRONTEND_PORT%
taskkill /FI "WINDOWTITLE eq UMKM-ERP Backend*" /F >nul 2>&1
taskkill /FI "WINDOWTITLE eq UMKM-ERP Frontend*" /F >nul 2>&1
call :print_status "All services stopped"
exit /b

:run_backend_only
call :stop_all
timeout /t 1 /nobreak >nul
call :run_backend
call :print_status "Backend running at http://localhost:%BACKEND_PORT%"
echo.
echo Press any key to stop...
pause >nul
call :stop_all
exit /b

:run_frontend_only
call :stop_all
timeout /t 1 /nobreak >nul
call :run_frontend
call :print_status "Frontend running at http://localhost:%FRONTEND_PORT%"
echo.
echo Press any key to stop...
pause >nul
call :stop_all
exit /b

:run_all
call :stop_all
timeout /t 1 /nobreak >nul
call :run_backend
timeout /t 2 /nobreak >nul
call :run_frontend
echo.
call :print_status "===================================="
call :print_status "UMKM-ERP is running!"
call :print_status "Backend:  http://localhost:%BACKEND_PORT%"
call :print_status "Frontend: http://localhost:%FRONTEND_PORT%"
call :print_status "===================================="
call :print_warning "Close this window to stop both services"
echo.
echo Press any key to stop all services...
pause >nul
call :stop_all
exit /b
