@echo off
setlocal
cd /d "%~dp0"
if exist "%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin\docker.exe" set "PATH=%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin;%PATH%"
docker compose --profile website up -d --wait --build frontend
if errorlevel 1 (pause & exit /b 1)
docker compose --profile website port frontend 8080
if not exist ".env.ngrok" (echo Run Configure ngrok.cmd for public access. & pause & exit /b 0)
docker compose --profile website up -d --force-recreate --no-deps ngrok
if errorlevel 1 (pause & exit /b 1)
powershell.exe -NoProfile -ExecutionPolicy RemoteSigned -File ".\backend\host\website_url.ps1"
pause
