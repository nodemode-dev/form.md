@echo off
cd /d "%~dp0"
if /i "%~1"=="mcp" goto mcp
if /i "%~1"=="--mcp" goto mcp
if /i "%~1 %~2"=="run mcp" ( shift & goto mcp )
goto boot
:mcp
if exist bin\form-md.exe ( bin\form-md.exe run mcp %2 %3 %4 %5 ) else ( go run ./cmd/form-md run mcp %2 %3 %4 %5 )
exit /b %errorlevel%
:boot
start "form-md backend" cmd /k "tools\boot_backend.bat"
start "form-md frontend" cmd /k "web\boot_frontend.bat"
echo form.md dev: open http://127.0.0.1:5750 (API on http://127.0.0.1:8750)
