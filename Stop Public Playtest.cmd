@echo off
setlocal
cd /d "%~dp0"
if exist "%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin\docker.exe" set "PATH=%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin;%PATH%"
docker compose --profile discovery stop discovery tunnel
if errorlevel 1 (pause & exit /b 1)
echo The public tunnel is stopped. The local game remains running.
pause
