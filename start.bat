@echo off
title Warehouse Express 3D
cd /d "%~dp0"

echo ===================================================
echo     Menjalankan Warehouse Express 3D Game Server
echo ===================================================
echo.

where node >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Node.js tidak ditemukan di sistem Anda!
    echo Silakan install Node.js terlebih dahulu dari https://nodejs.org
    echo.
    pause
    exit /b 1
)

node run.js
pause

