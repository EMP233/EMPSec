@echo off
setlocal
title EMPSec Launcher
cd /d "%~dp0"

rem ------------------------------------------------------------------
rem EMPSec Windows launcher. Output is ASCII-only on purpose: the host
rem console codepage is 936 (GBK), and a UTF-8 .bat would garble Chinese
rem text. This matches run_with_token.py's existing convention.
rem
rem   start.bat            plain HTTP, default
rem   start.bat --https    HTTPS (self-signed cert)
rem   start.bat --check    environment self-check, does NOT start server
rem
rem Two token paths:
rem      DISTRIBUTED: if MEMORY_MCP_TOKEN is already set in the session,
rem      the exe is started directly. No Python / CherryStudio needed.
rem      Use this on other people's machines (issue a read-only token
rem      first, requires cloud-side authorization).
rem ------------------------------------------------------------------

set "EXE=empsec.exe"
set "WRAP=run_with_token.py"
set "MODE=--http"
if /i "%~1"=="--https" set "MODE=--https"

rem Resolve the UI port from config.yaml so the printed URL matches reality.
set "PORT="
if exist "config.yaml" for /f "tokens=2" %%a in ('findstr /b /c:"  port:" config.yaml') do if not defined PORT set "PORT=%%a"
if not defined PORT set "PORT=8080"

echo ============================================================
echo   EMPSec Launcher
echo   EMPSec - AI-native security execution platform
echo ============================================================
echo.

if /i "%~1"=="--check" goto DO_CHECK

if not exist "%EXE%" goto ERR_EXE
if not exist "config.yaml" echo [warn] config.yaml missing; the exe will create it from config.example.yaml.

if defined MEMORY_MCP_TOKEN goto DIRECT_START
if not exist "%WRAP%" goto ERR_WRAP

rem ---- local token path: need wrapper + Python ----
set "PYCMD="
where python >nul 2>nul
if not errorlevel 1 set "PYCMD=python"
if defined PYCMD goto START_COMMON
where py >nul 2>nul
if not errorlevel 1 set "PYCMD=py -3"
if defined PYCMD goto START_COMMON
goto ERR_PY



:DIRECT_START
echo [mode] DIRECT: MEMORY_MCP_TOKEN already set; no Python / CherryStudio needed
goto START_COMMON

:START_COMMON
if "%MODE%"=="--https" echo [url ] https://127.0.0.1:%PORT%/
if not "%MODE%"=="--https" echo [url ] http://127.0.0.1:%PORT%/
echo [note] FIRST RUN prints the generated admin password ONCE - save it now.
if "%MODE%"=="--https" echo [note] Self-signed cert: click "continue" in browser. Press Ctrl+C to stop.
echo.

if defined MEMORY_MCP_TOKEN goto RUN_DIRECT
%PYCMD% "%WRAP%" %*
set "RC=%ERRORLEVEL%"
goto DONE

:RUN_DIRECT
"%EXE%" %MODE% -config config.yaml
set "RC=%ERRORLEVEL%"
goto DONE

:DO_CHECK
echo [check] environment self-check only; the server is NOT started
echo.
if exist "%EXE%" echo   [OK]     empsec.exe found
if not exist "%EXE%" echo   [MISS]  empsec.exe
if exist "config.yaml" echo   [OK]     config.yaml found
if not exist "config.yaml" echo   [WARN]  config.yaml missing - generated on first start
if exist "%WRAP%" echo   [OK]     run_with_token.py found
if not exist "%WRAP%" echo   [INFO]  run_with_token.py absent - OK if MEMORY_MCP_TOKEN is set
set "PYCMD="
where python >nul 2>nul
if not errorlevel 1 set "PYCMD=python"
if defined PYCMD goto CHK_PY_OK
where py >nul 2>nul
if not errorlevel 1 set "PYCMD=py -3"
:CHK_PY_OK
if defined PYCMD echo   [OK]     Python: %PYCMD%
if not defined PYCMD echo   [MISS]  Python 3 not found
if defined MEMORY_MCP_TOKEN echo   [OK]     MEMORY_MCP_TOKEN set - direct exe start
if not defined MEMORY_MCP_TOKEN echo   [INFO]  MEMORY_MCP_TOKEN not set - local CherryStudio token path
if exist "%APPDATA%\CherryStudio\Data\cherrystudio.sqlite" echo   [OK]     local token db found
if not exist "%APPDATA%\CherryStudio\Data\cherrystudio.sqlite" echo   [INFO]  local token db not found - cloud KB unavailable
netstat -ano 2>nul | findstr ":%PORT%" | findstr "LISTENING" >nul
if errorlevel 1 echo   [OK]     %PORT% port free
if not errorlevel 1 echo   [WARN]  %PORT% port already in use - starting will fail
echo.
echo [hint] For other machines: set MEMORY_MCP_TOKEN=READONLY_TOKEN in the
echo        session first, then run start.bat. Token is never written to
echo        disk and never printed.
set "RC=0"
goto DONE

:ERR_EXE
echo [ERROR] empsec.exe not found.
echo         Build first: go build -o empsec.exe cmd/server/main.go
echo         (requires CGO_ENABLED=1 and gcc on PATH)
set "RC=1"
goto DONE

:ERR_WRAP
echo [ERROR] run_with_token.py not found, and MEMORY_MCP_TOKEN is not set.
echo         Option A: restore run_with_token.py from the distribution package.
echo         Option B: set MEMORY_MCP_TOKEN=READONLY_TOKEN, then rerun.
set "RC=1"
goto DONE

:ERR_PY
echo [ERROR] Python 3 not found, and MEMORY_MCP_TOKEN is not set.
echo         Option A: install Python 3 and add it to PATH.
echo         Option B: set MEMORY_MCP_TOKEN=READONLY_TOKEN, then rerun.
set "RC=1"
goto DONE

:DONE
echo.
echo [exit] launcher finished with code %RC%
echo.
pause
exit /b %RC%
