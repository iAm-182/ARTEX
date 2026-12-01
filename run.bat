@echo off
rem Build + run ARTEX on Windows (embedded UI, single binary).
rem Requires: Go, Node/npm, and PostgreSQL reachable via ARTEX_PG_DSN.
rem Usage:
rem   set ARTEX_PG_DSN=postgres://artex:PASS@127.0.0.1:5432/artex?sslmode=disable
rem   run.bat
chcp 65001 >nul 2>&1
setlocal
cd /d "%~dp0"

if "%ARTEX_PG_DSN%"=="" (
	echo [run] ARTEX_PG_DSN is not set. Example:
	echo       set ARTEX_PG_DSN=postgres://artex:PASS@127.0.0.1:5432/artex?sslmode=disable
	exit /b 1
)

call run-build.bat || exit /b 1

echo [run] starting on 127.0.0.1:8787 ...
call start.bat
exit /b %ERRORLEVEL%
