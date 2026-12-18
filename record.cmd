@echo off
setlocal
cd /d "%~dp0"
if exist ".tools\go\bin\go.exe" set "PATH=%CD%\.tools\go\bin;%PATH%"
set "DEMO_API_KEY=local-demo-key"
go test -v . && go run .
if errorlevel 1 pause
