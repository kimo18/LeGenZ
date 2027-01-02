@echo off
setlocal
cd /d "%~dp0"
if exist "%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin\docker.exe" set "PATH=%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin;%PATH%"
where docker >nul 2>&1 || (echo Install Docker Desktop and start Linux containers first. & pause & exit /b 1)
docker info >nul 2>&1
if errorlevel 1 (
 echo Docker is installed but the engine is unavailable.
 echo Open Docker Desktop, finish first-run setup and wait until the engine is running.
 echo If WSL 2 reports virtualization errors, check firmware virtualization and restart Windows.
 pause
 exit /b 1
)
echo Closing the local host. Any matches still in progress will end.
docker compose --profile discovery down
if errorlevel 1 (echo Could not stop the host. & pause & exit /b 1)
echo The host has stopped. Player records remain on this PC.
pause
