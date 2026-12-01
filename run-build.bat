@echo off
rem Internal build step used by start-artex.bat. Builds the embedded single binary.
rem Keeps Go/npm temporary build files on the project drive (avoids filling C:\Temp).
chcp 65001 >nul 2>&1
setlocal enabledelayedexpansion
cd /d "%~dp0"

set "VER=%ARTEX_BUILD_VERSION%"
if "%VER%"=="" set "VER=0.7.0"
if /i "!VER:~0,1!"=="v" set "VER=!VER:~1!"

set "BUILDTMP=%CD%\_buildtmp"
if "%GOCACHE%"=="" set "GOCACHE=%CD%\_gocache"
if not exist "%BUILDTMP%" mkdir "%BUILDTMP%"
if not exist "%GOCACHE%" mkdir "%GOCACHE%"
set "TEMP=%BUILDTMP%"
set "TMP=%BUILDTMP%"
set "GOTMPDIR=%BUILDTMP%"
if exist "%CD%\_npmcache" set "npm_config_cache=%CD%\_npmcache"

if /i "%~1"=="--skip-web" goto :sync_go

pushd web
if not exist node_modules (
	echo [.] installing frontend deps...
	call npm ci --ignore-scripts || goto :failpop
)
set NEXT_EXPORT=1
set NEXT_TELEMETRY_DISABLED=1
call npx next build || goto :failpop
popd

:sync_go
robocopy web\out server\webui\dist /MIR /NFL /NDL /NJH /NJS /NP >nul
if errorlevel 8 goto :fail

echo [.] compiling artex.exe (version !VER!, embedded UI)...
go build -tags embedui -trimpath -ldflags "-s -w -buildid= -X main.version=!VER!" -o artex.exe ./cmd/artex || goto :fail
echo [+] built artex.exe (version !VER!).
rmdir /s /q "%BUILDTMP%" >nul 2>&1
exit /b 0

:failpop
popd
:fail
rmdir /s /q "%BUILDTMP%" >nul 2>&1
echo [x] build failed.
exit /b 1
