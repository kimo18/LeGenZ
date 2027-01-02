@echo off
setlocal
cd /d "%~dp0"
set "LOCAL_MODE="
if /i "%~1"=="--local" set "LOCAL_MODE=--local"
if exist "Game\builds\Windows\LeGenZ.exe" (
 start "" "Game\builds\Windows\LeGenZ.exe" -- %LOCAL_MODE%
 exit /b
)
set "EDITOR="
for /f "delims=" %%f in ('where godot.exe 2^>nul') do set "EDITOR=%%f"
if not defined EDITOR for /d %%d in ("%USERPROFILE%\Downloads\Godot_v4.8*win64.exe") do if exist "%%d\%%~nxd" set "EDITOR=%%d\%%~nxd"
if not defined EDITOR goto browser
"%EDITOR%" --headless --path Game --import
if errorlevel 1 exit /b 1
start "" "%EDITOR%" --path Game -- %LOCAL_MODE%
exit /b

:browser
if exist "%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin\docker.exe" set "PATH=%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin;%PATH%"
for /f "delims=" %%u in ('docker compose port caddy 8080 2^>nul ^| findstr /r /x "127[.]0[.]0[.]1:[0-9][0-9]*"') do (
 start "" "http://%%u/"
 exit /b
)
echo Run Start Host.cmd first, then open http://127.0.0.1:8080/ on this PC.
echo If someone else is hosting, open their public playtest link in a browser.
pause
exit /b 1
