@echo off
rem Build ClawdDesk.exe on Windows. Run from Explorer or a command prompt.
rem   build.bat          Go tests, vet, build -> release\ClawdDesk.exe
rem   build.bat package  Also run hooks tests (Python) and make the release ZIP
rem The window waits for a key at the end so a double-click shows the result.
rem The menu shows the version: CLAWD_VERSION if set, else "git describe --tags".
setlocal
cd /d "%~dp0"
set GOFLAGS=-buildvcs=false

where go >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Go not found. Install Go 1.23 or later and add it to PATH.
  goto fail
)
if not "%~1"=="" if /i not "%~1"=="package" (
  echo Usage: build.bat [package]
  goto fail
)

echo [1/3] go test
go test ./...
if errorlevel 1 goto fail

echo [2/3] go vet
set GOOS=windows
set GOARCH=amd64
go vet ./...
if errorlevel 1 goto fail

echo [3/3] go build
if not defined CLAWD_VERSION (
  for /f "delims=" %%v in ('git describe --tags --always --dirty 2^>nul') do set CLAWD_VERSION=%%v
)
if not defined CLAWD_VERSION set CLAWD_VERSION=dev
echo Version %CLAWD_VERSION%
if not exist release mkdir release
go build -trimpath -ldflags="-H windowsgui -s -w -X main.version=%CLAWD_VERSION%" -o release\ClawdDesk.exe ./src
if errorlevel 1 goto fail
echo Built release\ClawdDesk.exe

if /i not "%~1"=="package" goto done
where python >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Python not found. It is needed only for "build.bat package".
  goto fail
)
echo [package] hooks tests
python test_hooks.py
if errorlevel 1 goto fail
python scripts\package.py
if errorlevel 1 goto fail

:done
echo Done.
endlocal
pause
exit /b 0

:fail
echo Build failed.
endlocal
pause
exit /b 1
