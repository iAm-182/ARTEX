@echo off
rem Stops the ARTEX server (and the database container) without touching other apps on port 8787.
chcp 65001 >nul 2>&1
echo [.] stopping ARTEX server...
taskkill /IM artex.exe /F >nul 2>&1
echo [.] stopping database container...
docker stop artex-pg >nul 2>&1
echo [+] stopped.
timeout /t 2 >nul
