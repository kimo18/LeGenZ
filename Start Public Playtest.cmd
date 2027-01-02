@echo off
setlocal
cd /d "%~dp0"
if exist "%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin\docker.exe" set "PATH=%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin;%PATH%"
echo This publishes the game to anyone with the link. The link changes on restart.
set "MODE=public"
if exist ".env.discovery" set "MODE=discovery"
docker compose --profile %MODE% up -d --build --wait
if errorlevel 1 (echo Check Docker Desktop and the build logs. & pause & exit /b 1)
echo Share this temporary playtest link:
powershell -NoProfile -File ".\backend\host\playtest_link.ps1"
if errorlevel 1 docker compose --profile public logs --tail 60 tunnel
pause
