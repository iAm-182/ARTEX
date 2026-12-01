@echo off
rem ===== ARTEX — one-click launcher (Windows) =====
rem Double-click this file. It starts Docker/PostgreSQL (with persistent volume),
rem loads .env if present, supervises artex.exe (auto-relaunch on self-update exit 75),
rem and opens the browser once /api/health is ready.
chcp 65001 >nul 2>&1
setlocal enabledelayedexpansion
cd /d "%~dp0"

set "PORT=8787"
set "PROXY=8788"
set "PGNAME=artex-pg"
set "PGVOL=artex-pg-data"
set "PGPORT=5433"
set "POSTGRES_USER=artex"
set "POSTGRES_PASSWORD=artexpw"
set "POSTGRES_DB=artex"

rem ---- 0) load .env overrides if present (comments and blanks ignored) ----
if exist ".env" (
	for /f "usebackq eol=# tokens=1,* delims==" %%A in (".env") do (
		set "k=%%~A"
		set "v=%%~B"
		if not "!k!"=="" if not "!v!"=="" set "!k!=!v!"
	)
)

echo.
echo   ARTEX launcher
echo   --------------
echo.

rem ---- 1) make sure Docker is running ----
where docker >nul 2>&1 || ( echo [x] Docker not found. Install Docker Desktop first. & pause & exit /b 1 )
docker info >nul 2>&1
if errorlevel 1 (
	echo [.] Docker is not running, starting Docker Desktop...
	if exist "%ProgramFiles%\Docker\Docker\Docker Desktop.exe" (
		start "" "%ProgramFiles%\Docker\Docker\Docker Desktop.exe"
	) else (
		start "" "%LOCALAPPDATA%\Programs\DockerDesktop\Docker Desktop.exe"
	)
	set /a w=0
	:waitdocker
	ping -n 3 127.0.0.1 >nul 2>&1
	docker info >nul 2>&1
	if errorlevel 1 (
		set /a w+=1
		if !w! lss 60 ( echo [.] waiting for Docker... !w!/60 & goto waitdocker )
		echo [x] Docker did not come up. Start Docker Desktop manually and retry.
		pause & exit /b 1
	)
)
echo [+] Docker is running.

rem ---- 2) make sure the database container is running (persistent volume) ----
docker inspect -f "{{.State.Running}}" "%PGNAME%" >nul 2>&1
if errorlevel 1 (
	echo [.] creating database container with persistent volume %PGVOL%...
	docker run -d --name %PGNAME% -v %PGVOL%:/var/lib/postgresql/data -e POSTGRES_USER=%POSTGRES_USER% -e POSTGRES_PASSWORD=%POSTGRES_PASSWORD% -e POSTGRES_DB=%POSTGRES_DB% -p %PGPORT%:5432 postgres:16-alpine >nul
) else (
	docker start %PGNAME% >nul 2>&1
)
echo [.] waiting for database...
set /a p=0
:waitpg
docker exec %PGNAME% pg_isready -U %POSTGRES_USER% -d %POSTGRES_DB% >nul 2>&1
if errorlevel 1 (
	set /a p+=1
	if !p! lss 30 ( ping -n 2 127.0.0.1 >nul 2>&1 & goto waitpg )
	echo [x] database did not become ready.
	pause & exit /b 1
)
echo [+] database ready.

rem ---- 3) build the binary if missing ----
if not exist "artex.exe" (
	echo [.] building ARTEX (first run, a few minutes)...
	call run-build.bat || ( pause & exit /b 1 )
)

rem ---- 4) env ----
if not "%ARTEX_PORT%"=="" set "PORT=%ARTEX_PORT%"
if not "%ARTEX_PROXY_PORT%"=="" set "PROXY=%ARTEX_PROXY_PORT%"
if "%ARTEX_PG_DSN%"=="" set "ARTEX_PG_DSN=postgres://%POSTGRES_USER%:%POSTGRES_PASSWORD%@127.0.0.1:%PGPORT%/%POSTGRES_DB%?sslmode=disable"
if "%ARTEX_JWT_KEY_DIR%"=="" set "ARTEX_JWT_KEY_DIR=%CD%\keys"
if "%ARTEX_UPDATE_CHECK%"=="" set "ARTEX_UPDATE_CHECK=1"
if not exist keys mkdir keys
if not exist data mkdir data

rem ---- 5) free %PORT% ONLY if a stale artex.exe holds it; otherwise switch to a free port ----
for /f "usebackq tokens=1,2,3 delims=;" %%A in (`powershell -NoProfile -Command "$port=[int]$env:PORT; $proxy=[int]$env:PROXY; $note=''; function Get-Owner([int]$p){ $c=@(Get-NetTCPConnection -LocalPort $p -State Listen -ErrorAction SilentlyContinue); if($c.Count -gt 0){ try{ Get-Process -Id $c[0].OwningProcess -ErrorAction Stop } catch { $null } } }; $own=Get-Owner $port; if($own -and $own.ProcessName -ieq 'artex'){ Stop-Process -Id $own.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Milliseconds 300; $own=$null }; if($own){ $orig=$port; $cand=8790; while($cand -le 8850){ if(-not (Get-Owner $cand)){ $port=$cand; break }; $cand++ }; $note=('port {0} is in use by {1} (PID {2}), switched ARTEX to port {3}' -f $orig,$own.ProcessName,$own.Id,$port) }; $pown=Get-Owner $proxy; if($pown -and $pown.ProcessName -ieq 'artex'){ Stop-Process -Id $pown.Id -Force -ErrorAction SilentlyContinue; Start-Sleep -Milliseconds 200; $pown=$null }; if($pown -or $proxy -eq $port){ $cand=$port+1; while($cand -le 8860){ if($cand -ne $port -and -not (Get-Owner $cand)){ $proxy=$cand; break }; $cand++ } }; Write-Output ('{0};{1};{2}' -f $port,$proxy,$note)"`) do (
	set "PORT=%%A"
	set "PROXY=%%B"
	if not "%%C"=="" echo [WARN] %%C
)

rem ---- 6) open browser once /api/health responds (avoid ERR_CONNECTION_REFUSED) ----
set "ARTEX_SUPERVISED=1"
set "ARTEX_NO_BROWSER=1"
start "" /B powershell -NoProfile -WindowStyle Hidden -Command "$u='http://127.0.0.1:%PORT%/api/health'; for($i=0;$i -lt 60;$i++){ try { $r=Invoke-WebRequest -UseBasicParsing -Uri $u -TimeoutSec 2; if($r.StatusCode -eq 200){ Start-Process 'http://127.0.0.1:%PORT%/dashboard'; break } } catch {}; Start-Sleep -Milliseconds 500 }"

echo.
echo   ================  ARTEX is running  ================
echo   URL          : http://127.0.0.1:%PORT%
echo   First launch : setup token printed below -> open /setup
echo   Self-update  : automatic restart on exit code 75 enabled
echo   Press Ctrl-C to stop.
echo   ====================================================
echo.

set "MAX_DELAY=30"
set /a delay=1

:runloop
artex.exe -addr 127.0.0.1:%PORT% -proxy 127.0.0.1:%PROXY% -data "%CD%\data"
set "code=!ERRORLEVEL!"

if "!code!"=="0" (
	echo.
	echo [i] server stopped cleanly.
	pause
	exit /b 0
)

if "!code!"=="75" (
	echo.
	echo [+] applying staged update / rollback, relaunching artex.exe...
	set /a delay=1
	goto runloop
)

echo.
echo [!] server exited abnormally (code=!code!), restarting in !delay!s (Ctrl-C to abort)...
set /a pings=!delay!+1
ping -n !pings! 127.0.0.1 >nul 2>&1
set /a delay=!delay!*2
if !delay! gtr %MAX_DELAY% set /a delay=%MAX_DELAY%
goto runloop
